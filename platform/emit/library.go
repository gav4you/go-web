package emit

import (
	"embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// A part of the standard library that page code can use is written in Go, too, in
// the directory library: what has types of its own, such as strconv.NumError, and
// what calls functions of the page, such as errors.Is. It goes the same way as page
// code. A function without a body there is a piece of runtime.go.
//
// The type checker sees only the real library. So the types that it finds in page
// code are not those of this directory, although they have the same names. ours and
// canon lead from one to the other.

//go:embed library
var library embed.FS

// fromGo are the packages of the standard library that page code can use as they are: their
// code comes from the Go that is installed, apart from what the directory library has.
var fromGo = map[string]bool{
	"cmp": true, "slices": true, "maps": true, "sort": true, "math/bits": true, "context": true,
	"strings": true, "bytes": true, "unicode": true, "unicode/utf8": true, "unicode/utf16": true,
	"container/heap": true, "container/list": true, "container/ring": true, "io": true,
	"path": true, "regexp/syntax": true, "net/url": true, "net/netip": true, "html": true, "time": true,
	"math": true, "math/cmplx": true, "math/rand": true, "math/rand/v2": true, "encoding/base64": true,
	"bufio": true, "log": true, "encoding": true, "encoding/hex": true, "encoding/csv": true, "encoding/base32": true, "encoding/ascii85": true, "encoding/pem": true, "encoding/binary": true,
	"text/tabwriter": true, "text/scanner": true, "hash": true, "hash/fnv": true, "hash/adler32": true, "hash/crc32": true, "hash/crc64": true, "index/suffixarray": true, "mime": true,
	"compress/bzip2": true, "compress/flate": true, "compress/gzip": true, "compress/lzw": true, "compress/zlib": true,
	"image": true, "image/color": true, "image/color/palette": true, "image/draw": true, "image/gif": true, "image/jpeg": true, "image/png": true, "image/internal/imageutil": true, "internal/mediatype": true,
	"crypto": true, "crypto/md5": true, "crypto/sha1": true, "crypto/sha256": true, "crypto/sha512": true, "crypto/hmac": true, "crypto/subtle": true, "crypto/pbkdf2": true, "crypto/hkdf": true,
	"crypto/internal/fips140deps/byteorder": true, "crypto/internal/fips140/sha256": true, "crypto/internal/fips140/sha512": true, "crypto/internal/fips140/hmac": true,
	"crypto/internal/fips140/subtle": true, "crypto/internal/fips140/pbkdf2": true, "crypto/internal/fips140/hkdf": true,
	"internal/bytealg": true, "internal/byteorder": true, "internal/chacha8rand": true,
	"io/fs": true, "io/ioutil": true, "path/filepath": true, "internal/filepathlite": true, "internal/oserror": true,
	"net": true, "net/mail": true, "net/textproto": true, "mime/quotedprintable": true, "uuid": true,
	"internal/poll": true, "log/slog": true, "log/slog/internal": true, "log/slog/internal/buffer": true,
}

// excerpts are the files of packages of which page code can have only a little, with the names that
// it gets from each. If there are none, it gets all.
var excerpts = map[string]map[string][]string{
	"net": {
		"ip.go": nil, "mac.go": nil, "ipsock.go": {"SplitHostPort", "JoinHostPort"}, "parse.go": {"big", "dtoi", "xtoi", "xtoi2"},
		"tcpsock.go": {"TCPAddr", "TCPAddrFromAddrPort"}, "udpsock.go": {"UDPAddr", "UDPAddrFromAddrPort"},
		"iprawsock.go": {"IPAddr"}, "unixsock.go": {"UnixAddr"}, "interface.go": {"Flags", "flagNames"},
		"net.go": {
			"Addr", "Error", "ParseError", "AddrError", "UnknownNetworkError", "InvalidAddrError", "OpError", "DNSError", "DNSConfigError",
			"ErrClosed", "errClosed", "ErrWriteToConnected", "timeout", "temporary", "Buffers", "buffersWriter",
		},
	},
	"internal/poll": {"fd.go": {"errNetClosing", "ErrNetClosing"}},
}

// leftOut are files and functions of these packages that page code can do nothing with.
var leftOut = map[string][]string{
	"time":      {"sleep.go", "tick.go", "LoadLocation"}, // timers, and the files of time zones, see zone
	"math/rand": {"globalRandGenerator", "randautoseed", "randseednop"},
	"log":       {"init"},          // it is there for log/slog
	"mime":      {"type_unix.go"},  // it reads the lists that a system has besides Go's own
	"log/slog":  {"Record.Source"}, // a page doesn't know the lines of its source
	// Tests for FIPS 140-3 that run when a program starts.
	"crypto/internal/fips140/sha256": {"cast.go"}, "crypto/internal/fips140/sha512": {"cast.go"}, "crypto/internal/fips140/hmac": {"cast.go"},
	"crypto/internal/fips140/pbkdf2": {"cast.go"}, "crypto/internal/fips140/hkdf": {"cast.go"},
	// What asks the processor and changes memory as if it had another type.
	"internal/chacha8rand": {"chacha8_generic.go", "offsetLOONG64HasLSX", "offsetRISCV64HasV"},
}

// patched has lines of these packages and what stands there for page code. A browser has no array that
// is a part of a slice and no struct with two types, and println is less than os.Stderr.
var patched = map[string]*strings.Replacer{
	"compress/flate": strings.NewReplacer(
		"*(*[256]uint16)(w.literalFreq[:]) = t.litHist", "copy(w.literalFreq[:256], t.litHist[:])",
		"*(*[32]uint16)(w.literalFreq[256:]) = t.extraHist", "copy(w.literalFreq[256:288], t.extraHist[:])",
		// Go 1.26
		"var huffOffset *huffmanEncoder", "var huffOffset = onlyOffset()", "func init() {\n\toffsetFreq", "func onlyOffset() (huffOffset *huffmanEncoder) {\n\toffsetFreq", "huffOffset.generate(offsetFreq, 15)\n}", "huffOffset.generate(offsetFreq, 15)\n\treturn }",
	),
	"image/png": registering("image.RegisterFormat",
		"type EncoderBuffer encoder", "type EncoderBuffer struct{ encoder *encoder }",
		"e = (*encoder)(buffer)", "if buffer != nil { e = buffer.encoder }",
		"(*EncoderBuffer)(e)", "&EncoderBuffer{e}",
		"d := (*[4]byte)(dst)", "d := dst[:4]", "s := (*[4]byte)(src)", "s := src[:4]",
	),
	"crypto/md5": registering("crypto.RegisterHash"), "crypto/sha1": registering("crypto.RegisterHash"), "crypto/sha256": registering("crypto.RegisterHash"), "crypto/sha512": registering("crypto.RegisterHash"),
	"image/gif": registering("image.RegisterFormat"),
	"image/jpeg": registering("image.RegisterFormat",
		"var theHuffmanLUT [4]huffmanLUT", "var theHuffmanLUT = huffmanLUTs()", "func init() {\n\tfor i, s := range theHuffmanSpec {\n\t\ttheHuffmanLUT[i].init(s)\n\t}\n}",
		"func huffmanLUTs() (list [4]huffmanLUT) {\n\tfor i, s := range theHuffmanSpec {\n\t\tlist[i].init(s)\n\t}\n\treturn }",
	),
	// A page can leave out a variable that nobody uses, but no start-up code.
	"compress/bzip2": strings.NewReplacer("var crctab [256]uint32", "var crctab = crcTable()", "func init() {\n\tconst poly", "func crcTable() (crctab [256]uint32) {\n\tconst poly", "crctab[i] = crc\n\t}\n}", "crctab[i] = crc\n\t}\n\treturn }"),
	"context":        strings.NewReplacer("var closedchan = make(chan struct{})", "var closedchan = closed()", "func init() {\n\tclose(closedchan)", "func closed() chan struct{} {\n\tc := make(chan struct{}); close(c); return c"),
	"mime":           strings.NewReplacer("osInitMime()", ""), // a page can't read the lists that a system has besides Go's own
	"crypto/internal/fips140/hmac": strings.NewReplacer(
		`"crypto/internal/fips140/sha256"`, "", `"crypto/internal/fips140/sha3"`, "", `"crypto/internal/fips140/sha512"`, "",
		"switch h.inner.(type) {", "switch {", "case *sha256.Digest, *sha512.Digest, *sha3.Digest:", "case true:",
	),
	"log/slog": strings.NewReplacer(
		"stringptr *byte", "stringptr string", "unsafe.StringData(value)", "value", "unsafe.String(sp, v.num)", "string(sp)", "unsafe.String(v.any.(stringptr), v.num)", "string(v.any.(stringptr))",
		"groupptr  *Attr", "groupptr []Attr", "unsafe.SliceData(as)", "as", "unsafe.Slice((*Attr)(sp), v.num)", "[]Attr(sp)", "unsafe.Slice((*Attr)(v.any.(groupptr)), v.num)", "[]Attr(v.any.(groupptr))",
		"runtime.Callers(3, pcs[:])", "", "runtime.Callers(4, pcs[:])", "",
		"src := r.Source()", "src := source()",
		"if v := reflect.ValueOf(v.any); v.Kind() == reflect.Pointer && v.IsNil() {", "if isNilPointer(v.any) {",
		`loginternal "log/internal"`, "",
		"var defaultLogger atomic.Pointer[Logger]", "var defaultLogger = firstLogger()", "func init() {\n\tdefaultLogger.Store(New(newDefaultHandler(loginternal.DefaultOutput)))\n}", "\n\n",
	),
	// Lines for looking for mistakes in Go's own code, which are switched off.
	"net/mail": strings.NewReplacer(
		`debug.Printf("consumeAddrSpec: %q", p.s)`, "", `debug.Printf("consumeAddrSpec: failed: %v", err)`, "", `debug.Printf("consumeAddrSpec: parsing dot-atom")`, "",
		`debug.Printf("consumeAddrSpec: parsing quoted-string")`, "", `debug.Printf("consumePhrase: [%s]", p.s)`, "", `debug.Printf("consumePhrase: consumed %q", word)`, "",
		`debug.Printf("consumePhrase: hit err: %v", err)`, "", `debug.Printf("parseAddress: %q", p.s)`, "", `debug.Printf("parseAddress: displayName=%q", displayName)`, "",
		`debug.Printf("parseAddress: not an addr-spec: %v", err)`, "", `debug.Printf("parseAddress: spec=%q", spec)`, "", `debug.Printf("parseAddress: state is now %q", p.s)`, "",
	),
	"text/scanner": strings.NewReplacer(`fmt.Fprintf(os.Stderr, "%s: %s\n", pos, msg)`, `println(pos.String() + ": " + msg)`),
}

// registering takes the start-up code that tells package crypto or image about the functions of a package
// out of a page in which nobody asks for them, and has more lines for patched.
func registering(call string, more ...string) *strings.Replacer {
	return strings.NewReplacer(append(more, "func init() {\n\t"+call+"(", "func init() { if asked() { register() } }; func register() {\n\t"+call+"(")...)
}

func init() {
	for of, askers := range map[string][]string{
		"crypto/md5 crypto/sha1 crypto/sha256 crypto/sha512": {"(crypto.Hash).New", "(crypto.Hash).Available", "crypto.SignMessage"},
		"image/gif image/jpeg image/png":                     {"image.Decode", "image.DecodeConfig"},
	} {
		for _, path := range strings.Fields(of) {
			facts[path+".asked"] = func(b *builder, args []types.Type) bool { return b.mentions(askers...) }
		}
	}
	facts["log/slog.writesJSON"] = func(b *builder, args []types.Type) bool { return b.mentions("log/slog.NewJSONHandler") }
}

// ofGo ends the name by which code in the directory library calls what it stands for.
const ofGo = "OfGo"

// readLibrary reads what page code can use of a package of the standard library. For many
// packages that is nothing.
func (prog *Program) readLibrary(l *listed) (*pkg, error) {
	name := l.ImportPath
	p := newPkg(name, "/"+path.Join("library", name))
	p.fixed = name == "unicode" // its tables have several names each
	parse := func(file string, src []byte) (*ast.File, error) {
		return parser.ParseFile(prog.fset, file, src, parser.SkipObjectResolution)
	}
	own := map[string]bool{}
	for _, name := range leftOut[name] {
		own[name] = true
	}
	list, _ := library.ReadDir(p.dir[1:]) // most have no directory there
	for _, file := range list {
		if file.IsDir() {
			continue
		}
		src, err := library.ReadFile(path.Join(p.dir[1:], file.Name()))
		if err != nil {
			return nil, err
		}
		f, err := parse(path.Join(p.dir, file.Name()), src)
		if err != nil {
			return nil, err
		}
		declares(f, own)
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && strings.HasSuffix(id.Name, ofGo) {
				own[id.Name] = true
			}
			return true
		})
		p.files = append(p.files, f)
	}
	if name == "time" {
		prog.zones = filepath.Join(l.Dir, "..", "..", "lib", "time", "zoneinfo.zip")
	}
	if fromGo[name] {
		for _, file := range l.GoFiles {
			names, some := excerpts[name][file]
			if own[file] || excerpts[name] != nil && !some {
				continue
			}
			file = filepath.Join(l.Dir, file)
			src, err := os.ReadFile(file)
			if err != nil {
				return nil, err
			}
			if lines := patched[name]; lines != nil {
				src = []byte(lines.Replace(string(src)))
			}
			f, err := parse(file, src)
			if err != nil {
				return nil, err
			}
			other := own
			if len(names) > 0 {
				other = map[string]bool{}
				declares(f, other)
				maps.DeleteFunc(other, func(n string, _ bool) bool {
					n, _, _ = strings.Cut(n, ".") // the methods of a type come with it
					return slices.Contains(names, n)
				})
				maps.Copy(other, own)
			}
			without(f, other)
			p.files = append(p.files, f)
		}
	}
	for _, f := range p.files {
		for _, i := range f.Imports {
			p.imports = append(p.imports, strings.Trim(i.Path.Value, `"`))
		}
	}
	return p, nil
}

