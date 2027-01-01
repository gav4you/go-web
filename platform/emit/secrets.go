package emit

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// Secret is a text in the source that its name calls a password or a key.
type Secret struct {
	Text  string
	Place string // such as example.org/shop/settings.go:12
}

// secretName matches the end of a name that stands for something only the server should know.
var secretName = regexp.MustCompile(`(?i)(password|passwd|passphrase|secret|(api|private|secret|signing|encryption|access)_?key|(access|auth|api|bot|bearer)_?token)$`)

// Secrets returns the constant texts of the packages of prog that are given to a field, an
// entry of a map, a variable or a constant with a name such as Password or APIKey. Most of
// them never get into a page, so the caller has to look for them there.
func (prog *Program) Secrets() []Secret {
	var list []Secret
	for _, p := range prog.pkgs {
		add := func(name string, x ast.Expr) {
			value := p.info.Types[x].Value
			if value == nil || value.Kind() != constant.String || !secretName.MatchString(name) {
				return
			}
			text := constant.StringVal(value)
			// A label, a message, an address of a page or the id of a field is no password.
			if len(text) < 6 || strings.ContainsFunc(text, unicode.IsSpace) || strings.HasPrefix(text, "/") || secretName.MatchString(strings.ReplaceAll(text, "-", "_")) {
				return
			}
			at := prog.fset.Position(x.Pos())
			list = append(list, Secret{text, fmt.Sprintf("%s:%d", path.Join(p.path, filepath.Base(at.Filename)), at.Line)})
		}
		for _, file := range p.files {
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CompositeLit:
					var fields *types.Struct
					if t := p.info.TypeOf(n); t != nil {
						fields, _ = t.Underlying().(*types.Struct)
					}
					for i, e := range n.Elts {
						if kv, ok := e.(*ast.KeyValueExpr); ok {
							add(nameOf(p.info, kv.Key), kv.Value)
						} else if fields != nil && i < fields.NumFields() {
							add(fields.Field(i).Name(), e)
						}
					}
				case *ast.ValueSpec:
					for i, name := range n.Names {
						if i < len(n.Values) {
							add(name.Name, n.Values[i])
						}
					}
				case *ast.AssignStmt:
					if len(n.Lhs) == len(n.Rhs) && (n.Tok == token.ASSIGN || n.Tok == token.DEFINE) {
						for i, x := range n.Lhs {
							add(nameOf(p.info, x), n.Rhs[i])
						}
					}
				}
				return true
			})
		}
	}
	return list
}

// nameOf returns the last name in x, or the text of a constant key.
func nameOf(info *types.Info, x ast.Expr) string {
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.IndexExpr:
		return nameOf(info, x.Index)
	default:
		if v := info.Types[x].Value; v != nil && v.Kind() == constant.String {
			return constant.StringVal(v)
		}
	}
	return ""
}
