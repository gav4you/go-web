package main

import (
	"go/ast"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
)

// A checker is Go's type checker for random pages.
type checker struct {
	pkgs  map[string]*types.Package
	split bool // nothing in the random pages changes some of the structs through a second name
}

// packages lists what a page can import from Go's library.
var packages = []string{"encoding/json", "errors", "math", "strconv", "strings", "time", "unicode/utf8"}

func newChecker() (*checker, error) {
	c := &checker{pkgs: map[string]*types.Package{}}
	files := token.NewFileSet()
	std := importer.ForCompiler(files, "source", nil)
	for _, path := range packages {
		p, err := std.Import(path)
		if err != nil {
			return nil, err
		}
		c.pkgs[path] = p
	}
	f, err := parser.ParseFile(files, "note.go", notePackage, 0)
	if err != nil {
		return nil, err
	}
	c.pkgs[notePath], err = (&types.Config{}).Check(notePath, files, []*ast.File{f}, nil)
	return c, err
}

// Import is what the type checker calls for the imports of a page.
func (c *checker) Import(path string) (*types.Package, error) { return c.pkgs[path], nil }

// A source is a page that was parsed and checked.
type source struct {
	code string
	file *ast.File
	info *types.Info
	errs []types.Error
}

func (c *checker) check(code string) source {
	s := source{code: code, info: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}}
	files := token.NewFileSet()
	f, err := parser.ParseFile(files, "page.go", code, parser.SkipObjectResolution)
	if err != nil {
		s.errs = []types.Error{{Msg: err.Error()}}
		return s
	}
	s.file = f
	conf := types.Config{GoVersion: "go1.26", Importer: c, Error: func(err error) { s.errs = append(s.errs, err.(types.Error)) }}
	conf.Check("page", files, []*ast.File{f}, s.info)
	return s
}

// cut is a part of a page that is replaced.
type cut struct {
	from, to int
	with     string
}

func (s source) cut(from, to token.Pos, with string) cut {
	return cut{int(from - s.file.FileStart), int(to - s.file.FileStart), with}
}

// apply makes the cuts, except those inside another one, and takes out what is not needed any more.
func (s source) apply(cuts ...cut) string {
	cuts = slices.Clone(cuts)
	slices.SortFunc(cuts, func(a, b cut) int {
		if a.from != b.from {
			return a.from - b.from
		}
		return b.to - a.to
	})
	var b strings.Builder
	at := 0
	for _, c := range cuts {
		if c.from >= at {
			b.WriteString(s.code[at:c.from] + c.with)
			at = c.to
		}
	}
	return imports(b.String() + s.code[at:])
}

// imports takes out the imports that the page doesn't use.
func imports(code string) string {
	for _, path := range append([]string{notePath}, packages...) {
		if !strings.Contains(code, path[strings.LastIndex(path, "/")+1:]+".") {
			code = strings.Replace(code, "\t\""+path+"\"\n", "", 1)
		}
	}
	return code
}

// around cuts out the smallest statement around an offset, or the value of a package variable. What has
// no type without its value goes as a whole.
func (s source) around(offset int) (c cut, ok bool) {
	pos := s.file.FileStart + token.Pos(offset)
	ast.Inspect(s.file, func(n ast.Node) bool {
		if n == nil || pos < n.Pos() || pos >= n.End() {
			return false
		}
		switch n := n.(type) {
		case *ast.BlockStmt, *ast.CaseClause:
		case *ast.GenDecl:
			if v, isValue := n.Specs[0].(*ast.ValueSpec); isValue && (v.Type == nil || n.Tok == token.CONST) {
				c, ok = s.cut(n.Pos(), n.End(), ""), true
			}
		case *ast.ValueSpec:
			if len(n.Values) > 0 && !ok {
				c, ok = s.cut(n.Type.End(), n.End(), ""), true
			}
		case ast.Stmt:
			c, ok = s.cut(n.Pos(), n.End(), ""), true
		}
		return true
	})
	return c, ok
}

// ends finds the conditions that end what would go on for ever.
var ends = regexp.MustCompile(`^(d > \d+ \|\| )?(spent|enough|full)\(\)$|^d > \d+ \|\| n > \d+$`)

// vital says whether the page could go on for ever, or fill the memory, without what is at an offset.
func (s source) vital(offset int) bool {
	pos, found := s.file.FileStart+token.Pos(offset), false
	ast.Inspect(s.file, func(n ast.Node) bool {
		if n == nil || pos < n.Pos() || pos >= n.End() {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncDecl:
			found = found || slices.Contains([]string{"spent", "enough", "full", "clip"}, n.Name.Name)
		case *ast.IfStmt:
			c := s.cut(n.Cond.Pos(), n.Cond.End(), "")
			found = found || ends.MatchString(s.code[c.from:c.to])
		}
		return true
	})
	return found
}

// endless finds the loops that have lost what ends them.
func (s source) endless() (offsets []int) {
	ast.Inspect(s.file, func(n ast.Node) bool {
		if loop, ok := n.(*ast.ForStmt); ok && loop.Cond == nil && !leaves(loop.Body, false) {
			offsets = append(offsets, int(loop.Pos()-s.file.FileStart))
		}
		return true
	})
	return offsets
}

// leaves says whether something in n can end the loop around it. A break inside another loop or a switch only
// ends that one.
func leaves(n ast.Node, inside bool) (found bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.BranchStmt:
			found = found || n.Label != nil || n.Tok == token.BREAK && !inside
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt:
			if !inside {
				found = found || leaves(n, true)
				return false
			}
		}
		return true
	})
	return found
}

// without returns the page without the statements at these offsets, and without those that Go doesn't
// accept then. It returns "" if there is no such page.
func (c *checker) without(code string, offsets ...int) string {
	for range 20 {
		s := c.check(code)
		if s.file == nil {
			return ""
		}
		for _, err := range s.errs {
			offsets = append(offsets, int(err.Pos-s.file.FileStart))
		}
		offsets = append(offsets, s.endless()...)
		if len(offsets) == 0 {
			return code
		}
		var cuts []cut
		for _, at := range offsets {
			if s.vital(at) {
				return ""
			}
			if c, ok := s.around(at); ok {
				cuts = append(cuts, c)
			}
		}
		if len(cuts) == 0 {
			return ""
		}
		code, offsets = s.apply(cuts...), nil
	}
	return ""
}

// pretty formats a page for people.
func pretty(code string) string {
	out, err := format.Source([]byte(code))
	if err != nil {
		return code
	}
	return string(out)
}