// checkLibrary runs the type checker on what readLibrary has read, if there is anything. std
// is nil if page code can't name what is in there.
func (prog *Program) checkLibrary(p *pkg, std types.Importer) error {
	if p == nil || len(p.files) == 0 {
		return nil
	}
	name := p.path
	// What is all written here works with what is written here. Go's own code sees the real
	// packages, as page code does.
	if err := prog.checkTypes(p, "", importFunc(func(path string) (*types.Package, error) {
		if q := prog.lib[path]; q != nil && !fromGo[name] {
			return q.types, nil
		}
		return std.Import(path)
	})); err != nil {
		return fmt.Errorf("the library of page code: %w", err)
	}
	prog.lib[name] = p
	prog.libs = append(prog.libs, p)

	if std == nil {
		return nil
	}
	// The variables of both packages and the fields of both types are one place for track.go.
	real, err := std.Import(name)
	if err != nil {
		return err
	}
	for _, n := range p.types.Scope().Names() {
		if v, ok := p.types.Scope().Lookup(n).(*types.Var); ok {
			if o, ok := real.Scope().Lookup(n).(*types.Var); ok {
				prog.first[o] = v
			}
			continue
		}
		a, _ := p.types.Scope().Lookup(n).(*types.TypeName)
		b, _ := real.Scope().Lookup(n).(*types.TypeName)
		if a == nil || b == nil {
			continue
		}
		s, _ := a.Type().Underlying().(*types.Struct)
		t, _ := b.Type().Underlying().(*types.Struct)
		if s == nil || t == nil {
			continue
		}
		prog.other[a] = prog.goName(s) != prog.goName(t)
		prog.short[a] = shown(s) != shown(t)
		for f := range t.Fields() {
			if i := fieldIndex(s, f.Name()); i >= 0 {
				prog.first[f] = s.Field(i)
			}
		}
	}
	return nil
}

