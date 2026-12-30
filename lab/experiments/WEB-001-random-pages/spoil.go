package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A mistake is a small one that somebody could make in the translator.
type mistake struct {
	Place    string // file and line, or the name of a piece of JavaScript
	Was, Now string
	Kind     string
	Piece    string // the whole piece of JavaScript with the mistake
}

func (m mistake) String() string {
	short := func(text string) string {
		text = strings.Join(strings.Fields(text), " ")
		if runes := []rune(text); len(runes) > 70 {
			text = string(runes[:69]) + "…"
		}
		return text
	}
	return fmt.Sprintf("%s: %s -> %s", m.Place, short(m.Was), short(m.Now))
}

// switches is what the Go code with mistakes needs. A mistake is on when Mistake has its number.
const switches = `package emit

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Mistake is the number of the mistake that is on. Asked counts how often the code came to each of them.
var (
	Mistake = -1
	Asked   [%d]int
	Pieces  = runtime
	lists   = map[string][]*listed{}
)

// goList asks the go command only once for all packages in a directory, also when this program ends and starts
// again. With thousands of packages, that takes minutes.
func goList(dir string, args ...string) ([]*listed, error) {
	if !strings.HasSuffix(args[len(args)-1], "...") {
		list, err := goListOnce(dir, args...)
		return Only(list), err
	}
	if list, ok := lists[dir]; ok {
		return Only(list), nil
	}
	var list []*listed
	file := filepath.Join(dir, ".list") // Go doesn't look into it
	text, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(text, &list)
	} else if list, err = goListOnce(dir, args...); err == nil {
		if text, err = json.Marshal(list); err == nil {
			err = os.WriteFile(file, text, 0o644)
		}
	}
	lists[dir] = list
	return Only(list), err
}

// Only returns those packages that are wanted.
var Only = func(list []*listed) []*listed { return list }

// Want makes Load take only the packages for which want is true.
func Want(want func(path string) bool) {
	Only = func(all []*listed) []*listed {
		var list []*listed
		for _, p := range all {
			if want(p.ImportPath) {
				list = append(list, p)
			}
		}
		return list
	}
}

func mistaken(n int) bool {
	Asked[n]++
	return n == Mistake
}

type mistakenInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

func mistakenNumber[T mistakenInteger](n int, x T) T {
	if mistaken(n) {
		return x + 1
	}
	return x
}

func mistakenPlus[T mistakenInteger](n int, a, b T) T {
	if mistaken(n) {
		return a - b
	}
	return a + b
}

func mistakenMinus[T mistakenInteger](n int, a, b T) T {
	if mistaken(n) {
		return a + b
	}
	return a - b
}

// mistakenLess is a < b, or a <= b. With the operands exchanged it's a > b.
func mistakenLess[T cmp.Ordered](n int, a, b T) bool { return a < b || a == b && mistaken(n) }

func mistakenLessOrEqual[T cmp.Ordered](n int, a, b T) bool { return a < b || a == b && !mistaken(n) }

func mistakenGreater[T cmp.Ordered](n int, a, b T) bool { return a > b || a == b && mistaken(n) }

func mistakenGreaterOrEqual[T cmp.Ordered](n int, a, b T) bool { return a > b || a == b && !mistaken(n) }
`

// An edit puts text in the place of a part of a file. Of those at the same place, the lowest order comes first.
type edit struct {
	from, to, order int
	text            string
}

// A spoiler puts switches for mistakes into one package.
type spoiler struct {
	files *token.FileSet
	info  *types.Info
	list  []mistake
	code  string
	base  token.Pos
	edits []edit
}

// spoil puts a switch for every small mistake into the Go code of the package emit in dir.
func spoil(dir string) ([]mistake, error) {
	s := &spoiler{files: token.NewFileSet(), info: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}}
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	names = slices.DeleteFunc(names, func(name string) bool { return strings.HasSuffix(name, "_test.go") })
	var files []*ast.File
	for _, name := range names {
		f, err := parser.ParseFile(s.files, name, nil, 0)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	build.Default.Dir = dir // so that it finds other packages of the platform
	if _, err := (&types.Config{Importer: importer.ForCompiler(s.files, "source", nil)}).Check("emit", s.files, files, s.info); err != nil {
		return nil, err
	}
	for i, f := range files {
		text, err := os.ReadFile(names[i])
		if err != nil {
			return nil, err
		}
		s.code, s.base, s.edits = string(text), f.FileStart, nil
		for _, d := range f.Decls {
			// What runs only once, when the program starts, has no switches.
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil && fn.Name.Name != "init" && fn.Name.Name != "goList" {
				s.walk(fn.Body, fn, fn.Type)
			}
		}
		if err := os.WriteFile(names[i], []byte(strings.Replace(s.apply(), "func goList(", "func goListOnce(", 1)), 0o644); err != nil {
			return nil, err
		}
	}
	return s.list, os.WriteFile(filepath.Join(dir, "switches.go"), fmt.Appendf(nil, switches, len(s.list)), 0o644)
}

