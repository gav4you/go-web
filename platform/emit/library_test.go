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

// TestLibraryNames asks for everything that these packages export. What page code can't
// have of them is in the list, with the reason.
func TestLibraryNames(t *testing.T) {
	refused := map[string]string{
		// Go measures the room of a Builder in a way that depends on how the text was written.
		"strings.Builder.Cap": "the method Cap",
		// It writes in pieces that depend on how Go looks for the strings.
		"strings.Replacer.WriteString": "the method WriteString",
		// These wait for somebody else, or start something that runs beside the rest.
		"io.Pipe": "chan []byte", "io.PipeReader.Close": "chan []byte", "io.PipeReader.CloseWithError": "chan []byte", "io.PipeReader.Read": "chan []byte",
		"io.PipeWriter.Close": "chan []byte", "io.PipeWriter.CloseWithError": "chan []byte", "io.PipeWriter.Write": "chan []byte",
		"sync.NewCond": "sync.NewCond", "sync.Cond.Wait": "the method Wait", "sync.Cond.Signal": "the method Signal", "sync.Cond.Broadcast": "the method Broadcast",
		"sync.WaitGroup.Go": "the method Go",
		"time.After":        "time.After", "time.AfterFunc": "time.AfterFunc", "time.NewTicker": "time.NewTicker", "time.NewTimer": "time.NewTimer", "time.Sleep": "time.Sleep", "time.Tick": "time.Tick",
		"time.Ticker.Reset": "the method Reset", "time.Ticker.Stop": "the method Stop", "time.Timer.Reset": "the method Reset", "time.Timer.Stop": "the method Stop",
		// It only works for a name that stands in the code.
		"time.LoadLocation": "a name that isn't constant",
		// Page code has no complex numbers.
		"strconv.FormatComplex": "strconv.FormatComplex", "strconv.ParseComplex": "strconv.ParseComplex",
		// They need math/big.
		"secret.Int": "crypto/rand.Int", "secret.Prime": "crypto/rand.Prime",
		// Its fields are types of package reflect.
		"json.UnmarshalFieldError.Error": "the method Error",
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
	for _, name := range strings.Fields("Clear CompareAndDelete CompareAndSwap Delete Load LoadAndDelete LoadOrStore Range Store Swap") {
		refused["sync.Map."+name] = "the method " + name // it needs maps whose keys are interfaces
	}
	for _, name := range strings.Fields("Add And CompareAndSwap Load Or Store Swap") { // page code has no uintptr and no unsafe.Pointer
		refused["atomic."+name+"Uintptr"], refused["atomic.Uintptr."+name] = "atomic."+name+"Uintptr", "the method "+name
		if name != "Add" && name != "And" && name != "Or" {
			refused["atomic."+name+"Pointer"] = "atomic." + name + "Pointer"
		}
	}
	packages := slices.DeleteFunc(slices.Sorted(maps.Keys(fromGo)), func(path string) bool { return strings.HasPrefix(path, "internal/") })
	packages = append(packages, "crypto/rand", "encoding/json", "errors", "strconv", "sync", "sync/atomic", "unique")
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
							add(name+"."+m.Name(), "(*"+name+")."+m.Name()+arguments(m.Signature().TypeParams()))
						}
					}
				}
			}
		}
	}
	src := page(body.String())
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
	t.Logf("%d functions, methods and variables", len(lines))
}

// uses has something of each package for the first page, which only finds out what else there is.
var uses = map[string]string{
	"bytes": "bytes.MinRead", "cmp": "cmp.Compare[int]", "container/heap": "heap.Init", "container/list": "list.New", "container/ring": "ring.New",
	"errors": "errors.New", "io": "io.EOF", "maps": "maps.Clone[map[int]int]", "math/bits": "bits.UintSize", "slices": "slices.Max[[]int]", "sort": "sort.Ints",
	"crypto/rand": "secret.Text", "encoding/base64": "base64.StdEncoding", "encoding/json": "json.Valid", "html": "html.EscapeString", "math": "math.Sin", "math/rand": "rand1.Intn", "math/rand/v2": "rand2.IntN", "net/netip": "netip.ParseAddr", "net/url": "url.Parse", "path": "path.Base", "strconv": "strconv.IntSize", "strings": "strings.Cut", "sync": "sync.OnceFunc", "sync/atomic": "atomic.AddInt32", "time": "time.Now", "unique": "unique.Make[int]", "unicode": "unicode.IsDigit", "unicode/utf16": "utf16.IsSurrogate", "unicode/utf8": "utf8.RuneLen",
}

// arguments gives types for the type parameters of a function.
func arguments(list *types.TypeParamList) string {
	var args []string
	for p := range list.TypeParams() {
		arg := "int"
		u, _ := p.Constraint().Underlying().(*types.Interface)
		if u.NumEmbeddeds() == 1 {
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
