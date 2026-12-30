package emit

import (
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// embed puts the text of a file into each variable that a go:embed comment stands
// in front of, as if the source had it there. It does so for strings and []byte.
// Other variables stay as they are, and page code can't use them, see unset.
func (prog *Program) embed(l *listed, p *pkg, f *ast.File) error {
	var specs []*ast.ValueSpec
	for _, d := range f.Decls {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.VAR {
			for _, s := range d.Specs {
				specs = append(specs, s.(*ast.ValueSpec))
			}
		}
	}
	for _, group := range f.Comments {
		for _, c := range group.List {
			if words := strings.Fields(c.Text); len(words) == 3 && words[0] == "//go:linkname" {
				p.unset[words[1]] = "go:linkname connects it to a variable of another package"
			}
			patterns, ok := strings.CutPrefix(c.Text, "//go:embed ")
			if !ok {
				continue
			}
			// The compiler has checked that a declaration of one variable follows.
			var v *ast.ValueSpec
			for _, s := range specs {
				if s.Pos() > c.Pos() && (v == nil || s.Pos() < v.Pos()) {
					v = s
				}
			}
			if v == nil || len(v.Names) != 1 {
				continue
			}
			p.unset[v.Names[0].Name] = "go:embed only works for one file, named without *, ?, [ or \\, in a string or []byte"
			name := strings.TrimSpace(patterns)
			if text, err := strconv.Unquote(name); err == nil {
				name = text
			} else if strings.ContainsAny(name, " \t") {
				continue
			}
			if strings.ContainsAny(name, `*?[\`) {
				continue // a pattern, also if there is a file with this name
			}
			name = strings.TrimPrefix(name, "all:")
			kind := textKind(v.Type)
			if info, err := fs.Stat(os.DirFS(p.dir), name); kind == "" || len(v.Values) > 0 || err != nil || !info.Mode().IsRegular() {
				continue
			}
			text, err := fs.ReadFile(os.DirFS(p.dir), name)
			if err != nil {
				return prog.errorf(c.Pos(), "%v", err)
			}
			prog.source(l, name, text)
			if !utf8.Valid(text) {
				p.unset[v.Names[0].Name] = "go:embed only works for text, and " + name + " is not valid UTF-8. An address of the file, such as in an element img, works for pictures"
				continue
			}
			var value ast.Expr = &ast.BasicLit{ValuePos: v.Pos(), Kind: token.STRING, Value: strconv.Quote(string(text))}
			if kind == "[]byte" {
				bytes := &ast.ArrayType{Lbrack: v.Pos(), Elt: &ast.Ident{NamePos: v.Pos(), Name: "byte"}}
				value = &ast.CallExpr{Fun: bytes, Lparen: v.Pos(), Args: []ast.Expr{value}, Rparen: v.Pos()}
			}
			v.Values = []ast.Expr{value}
			delete(p.unset, v.Names[0].Name)
		}
	}
	return nil
}

// textKind returns "string" or "[]byte" if e is that type, or "".
func textKind(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		if e.Name == "string" {
			return e.Name
		}
	case *ast.ArrayType:
		if elem, ok := e.Elt.(*ast.Ident); ok && e.Len == nil && (elem.Name == "byte" || elem.Name == "uint8") {
			return "[]byte"
		}
	}
	return ""
}