// apply returns the code of the file with all edits.
func (s *spoiler) apply() string {
	slices.SortFunc(s.edits, func(a, b edit) int { return cmp.Or(a.from-b.from, a.order-b.order) })
	var out strings.Builder
	at := 0
	for _, e := range s.edits {
		out.WriteString(s.code[at:e.from] + e.text)
		at = e.to
	}
	return out.String() + s.code[at:]
}

func (s *spoiler) text(n ast.Node) string { return s.code[n.Pos()-s.base : n.End()-s.base] }

// around puts something before and after n. Where two of these meet, what ends comes before what begins,
// and what is around everything else begins first and ends last. That is also the one that was added first.
func (s *spoiler) around(n ast.Node, before, after string) {
	from, to := int(n.Pos()-s.base), int(n.End()-s.base)
	order := last - (to-from)<<20 + len(s.edits)
	s.edits = append(s.edits, edit{from, from, order, before}, edit{to, to, -order, after})
}

const last = 1 << 60

func (s *spoiler) replace(from token.Pos, length int, with string) {
	s.edits = append(s.edits, edit{int(from - s.base), int(from-s.base) + length, last, with})
}

// add notes a mistake in n and returns its number.
func (s *spoiler) add(n ast.Node, kind, was, now string) int {
	at := s.files.Position(n.Pos())
	s.list = append(s.list, mistake{Place: fmt.Sprintf("%s:%d", filepath.Base(at.Filename), at.Line), Was: was, Now: now, Kind: kind})
	return len(s.list) - 1
}

// walk adds the mistakes in n, which is a part of the function fn.
func (s *spoiler) walk(n, parent ast.Node, fn *ast.FuncType) {
	above := []ast.Node{parent}
	ast.Inspect(n, func(n ast.Node) bool {
		if n == nil {
			above = above[:len(above)-1]
			return true
		}
		if !s.node(n, above[len(above)-1], fn) {
			return false
		}
		above = append(above, n)
		return true
	})
}

// condition adds two mistakes: that it's always true, and that it never is.
func (s *spoiler) condition(e ast.Expr) {
	always := s.add(e, "condition always true", s.text(e), "true")
	never := s.add(e, "condition never true", s.text(e), "false")
	s.around(e, fmt.Sprintf("mistaken(%d) || !mistaken(%d) && (", always, never), ")")
}

// inList says whether a statement could be left out.
func inList(parent ast.Node) bool {
	switch parent.(type) {
	case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
		return true
	}
	return false
}

// node adds the mistakes at n, and returns false if there can be none inside.
func (s *spoiler) node(n, parent ast.Node, fn *ast.FuncType) bool {
	if e, ok := n.(ast.Expr); ok {
		_, name := n.(*ast.Ident)
		_, literal := n.(*ast.BasicLit)
		if v := s.info.Types[e]; v.IsType() || v.Value != nil && !name && !literal {
			return false // Go needs constants in some places
		}
	}
	leaveOut := func(what string) {
		if inList(parent) {
			i := s.add(n, "step left out", what, ";")
			s.around(n, fmt.Sprintf("if !mistaken(%d) { ", i), " }")
		}
	}
	switch n := n.(type) {
	case *ast.FuncLit:
		s.walk(n.Body, n, n.Type)
		return false
	case *ast.GenDecl:
		return n.Tok == token.VAR
	case *ast.KeyValueExpr:
		if v := s.info.Types[n.Key]; v.Value != nil {
			s.walk(n.Value, n, fn)
			return false
		}
	case *ast.IfStmt:
		s.condition(n.Cond)
	case *ast.SwitchStmt:
		if n.Tag == nil {
			for _, c := range n.Body.List {
				for _, e := range c.(*ast.CaseClause).List {
					s.condition(e)
				}
			}
		}
	case *ast.BranchStmt:
		if n.Tok == token.BREAK || n.Tok == token.CONTINUE {
			leaveOut(s.text(n))
		}
	case *ast.IncDecStmt:
		leaveOut(s.text(n))
	case *ast.AssignStmt:
		if n.Tok != token.DEFINE {
			leaveOut(s.text(n))
		}
	case *ast.ExprStmt:
		if !strings.HasPrefix(s.text(n), "panic(") { // Go sees that nothing comes after it
			leaveOut(s.text(n))
		}
	case *ast.ReturnStmt:
		s.returns(n, fn)
	case *ast.UnaryExpr:
		if n.Op == token.NOT {
			i := s.add(n, "not left out", s.text(n), s.text(n.X))
			s.around(n, "((", fmt.Sprintf(") == mistaken(%d))", i))
			s.replace(n.OpPos, 1, "")
		}
	case *ast.BinaryExpr:
		s.binary(n)
	case *ast.BasicLit:
		if t, ok := s.info.Types[n].Type.(*types.Basic); n.Kind == token.INT && ok && t.Info()&types.IsInteger != 0 && t.Info()&types.IsUntyped == 0 {
			i := s.add(n, "number + 1", n.Value, n.Value+"+1")
			s.around(n, fmt.Sprintf("mistakenNumber[%s](%d, ", t.Name(), i), ")")
		}
	case *ast.Ident:
		if (n.Name == "true" || n.Name == "false") && s.info.Uses[n] == types.Universe.Lookup(n.Name) {
			now := map[string]string{"true": "false", "false": "true"}[n.Name]
			i := s.add(n, "true and false exchanged", n.Name, now)
			s.around(n, "(", fmt.Sprintf(" != mistaken(%d))", i))
		}
	}
	return true
}

