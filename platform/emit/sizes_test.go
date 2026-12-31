package emit

import (
	"go/ast"
	gobuild "go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

// Sizes and offsets are those of go/types, for all types that these packages and a few more have.
func TestSizes(t *testing.T) {
	if gobuild.Default.GOROOT == "" { // built with -trimpath
		root, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			t.Fatal(err)
		}
		gobuild.Default.GOROOT = strings.TrimSpace(string(root))
	}
	fset := token.NewFileSet()
	from := importer.ForCompiler(fset, "source", nil)
	theirs := types.SizesFor("gc", "wasm")
	ours := quickSizes{theirs}
	seen := map[types.Type]bool{}
	structs := 0
	var look func(at types.Type)
	look = func(at types.Type) {
		if at = types.Unalias(at); seen[at] {
			return
		}
		seen[at] = true
		if b, ok := at.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 { // of a constant
			return
		}
		if n, ok := at.(*types.Named); ok && n.TypeParams().Len() > n.TypeArgs().Len() {
			return
		}
		if a, b := theirs.Sizeof(at), ours.Sizeof(at); a != b {
			t.Errorf("%s has %d bytes, not %d", at, a, b)
		}
		switch u := at.Underlying().(type) {
		case *types.Struct:
			structs++
			fields := slices.Collect(u.Fields())
			if a, b := theirs.Offsetsof(fields), ours.Offsetsof(fields); !slices.Equal(a, b) {
				t.Errorf("the fields of %s are at %d, not %d", at, a, b)
			}
			for _, f := range fields {
				look(f.Type())
			}
		case interface{ Elem() types.Type }:
			look(u.Elem())
		}
	}
	code := `package p

type (
	A struct{ a int8; b [0]int64 }
	B struct{ a int8; b [3]struct{ c int8; d int16 }; e struct{} }
	C [1 << 40][1 << 40]int64
	D struct{ a C; b int }
	E [0]C
	F struct{ a struct{}; b [0]int }
	G struct{ a complex64; b bool; c complex128; d any; e string; f []int; g uintptr; h func() }
)`
	file, err := parser.ParseFile(fset, "p.go", code, 0)
	if err != nil {
		t.Fatal(err)
	}
	own, err := new(types.Config).Check("p", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	all := []*types.Package{own}
	for path := range strings.FieldsSeq("encoding/json go/types math/big reflect regexp/syntax text/template time") {
		p, err := from.Import(path)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, p)
	}
	for _, p := range all {
		for _, name := range p.Scope().Names() {
			look(p.Scope().Lookup(name).Type())
		}
	}
	if structs < 200 {
		t.Errorf("only %d structs", structs)
	}

	var deep types.Type = types.Typ[types.Int8]
	for range 300 {
		deep = types.NewStruct([]*types.Var{types.NewField(0, own, "a", types.Typ[types.Int8], false), types.NewField(0, own, "b", deep, false)}, nil)
	}
	begin := time.Now()
	if n := ours.Sizeof(deep); n != 301 || time.Since(begin) > 5*time.Second {
		t.Errorf("300 structs in each other have %d bytes, after %s", n, time.Since(begin))
	}
}
