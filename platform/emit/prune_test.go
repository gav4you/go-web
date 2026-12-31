package emit

import (
	"go/ast"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestPrune asks Go's compiler which of the function literals in testdata/pruned it leaves out,
// because they never run. Page code has to leave out the same: what is left decides which
// variables are in memory.
func TestPrune(t *testing.T) {
	const file = "testdata/pruned/pruned.go"
	out, err := exec.Command("go", "build", "-gcflags=-m -l", "./testdata/pruned").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := map[int]bool{}
	for _, m := range regexp.MustCompile(`pruned\.go:(\d+):\d+: func literal `).FindAllStringSubmatch(string(out), -1) {
		line, _ := strconv.Atoi(m[1])
		want[line] = true
	}

	prog, err := Load(".", "./testdata/pruned")
	if err != nil {
		t.Fatal(err)
	}
	got := map[int]bool{}
	for _, f := range prog.find("github.com/gav4you/go-web/platform/emit/testdata/pruned").files {
		ast.Inspect(f, func(n ast.Node) bool {
			if x, ok := n.(*ast.FuncLit); ok {
				got[prog.fset.Position(x.Pos()).Line] = true
			}
			return true
		})
	}
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	runs, never := 0, 0
	for i, line := range strings.Split(string(src), "\n") {
		if !strings.Contains(line, "func() {") && !strings.Contains(line, "func() bool {") {
			continue
		}
		if want[i+1] {
			runs++
		} else {
			never++
		}
		if got[i+1] != want[i+1] {
			t.Errorf("%s:%d: Go's compiler leaves this: %t, page code: %t", file, i+1, want[i+1], got[i+1])
		}
	}
	if runs < 30 || never < 30 {
		t.Errorf("Go's compiler leaves %d function literals and takes %d out, that is too few to ask about", runs, never)
	}
	t.Logf("%d function literals are left, %d are out", runs, never)
}