// returns adds the mistake that a function returns nothing.
func (s *spoiler) returns(n *ast.ReturnStmt, fn *ast.FuncType) {
	some := false // is there anything that isn't zero, and that no other mistake changes?
	for _, e := range n.Results {
		switch text := s.text(e); text {
		case "nil", "true", "false", "0", `""`:
		default:
			some = true
		}
	}
	if !some {
		return
	}
	var zeros, names []string
	for _, f := range fn.Results.List {
		for range max(1, len(f.Names)) {
			name := fmt.Sprint("zero", len(names))
			zeros = append(zeros, fmt.Sprintf("var %s %s; ", name, s.text(f.Type)))
			names = append(names, name)
		}
	}
	i := s.add(n, "nothing returned", s.text(n), "return")
	from := int(n.Pos() - s.base)
	s.edits = append(s.edits, edit{from, from, 0, fmt.Sprintf("if mistaken(%d) { %sreturn %s }; ", i, strings.Join(zeros, ""), strings.Join(names, ", "))})
}

func (s *spoiler) binary(n *ast.BinaryExpr) {
	op := n.Op.String()
	call := func(name, now string) {
		i := s.add(n, "sign exchanged", s.text(n), s.text(n.X)+" "+now+" "+s.text(n.Y))
		s.around(n, fmt.Sprintf("%s(%d, ", name, i), ")")
		s.replace(n.OpPos, len(op), ",")
	}
	integer := func(e ast.Expr) bool {
		t, ok := s.info.Types[e].Type.Underlying().(*types.Basic)
		return ok && t.Info()&types.IsInteger != 0
	}
	switch n.Op {
	case token.EQL, token.NEQ:
		now := map[token.Token]string{token.EQL: "!=", token.NEQ: "=="}[n.Op]
		i := s.add(n, "sign exchanged", s.text(n), s.text(n.X)+" "+now+" "+s.text(n.Y))
		s.around(n, "((", fmt.Sprintf(") != mistaken(%d))", i))
	case token.LAND, token.LOR:
		// With both sides and the result turned round, "and" becomes "or".
		now := map[token.Token]string{token.LAND: "||", token.LOR: "&&"}[n.Op]
		i := s.add(n, "sign exchanged", s.text(n), s.text(n.X)+" "+now+" "+s.text(n.Y))
		s.around(n, "((((", fmt.Sprintf(") != mistaken(%d))) != mistaken(%d))", i, i))
		s.replace(n.OpPos, len(op), fmt.Sprintf(") != mistaken(%d)) %s ((", i, op))
	case token.LSS:
		call("mistakenLess", "<=")
	case token.LEQ:
		call("mistakenLessOrEqual", "<")
	case token.GTR:
		call("mistakenGreater", ">=")
	case token.GEQ:
		call("mistakenGreaterOrEqual", ">")
	case token.ADD:
		if integer(n) {
			call("mistakenPlus", "-")
		}
	case token.SUB:
		if integer(n) {
			call("mistakenMinus", "+")
		}
	}
}
