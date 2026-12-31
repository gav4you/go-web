package emit

import (
	"cmp"
	"errors"
	"fmt"
	gobuild "go/build"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"
)

// Every function in the directory library that has no code there is a piece of the runtime
// or one of facts.
func TestLibraryPieces(t *testing.T) {
	prog, err := Load("../internal/conform/page", ".")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, p := range prog.libs {
		for fn, src := range p.funcs {
			if !prog.embedded(src.Pos()) || !outside(src.Body) {
				continue
			}
			n++
			// A copy of a generic function has a number behind its name.
			name, _, _ := strings.Cut(fn.Name(), "·")
			full, _, _ := strings.Cut(fn.FullName(), "·")
			if runtime["$"+name] == "" && facts[full] == nil {
				t.Errorf("%s has no code anywhere", full)
			}
		}
	}
	if n < 50 {
		t.Errorf("only %d functions without code", n)
	}
}

// libraryPackages returns the packages of Go's library from which page code has more than single functions.
func libraryPackages() []string {
	packages := slices.DeleteFunc(slices.Sorted(maps.Keys(fromGo)), func(path string) bool {
		return slices.Contains(strings.Split(path, "/"), "internal") || path == "encoding" || path == "uuid" && !slices.Contains(gobuild.Default.ReleaseTags, "go1.27")
	})
	return append(packages, "crypto/rand", "encoding/json", "errors", "iter", "math/big", "os", "regexp", "strconv", "sync", "sync/atomic", "unique")
}