// declares notes the names that a file declares, a method as Type.Name.
func declares(f *ast.File, names map[string]bool) {
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			names[declared(d)] = true
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					names[s.Name.Name] = true
				case *ast.ValueSpec:
					for _, n := range s.Names {
						names[n.Name] = true
					}
				}
			}
		}
	}
}

func declared(d *ast.FuncDecl) string {
	if d.Recv == nil {
		return d.Name.Name
	}
	return receiverName(d) + "." + d.Name.Name
}

// receiverName returns the name of the type that d is a method of.
func receiverName(d *ast.FuncDecl) string {
	name := ""
	ast.Inspect(d.Recv.List[0].Type, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && name == "" {
			name = id.Name
		}
		return name == ""
	})
	return name
}

// without takes out of a file what is in names, also the methods of such a type, and the
// imports that nothing in the rest needs. A function that something in names still needs gets
// a longer name.
func without(f *ast.File, names map[string]bool) {
	f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if names[declared(d)] && names[d.Name.Name+ofGo] {
				d.Name.Name += ofGo
				return false
			}
			return names[declared(d)] || d.Recv != nil && names[receiverName(d)]
		case *ast.GenDecl:
			if d.Tok == token.IMPORT || d.Tok == token.CONST && !separate(d) {
				return false
			}
			d.Specs = slices.DeleteFunc(d.Specs, func(s ast.Spec) bool {
				switch s := s.(type) {
				case *ast.TypeSpec:
					return names[s.Name.Name]
				case *ast.ValueSpec:
					return !slices.ContainsFunc(s.Names, func(n *ast.Ident) bool { return !names[n.Name] })
				}
				return false
			})
			return len(d.Specs) == 0
		}
		return false
	})
	used := map[string]bool{}
	for _, d := range f.Decls {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.IMPORT {
			continue
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if x, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := x.X.(*ast.Ident); ok {
					used[id.Name] = true
				}
			}
			return true
		})
	}
	unused := func(s ast.Spec) bool {
		i, ok := s.(*ast.ImportSpec)
		return ok && i.Name == nil && !used[path.Base(strings.Trim(i.Path.Value, `"`))]
	}
	f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.IMPORT {
			d.Specs = slices.DeleteFunc(d.Specs, unused)
			return len(d.Specs) == 0
		}
		return false
	})
	f.Imports = slices.DeleteFunc(f.Imports, func(i *ast.ImportSpec) bool { return unused(i) })
}

