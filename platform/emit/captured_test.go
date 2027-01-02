package emit

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// TestCaptured asks Go's compiler which of the variables in testdata/captured, that function
// literals use, are in memory. Page code has to say the same: that decides which of two things
// that fail in one statement comes first.
func TestCaptured(t *testing.T) {
	out, err := exec.Command("go", "build", "-gcflags=-m=2 -l", "./testdata/captured").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := map[string]bool{}
	for _, m := range regexp.MustCompile(`(captured\.go:\d+:\d+): .* capturing by (ref|value): (\pL\w*) `).FindAllStringSubmatch(string(out), -1) {
		want[m[1]+": "+m[3]] = m[2] == "ref"
	}
	if len(want) < 60 {
		t.Fatalf("Go's compiler only names %d variables:\n%s", len(want), out)
	}

	prog, err := Load(".", "./testdata/captured")
	if err != nil {
		t.Fatal(err)
	}
	p := prog.find("github.com/gav4you/go-web/platform/emit/testdata/captured")
	b := &builder{prog: prog}
	got := map[string]bool{}
	where := map[types.Object]token.Pos{} // of the variables of a type switch
	for _, n := range p.code() {
		f := &fn{b: b, p: p, code: []body{{p, n}}}
		ast.Inspect(n, func(n ast.Node) bool {
			if x, ok := n.(*ast.CaseClause); ok && x.List != nil && p.info.Implicits[x] != nil {
				where[p.info.Implicits[x]] = x.List[0].Pos()
			}
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := p.info.ObjectOf(id).(*types.Var); ok && !v.IsField() {
					at := prog.fset.Position(cmp.Or(where[v], v.Pos())).String()
					got[at[strings.LastIndexAny(at, `/\`)+1:]+": "+v.Name()] = f.exposed(v)
				}
			}
			return true
		})
	}
	for v, in := range want {
		if page, found := got[v]; !found {
			t.Errorf("page code doesn't have %s", v)
		} else if page != in {
			t.Errorf("%s: Go's compiler has it in memory: %t, page code says %t", v, in, page)
		}
	}
}
