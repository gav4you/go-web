package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Go's own test programs are in the folder test of its source: each file is a program, and its first
// line says "// run". A program that finds a mistake panics or leaves with an error.

// goTests reads them. What a page does in another way is taken out: printing and leaving.
func goTests() ([]*test, error) {
	root, err := command(".", nil, "go", "env", "GOROOT")
	if err != nil {
		return nil, err
	}
	folder := filepath.Join(strings.TrimSpace(root), "test")
	var tests []*test
	err = filepath.WalkDir(folder, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".go" {
			return err
		}
		text, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		first, _, _ := strings.Cut(string(text), "\n")
		if first = strings.TrimSpace(first); first != "// run" && !strings.HasPrefix(first, "// run ") {
			return nil
		}
		code, err := asPackage(file, text)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(folder, file)
		tests = append(tests, &test{name: filepath.ToSlash(name), code: code})
		return err
	})
	return tests, err
}

// asPackage turns a program into the package prog, whose GoWebRun does what main did.
func asPackage(file string, text []byte) (string, error) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, file, text, parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	return packaged(set, f, quiet)
}

// packaged does the same with a program that has been read, and changes each of its lists of statements.
func packaged(set *token.FileSet, f *ast.File, change func(list []ast.Stmt)) (string, error) {
	f.Name.Name = "prog"
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Recv == nil && n.Name.Name == "main" {
				n.Name.Name = "goWebMain"
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "main" {
				id.Name = "goWebMain"
			}
		case *ast.BlockStmt:
			change(n.List)
		case *ast.CaseClause:
			change(n.Body)
		case *ast.CommClause:
			change(n.Body)
		}
		return true
	})
	unused(f)
	var b bytes.Buffer
	if err := format.Node(&b, set, f); err != nil {
		return "", err
	}
	b.WriteString(goWebRun)
	return b.String(), nil
}

const goWebRun = "\n\nvar GoWebOut string\n\nfunc GoWebRun() {\n\tgoWebMain()\n\tGoWebOut = \"done\"\n}\n"

// quiet replaces the statements that print or leave. What they would have printed is still calculated.
func quiet(list []ast.Stmt) {
	for i, s := range list {
		statement, ok := s.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := statement.X.(*ast.CallExpr)
		if !ok {
			continue
		}
		leaves := false
		switch f := call.Fun.(type) {
		case *ast.Ident:
			if f.Name != "print" && f.Name != "println" {
				continue
			}
		case *ast.SelectorExpr:
			x, ok := f.X.(*ast.Ident)
			if !ok {
				continue
			}
			name := x.Name + "." + f.Sel.Name
			leaves = slices.Contains([]string{"os.Exit", "log.Fatal", "log.Fatalf", "log.Fatalln"}, name)
			if !leaves && !slices.Contains([]string{"fmt.Print", "fmt.Printf", "fmt.Println", "log.Print", "log.Printf", "log.Println"}, name) {
				continue
			}
		default:
			continue
		}
		var body []ast.Stmt
		for _, x := range call.Args {
			if _, constant := x.(*ast.BasicLit); !constant {
				body = append(body, &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{x}})
			}
		}
		if leaves {
			text := &ast.BasicLit{Kind: token.STRING, Value: `"exit"`}
			body = append(body, &ast.ExprStmt{X: &ast.CallExpr{Fun: ast.NewIdent("panic"), Args: []ast.Expr{text}}})
		}
		list[i] = &ast.BlockStmt{List: body}
	}
}

// unused renames the imports to _ that nothing uses any more.
func unused(f *ast.File) {
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := s.X.(*ast.Ident); ok {
				used[x.Name] = true
			}
		}
		return true
	})
	for _, s := range f.Imports {
		if name, _ := strconv.Unquote(s.Path.Value); s.Name == nil && slices.Contains([]string{"fmt", "os", "log"}, name) && !used[name] {
			s.Name = ast.NewIdent("_")
		}
	}
}