// separate reports whether each constant of a declaration says its value itself.
func separate(d *ast.GenDecl) bool {
	for _, s := range d.Specs {
		s := s.(*ast.ValueSpec)
		counts := false
		for _, v := range s.Values {
			ast.Inspect(v, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				counts = counts || ok && id.Name == "iota"
				return true
			})
		}
		if len(s.Values) == 0 || counts {
			return false
		}
	}
	return true
}

// ours returns what the directory library has for a function, a method, a variable or
// a type of the standard library, or nil.
func (prog *Program) ours(o types.Object) types.Object {
	if o == nil || o.Pkg() == nil {
		return nil
	}
	p := prog.lib[o.Pkg().Path()]
	if p == nil || p.types == o.Pkg() {
		return nil
	}
	if fn, ok := o.(*types.Func); ok && fn.Signature().Recv() != nil {
		t := types.Unalias(fn.Signature().Recv().Type())
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		n, ok := t.(*types.Named)
		if !ok || types.IsInterface(n) {
			return nil
		}
		own := prog.ours(n.Obj())
		if own == nil {
			return nil
		}
		m, _, _ := types.LookupFieldOrMethod(own.Type(), true, p.types, fn.Name())
		if m, ok := m.(*types.Func); ok {
			return m
		}
		return nil
	}
	if own := p.types.Scope().Lookup(o.Name()); own != nil && (own.Exported() || !o.Exported()) {
		return own
	}
	return nil
}

