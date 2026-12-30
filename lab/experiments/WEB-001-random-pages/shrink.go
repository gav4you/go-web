package main

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// shrink makes a page smaller as long as it still fails in the same way.
func (c *checker) shrink(p platform, page answer) string {
	// Without some of its code, a page may stop before anything runs, and all others in its batch with it.
	var compare func(pages []string) []answer
	compare = func(pages []string) []answer {
		answers, err := p.compare(pages, nil)
		if err == nil {
			return answers
		}
		if len(pages) == 1 {
			return make([]answer, 1)
		}
		half := len(pages) / 2
		return append(compare(pages[:half]), compare(pages[half:])...)
	}
	fails := func(s source, ways [][]cut) []bool {
		out := make([]bool, len(ways))
		for from := 0; from < len(ways); from += batch {
			var pages []string
			for _, cuts := range ways[from:min(from+batch, len(ways))] {
				pages = append(pages, s.apply(cuts...))
			}
			for i, a := range compare(pages) {
				out[from+i] = a.like(page)
			}
		}
		return out
	}
	// First without what body does and calls, then without any statement, then with simpler expressions.
	code := page.code
	for level := 0; ; {
		s := c.check(code)
		ways := c.valid(s, s.smaller(level))
		var useful []cut
		for i, ok := range fails(s, ways) {
			if ok {
				useful = append(useful, ways[i]...)
			}
		}
		// All of these help alone. Some may only work without each other, so try fewer and fewer.
		slices.SortStableFunc(useful, func(a, b cut) int { return (b.to - b.from - len(b.with)) - (a.to - a.from - len(a.with)) })
		var tries [][]cut
		for n := len(useful); n > 0; n = n * 3 / 4 {
			tries = append(tries, useful[:n])
		}
		tries = c.valid(s, tries)
		best := code
		for i, ok := range fails(s, tries) {
			if next := s.apply(tries[i]...); ok && len(next) < len(best) {
				best = next
			}
		}
		if best == code {
			if level == 2 {
				return code
			}
			level++
		}
		code = best
	}
}

// valid returns those that leave a page that Go accepts.
func (c *checker) valid(s source, all [][]cut) [][]cut {
	ok := make([]bool, len(all))
	each(len(all), 4, func(i int) error {
		code := s.apply(all[i]...)
		ok[i] = strings.Contains(code, "func body() {") && len(c.check(code).errs) == 0
		return nil
	})
	var out [][]cut
	for i, list := range all {
		if ok[i] {
			out = append(out, list)
		}
	}
	return out
}

// smaller returns ways to make a page smaller. Level 0 takes out declarations and statements of the
// function body, level 1 any statement, and level 2 also makes expressions simpler. What keeps a page
// from going on for ever stays.
func (s source) smaller(level int) [][]cut {
	var all [][]cut
	add := func(from, to ast.Node, with string) {
		all = append(all, []cut{s.cut(from.Pos(), to.End(), with)})
	}
	text := func(n ast.Node) string {
		return s.code[n.Pos()-s.file.FileStart : n.End()-s.file.FileStart]
	}
	keeps := func(n ast.Node) bool {
		x, ok := n.(*ast.IfStmt)
		return ok && (text(x.Cond) == "spent()" || text(x.Cond) == "enough()" || strings.HasPrefix(text(x.Cond), "d > "))
	}
	list := func(l []ast.Stmt) {
		if len(l) > 0 && keeps(l[0]) {
			l = l[1:]
		}
		for size := len(l); size > 0; size /= 2 {
			for i := 0; i+size <= len(l); i += max(size/2, 1) {
				add(l[i], l[i+size-1], "")
			}
		}
	}
	for _, d := range s.file.Decls {
		if g, ok := d.(*ast.GenDecl); !ok || g.Tok.String() != "import" {
			add(d, d, "")
		}
		if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == "body" && level == 0 {
			list(f.Body.List)
		}
	}
	if level == 0 {
		return all
	}
	conditions := map[ast.Expr]bool{}
	ast.Inspect(s.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Name.Name == "spent" || n.Name.Name == "enough" || n.Name.Name == "full" {
				return false
			}
		case *ast.BlockStmt:
			list(n.List)
		case *ast.CaseClause:
			list(n.Body)
		case *ast.IfStmt:
			if keeps(n) {
				return false
			}
			add(n, n, text(n.Body))
			if n.Else != nil {
				add(n, n, text(n.Else))
				add(n, n, "if "+text(n.Cond)+text(n.Body))
			}
		case *ast.ForStmt:
			add(n, n, text(n.Body))
			conditions[n.Cond] = true
		case *ast.RangeStmt:
			add(n, n, text(n.Body))
		case *ast.StructType:
			for _, f := range n.Fields.List {
				add(f, f, "")
			}
		case *ast.CompositeLit:
			for i, e := range n.Elts {
				if i+1 < len(n.Elts) {
					all = append(all, []cut{s.cut(e.Pos(), n.Elts[i+1].Pos(), "")})
				} else {
					add(e, e, "")
				}
			}
		}
		if e, ok := n.(ast.Expr); ok && level == 2 {
			if conditions[e] || text(e) == "d+1" {
				return false
			}
			s.simpler(e, func(with string) { add(e, e, with) }, text)
		}
		return true
	})
	return all
}

// simpler calls f with shorter expressions of the same type as e.
func (s source) simpler(e ast.Expr, f func(string), text func(ast.Node) string) {
	t := s.info.Types[e]
	if t.Type == nil || !t.IsValue() {
		return
	}
	size := e.End() - e.Pos()
	if size > 2 {
		switch u := t.Type.Underlying().(type) {
		case *types.Basic:
			switch {
			case u.Info()&types.IsNumeric != 0:
				f("0")
				f("1")
			case u.Info()&types.IsString != 0:
				f(`""`)
			case u.Info()&types.IsBoolean != 0 && text(e) != "true" && text(e) != "false":
				f("true")
			}
		case *types.Slice, *types.Map, *types.Pointer, *types.Signature, *types.Interface:
			if text(e) != "nil" {
				f("nil")
			}
		}
	}
	// A part of it that has the same type.
	ast.Inspect(e, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok && x != e {
			if v := s.info.Types[x]; v.Type != nil && v.IsValue() && types.Identical(v.Type, t.Type) {
				f(text(x))
				return false
			}
		}
		_, inside := n.(*ast.FuncLit)
		return !inside
	})
}