// TestLibraryNames asks for everything that these packages export. What page code can't
// have of them is in the list, with the reason.
func TestLibraryNames(t *testing.T) {
	refused := map[string]string{
		// Go measures the room of a Builder in a way that depends on how the text was written.
		"strings.Builder.Cap": "the method Cap",
		// It writes in pieces that depend on how Go looks for the strings.
		"strings.Replacer.WriteString": "the method WriteString",
		// A page has no files.
		"filepath.Abs": "a page has no", "filepath.EvalSymlinks": "a page has no", "filepath.Glob": "a page has no", "filepath.Walk": "a page has no", "filepath.WalkDir": "a page has no",
		"ioutil.ReadDir": "a page has no", "ioutil.ReadFile": "a page has no", "ioutil.TempDir": "a page has no", "ioutil.TempFile": "a page has no", "ioutil.WriteFile": "a page has no",
		// And no connections.
		"textproto.Dial": "a page has no",
		// It doesn't know the lines of its source.
		"slog.Record.Source": "the browser's console names the place",
		// They share the memory of a number, which is no list of words here.
		"big.Int.Bits": "the method Bits", "big.Int.SetBits": "the method SetBits",
		// Package fmt of page code doesn't read.
		"big.Int.Scan": "the method Scan", "big.Rat.Scan": "the method Scan", "big.Float.Scan": "the method Scan",
		// How long this is depends on the calculations before.
		"big.Float.GobEncode": "the method GobEncode", "big.Float.GobDecode": "the method GobDecode",
		// It only works for a name that stands in the code.
		"time.LoadLocation": "a name that isn't constant",
		// Its fields are types of package reflect.
		"json.UnmarshalFieldError.Error": "the method Error",
		// Go doesn't say how far these read, and it reads as far as its way through the pattern needs.
		"regexp.MatchReader": "regexp.MatchReader", "regexp.Regexp.MatchReader": "the method MatchReader",
		"regexp.Regexp.FindReaderIndex": "the method FindReaderIndex", "regexp.Regexp.FindReaderSubmatchIndex": "the method FindReaderSubmatchIndex",
		// The answer depends on the way that Go takes, too.
		"regexp.Regexp.LiteralPrefix": "the method LiteralPrefix", "suffixarray.Index.FindAllIndex": "LiteralPrefix",
	}
	if slices.Contains(gobuild.Default.ReleaseTags, "go1.27") {
		// These need the types of encoding/json/jsontext and encoding/json/v2.
		for _, name := range strings.Fields(`CallMethodsWithLegacySemantics DefaultOptionsV1 FormatByteArrayAsArray FormatBytesWithLegacySemantics
			FormatDurationAsNano MatchCaseSensitiveDelimiter MergeWithLegacySemantics OmitEmptyWithLegacySemantics ParseBytesWithLooseRFC4648
			ParseTimeWithLooseRFC3339 ReportErrorsWithLegacySemantics StringifyWithLegacySemantics UnmarshalArrayFromAnyLength`) {
			refused["json."+name] = "encoding/json." + name
		}
		for _, name := range strings.Fields("Number.MarshalJSONTo Number.UnmarshalJSONFrom RawMessage.Canonicalize RawMessage.Compact RawMessage.Format RawMessage.Indent RawMessage.IsValid RawMessage.Kind") {
			_, method, _ := strings.Cut(name, ".")
			refused["json."+name] = "the method " + method
		}
	}
	for _, name := range strings.Fields("CompareAndSwap Load Store Swap") { // page code has no unsafe.Pointer
		refused["atomic."+name+"Pointer"] = "atomic." + name + "Pointer"
	}
	packages := libraryPackages()
	// Three of them are called rand.
	others := map[string]string{"math/rand": "rand1", "math/rand/v2": "rand2", "crypto/rand": "secret"}
	page := func(body string) string {
		src := "package site\n\nimport (\n\t\"github.com/gav4you/go-web/platform/web\"\n"
		for _, path := range packages {
			src += fmt.Sprintf("\t%s %q\n", others[path], path)
		}
		return src + ")\n\ntype S struct{ N int }\n\nvar kept []any\n\nfunc keep(x any) { kept = append(kept, x) }\n\nvar Page = web.Page[S]{Open: Open}\n\nfunc Open(s *S, b *web.Browser, start web.Start) {\n" + body + "}\n"
	}
	var body strings.Builder
	for _, path := range packages {
		fmt.Fprintf(&body, "\tkeep(%s)\n", uses[path])
	}
	dir := module(t, "1.26", "page.go", page(body.String()))
	prog, err := Load(dir, ".")
	if err != nil {
		t.Fatal(err)
	}
	body.Reset()
	var lines []string
	add := func(name, code string) {
		lines = append(lines, name)
		body.WriteString("\tkeep(" + code + ")\n")
	}
	for _, p := range prog.pkgs {
		for _, p := range p.types.Imports() {
			if !slices.Contains(packages, p.Path()) {
				continue
			}
			for _, name := range p.Scope().Names() {
				o := p.Scope().Lookup(name)
				if !o.Exported() {
					continue
				}
				// Most of package os is about files, which a page doesn't have.
				if _, ok := o.(*types.TypeName); !ok && p.Path() == "os" && prog.ours(o) == nil && !isConst(o) {
					refused["os."+name] = "os." + name + ": a page has no"
				}
				name = cmp.Or(others[p.Path()], p.Name()) + "." + name
				switch o := o.(type) {
				case *types.Func:
					add(name, name+arguments(o.Signature().TypeParams()))
				case *types.Var:
					add(name, name)
				case *types.TypeName:
					n, ok := types.Unalias(o.Type()).(*types.Named)
					if !ok || types.IsInterface(n) || n.TypeParams().Len() > 0 {
						continue
					}
					for m := range types.NewMethodSet(types.NewPointer(n)).Methods() {
						if m := m.Obj().(*types.Func); m.Exported() {
							if p.Path() == "os" && prog.ours(m) == nil {
								refused[name+"."+m.Name()] = "the method " + m.Name()
							}
							add(name+"."+m.Name(), "(*"+name+")."+m.Name()+arguments(m.Signature().TypeParams()))
						}
					}
				}
			}
		}
	}
	src := page(body.String())
	for _, name := range lines {
		if of, rest, _ := strings.Cut(name, "."); partly[of] != "" && !slices.Contains(strings.Fields(partly[of]), rest) {
			refused[name] = ": a page has no "
		}
	}
	first := strings.Count(src[:strings.Index(src, "\tkeep(")], "\n") + 1
	_, err = build(module(t, "1.26", "page.go", src))
	var list Errors
	if err != nil && !errors.As(err, &list) {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, e := range list {
		name := "?"
		if i := e.Pos.Line - first; i >= 0 && i < len(lines) {
			name = lines[i]
		}
		got[name] = true
		if why, ok := refused[name]; !ok || !strings.Contains(e.Msg, why) {
			t.Errorf("%s: %v", name, e)
		}
	}
	for name := range refused {
		if !got[name] {
			t.Errorf("page code can use %s now", name)
		}
	}
	t.Logf("%d functions, methods and variables work, and %d don't", len(lines)-len(refused), len(refused))
}

func isConst(o types.Object) bool { _, is := o.(*types.Const); return is }

// partly has the packages of which page code can only use what needs no files and no connections.
var partly = map[string]string{
	"net": `AddrError.Error AddrError.Temporary AddrError.Timeout Buffers.Read Buffers.WriteTo CIDRMask DNSConfigError.Error DNSConfigError.Temporary
		DNSConfigError.Timeout DNSConfigError.Unwrap DNSError.Error DNSError.Temporary DNSError.Timeout DNSError.Unwrap ErrClosed ErrWriteToConnected
		Flags.String HardwareAddr.String IPAddr.Network IPAddr.String IP.AppendText IP.DefaultMask IP.Equal
		IP.IsGlobalUnicast IP.IsInterfaceLocalMulticast IP.IsLinkLocalMulticast IP.IsLinkLocalUnicast IP.IsLoopback IP.IsMulticast IP.IsPrivate
		IP.IsUnspecified IP.MarshalText IP.Mask IP.String IP.To16 IP.To4 IP.UnmarshalText IPMask.Size IPMask.String IPNet.Contains IPNet.Network
		IPNet.String IPv4 IPv4Mask IPv4allrouter IPv4allsys IPv4bcast IPv4zero IPv6interfacelocalallnodes IPv6linklocalallnodes
		IPv6linklocalallrouters IPv6loopback IPv6unspecified IPv6zero InvalidAddrError.Error InvalidAddrError.Temporary InvalidAddrError.Timeout
		JoinHostPort OpError.Error OpError.Temporary OpError.Timeout OpError.Unwrap ParseCIDR ParseError.Error ParseError.Temporary
		ParseError.Timeout ParseIP ParseMAC SplitHostPort TCPAddr.AddrPort TCPAddr.Network TCPAddr.String TCPAddrFromAddrPort UDPAddr.AddrPort
		UDPAddr.Network UDPAddr.String UDPAddrFromAddrPort UnixAddr.Network UnixAddr.String UnknownNetworkError.Error
		UnknownNetworkError.Temporary UnknownNetworkError.Timeout`,
}

// uses has something of each package for the first page, which only finds out what else there is.
var uses = map[string]string{
	"bufio": "bufio.ScanLines", "encoding/hex": "hex.EncodeToString", "encoding/csv": "csv.NewReader", "encoding/base32": "base32.StdEncoding", "encoding/ascii85": "ascii85.MaxEncodedLen", "encoding/pem": "pem.Decode", "encoding/binary": "binary.PutUvarint",
	"text/tabwriter": "tabwriter.NewWriter", "text/scanner": "scanner.TokenString", "hash/fnv": "fnv.New32", "hash/adler32": "adler32.Checksum", "hash/crc32": "crc32.ChecksumIEEE", "hash/crc64": "crc64.New", "index/suffixarray": "suffixarray.New", "mime": "mime.FormatMediaType",
	"compress/bzip2": "bzip2.NewReader", "compress/flate": "flate.NewReader", "compress/gzip": "gzip.NewReader", "compress/lzw": "lzw.NewReader", "compress/zlib": "zlib.NewReader",
	"image": "image.Rect", "image/color": "color.White", "image/color/palette": "palette.Plan9", "image/draw": "draw.Draw", "image/gif": "gif.Decode", "image/jpeg": "jpeg.Decode", "image/png": "png.Decode",
	"crypto": "crypto.SHA256", "crypto/md5": "md5.Sum", "crypto/sha1": "sha1.Sum", "crypto/sha256": "sha256.Sum256", "crypto/sha512": "sha512.Sum512", "crypto/hmac": "hmac.Equal", "crypto/subtle": "subtle.ConstantTimeCompare",
	"crypto/pbkdf2": "pbkdf2.Key[hash.Hash]", "crypto/hkdf": "hkdf.Key[hash.Hash]", "hash": "hash.Hash(nil)", "log": "log.Println", "math/big": "big.NewInt",
	"bytes": "bytes.MinRead", "cmp": "cmp.Compare[int]", "context": "context.TODO", "iter": "iter.Pull[int]", "container/heap": "heap.Init", "container/list": "list.New", "container/ring": "ring.New",
	"os": "os.Stdout", "io/fs": "fs.ValidPath", "io/ioutil": "ioutil.Discard", "path/filepath": "filepath.Base", "net": "net.ParseIP", "net/mail": "mail.ParseAddress", "net/textproto": "textproto.TrimString",
	"mime/quotedprintable": "quotedprintable.NewReader", "uuid": "uuid.New", "log/slog": "slog.Info",
	"errors": "errors.New", "io": "io.EOF", "maps": "maps.Clone[map[int]int]", "math/bits": "bits.UintSize", "slices": "slices.Max[[]int]", "sort": "sort.Ints",
	"crypto/rand": "secret.Text", "encoding/base64": "base64.StdEncoding", "encoding/json": "json.Valid", "html": "html.EscapeString", "math": "math.Sin", "math/cmplx": "cmplx.Abs", "math/rand": "rand1.Intn", "math/rand/v2": "rand2.IntN", "net/netip": "netip.ParseAddr", "net/url": "url.Parse", "path": "path.Base", "regexp": "regexp.QuoteMeta", "regexp/syntax": "syntax.IsWordChar", "strconv": "strconv.IntSize", "strings": "strings.Cut", "sync": "sync.OnceFunc", "sync/atomic": "atomic.AddInt32", "time": "time.Now", "unique": "unique.Make[int]", "unicode": "unicode.IsDigit", "unicode/utf16": "utf16.IsSurrogate", "unicode/utf8": "utf8.RuneLen",
}

// arguments gives types for the type parameters of a function.
func arguments(list *types.TypeParamList) string {
	var args []string
	for p := range list.TypeParams() {
		arg := "int"
		u, _ := p.Constraint().Underlying().(*types.Interface)
		if p.Constraint().String() == "hash.Hash" {
			arg = "hash.Hash"
		} else if u.NumEmbeddeds() == 1 {
			if one, ok := u.EmbeddedType(0).(*types.Union); ok && one.Len() == 1 {
				switch one.Term(0).Type().(type) {
				case *types.Slice:
					arg = "[]int"
				case *types.Map:
					arg = "map[int]int"
				}
			}
		}
		if p.Obj().Name() == "E" && strings.Contains(p.Constraint().String(), "error") {
			arg = "error"
		}
		args = append(args, arg)
	}
	if args == nil {
		return ""
	}
	return "[" + strings.Join(args, ", ") + "]"
}