// shortened reports whether a struct type of the directory library has other fields than
// the one that it stands for.
func (prog *Program) shortened(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil {
		return false
	}
	p := prog.lib[n.Obj().Pkg().Path()]
	return p != nil && p.types == n.Obj().Pkg() && (prog.other[n.Obj()] || p.path == "fmt" && n.Obj().Name() == "pp" || n.Obj().Name() == "boundsError")
}

// shown names the fields of a struct that JSON can have.
func shown(s *types.Struct) string {
	list := ""
	for i := range s.NumFields() {
		if f := s.Field(i); f.Exported() || f.Embedded() {
			list += f.Name() + " " + types.TypeString(f.Type(), (*types.Package).Name) + " " + s.Tag(i) + "\n"
		}
	}
	return list
}

// fewer reports whether t is a struct type of the directory library that lacks a field which
// JSON has in Go.
func (prog *Program) fewer(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && prog.short[n.Obj()]
}

// canon returns the type of the directory library that stands for t, if t is a type
// of the standard library or a pointer to one, or a list, a map or a function with some
// inside, and t itself otherwise. Nothing in the library asks for a struct or a generic
// type with one of its own inside.
func (prog *Program) canon(t types.Type) types.Type {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if own := prog.ours(u.Obj()); own != nil {
			if u.TypeArgs().Len() == 0 {
				return own.Type()
			}
			if t, err := types.Instantiate(prog.context, own.Type(), typeArgs(u.TypeArgs()), false); err == nil {
				return t
			}
		}
	case *types.Pointer:
		if e := prog.canon(u.Elem()); e != u.Elem() {
			return types.NewPointer(e)
		}
	case *types.Slice:
		if e := prog.canon(u.Elem()); e != u.Elem() {
			return types.NewSlice(e)
		}
	case *types.Array:
		if e := prog.canon(u.Elem()); e != u.Elem() {
			return types.NewArray(e, u.Len())
		}
	case *types.Chan:
		if e := prog.canon(u.Elem()); e != u.Elem() {
			return types.NewChan(u.Dir(), e)
		}
	case *types.Map:
		if k, e := prog.canon(u.Key()), prog.canon(u.Elem()); k != u.Key() || e != u.Elem() {
			return types.NewMap(k, e)
		}
	case *types.Signature:
		if x, y := prog.canons(u.Params()), prog.canons(u.Results()); u.TypeParams().Len() == 0 && (x != u.Params() || y != u.Results()) {
			return types.NewSignatureType(nil, nil, nil, x, y, u.Variadic())
		}
	}
	return t
}

