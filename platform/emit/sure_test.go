package emit

import (
	"fmt"
	"go/ast"
	"go/types"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// TestKnown asks Go's compiler which types it knows in the interfaces of testdata/known. Page
// code has to know the same ones, no more and no less.
func TestKnown(t *testing.T) {
	out, err := exec.Command("go", "build", "-gcflags=-m -l", "./testdata/known").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	said := regexp.MustCompile(`known\.go:(\d+:\d+): (?:partially )?devirtualizing .*\.(\w+) to (.*)`).FindAllStringSubmatch(string(out), -1)
	if len(said) < 50 {
		t.Fatalf("Go's compiler only knows %d types:\n%s", len(said), out)
	}
	want := map[string]bool{}
	for _, m := range said {
		name := strings.NewReplacer("struct { ", "struct{", " }", "}").Replace(strings.TrimSpace(m[3]))
		want[m[1]+": "+m[2]+" of "+name] = true
	}

	prog, err := Load(".", "./testdata/known")
	if err != nil {
		t.Fatal(err)
	}
	p := prog.find("github.com/gav4you/go-web/platform/emit/testdata/known")
	short := func(of *types.Package) string {
		if of == p.types {
			return ""
		}
		return of.Name()
	}
	got := map[string]bool{}
	for _, n := range p.code() {
		ast.Inspect(n, func(n ast.Node) bool {
			if x, ok := n.(*ast.CallExpr); ok {
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
					if of, ok := sel.X.(*ast.TypeAssertExpr); ok && prog.sure[of] {
						at := prog.fset.Position(x.Lparen)
						got[fmt.Sprintf("%d:%d: %s of %s", at.Line, at.Column, sel.Sel.Name, types.TypeString(types.Unalias(p.info.TypeOf(of)), short))] = true
					}
				}
			}
			return true
		})
	}
	for line := range want {
		if !got[line] {
			t.Errorf("only Go's compiler knows %s", line)
		}
	}
	for line := range got {
		if !want[line] {
			t.Errorf("Go's compiler doesn't know %s", line)
		}
	}
}
