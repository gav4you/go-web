package emit

import (
	"go/ast"
	"strings"
	"testing"
)

// The translator has to notice when it does something twice, or forgets a value that is ready.
func TestOnce(t *testing.T) {
	prog, err := Load(module(t, "1.26", "page.go", start+`
func next() int { return 1 }

var both = next() + func() int { return 2 }()

var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Do}}}`), ".")
	if err != nil {
		t.Fatal(err)
	}
	p := prog.find("site")
	var sum *ast.BinaryExpr
	for _, i := range p.info.InitOrder {
		if i.Lhs[0].Name() == "both" {
			sum = i.Rhs.(*ast.BinaryExpr)
		}
	}
	const twice, forgotten = "Go Web would do this twice", "Go Web has forgotten here what it had already worked out"
	for _, c := range []struct {
		name, want string
		do         func(f *fn)
	}{
		{"each once", "", func(f *fn) { f.expr(sum) }},
		{"a call twice", twice, func(f *fn) { f.expr(sum.X); f.expr(sum.X) }},
		{"a function twice", twice, func(f *fn) { f.expr(sum); f.expr(sum.Y.(*ast.CallExpr).Fun) }},
		{"a value that is ready", "", func(f *fn) { f.keepAs(sum.X, "a"); f.expr(sum); f.expr(sum.X) }},
		{"a value that nobody asks for", forgotten, func(f *fn) { f.keepAs(sum.X, "a"); f.expr(sum.Y) }},
	} {
		b := newBuilder(prog, p.path)
		f := newFn(b, p, b.add(startDecl, "start"))
		c.do(f)
		f.complete()
		if c.want == "" && len(b.errs) > 0 || c.want != "" && (len(b.errs) != 1 || !strings.HasPrefix(b.errs[0].Msg, c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, b.errs, c.want)
		}
	}
}