func (prog *Program) canons(list *types.Tuple) *types.Tuple {
	var own []*types.Var
	same := true
	for v := range list.Variables() {
		t := prog.canon(v.Type())
		same = same && t == v.Type()
		own = append(own, types.NewParam(v.Pos(), v.Pkg(), v.Name(), t))
	}
	if same {
		return list
	}
	return types.NewTuple(own...)
}

// doubled reports whether t has a type inside that is in the directory library and in the
// standard library, too.
func (prog *Program) doubled(t types.Type) bool {
	return contains(t, func(t types.Type) bool {
		n, ok := t.(*types.Named)
		if !ok || n.Obj().Pkg() == nil {
			return false
		}
		p := prog.lib[n.Obj().Pkg().Path()]
		return p != nil && (p.types == n.Obj().Pkg() || prog.ours(n.Obj()) != nil)
	})
}

// libraryFunction returns the function called name in the directory library, such as
// strconv.syntaxError, for code in runtime.go that calls it.
func (prog *Program) libraryFunction(name string) *types.Func {
	i := strings.LastIndexByte(name, '.')
	if p := prog.lib[name[:i]]; p != nil {
		if fn, ok := p.types.Scope().Lookup(name[i+1:]).(*types.Func); ok {
			return fn
		}
	}
	panic("emit: the library has no function " + name)
}

// callsBack reports whether a function of the standard library may call functions of
// the page: those that it gets, and methods of the values that it gets. Some also let other
// goroutines go on.
func (prog *Program) callsBack(fn *types.Func) bool {
	sig, seen := fn.Signature(), map[types.Type]bool{}
	if recv := sig.Recv(); recv != nil && (prog.ours(fn) == nil || callable(recv.Type(), seen)) {
		return true
	}
	if name := fn.FullName(); name == "time.Sleep" || name == "runtime.Gosched" || name == "runtime.GC" {
		return true
	}
	for v := range sig.Params().Variables() {
		if callable(v.Type(), seen) {
			return true
		}
	}
	return false
}

// callable reports whether there can be a function or a value with methods inside of a
// value of type t.
func callable(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Signature, *types.Interface:
		return true
	case *types.Map:
		return callable(u.Key(), seen) || callable(u.Elem(), seen)
	case interface{ Elem() types.Type }: // a pointer, slice or array
		return callable(u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			if callable(f.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// find returns a package of page code or of the directory library, or nil.
func (prog *Program) find(path string) *pkg {
	if p := prog.pkgs[path]; p != nil {
		return p
	}
	return prog.lib[path]
}

// embedded reports whether pos is in the directory library.
func (prog *Program) embedded(pos token.Pos) bool {
	return strings.HasPrefix(prog.fset.Position(pos).Filename, "/library/")
}

// libraryLine names a line of a package that page code has from the standard library, such as
// strings/builder.go:47, or is "" if pos is somewhere else.
func (prog *Program) libraryLine(pos token.Pos) string {
	for _, p := range prog.libs {
		for _, f := range p.files {
			if f.FileStart <= pos && pos < f.FileEnd {
				at := prog.fset.Position(pos)
				return p.path + "/" + filepath.Base(at.Filename) + ":" + strconv.Itoa(at.Line)
			}
		}
	}
	return ""
}
