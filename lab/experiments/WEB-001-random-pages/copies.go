package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// copies writes a page for every place that a struct or an array is copied from and every place that it is copied to.
// Each has all ways to change one of the two, each with types and variables of its own, and then shows both. Half of
// the pages change what is copied, and the others change the copy.
func (c *checker) copies() (pages []sample, err error) {
	kinds := map[string][]string{}
	for _, row := range append(readTable("forms/types.txt"), readTable("copies/types.txt")...) {
		kinds[row[0]] = row[1:]
	}
	targets, changes := readTable("copies/targets.txt"), readTable("copies/changes.txt")
	used := map[string]bool{}
	for _, source := range readTable("copies/sources.txt") {
		kind, value, original, before := source[0], source[1], source[2], ""
		if len(source) > 3 {
			before = source[3] + "; "
		}
		for _, target := range targets {
			name, copied, code := target[0], target[1], target[2]
			for _, side := range []string{original, copied} {
				var parts []string
				for _, change := range changes {
					if change[0] != kind {
						continue
					}
					first, after := replace(change[1], "V", side)+"; ", replace(change[2], "V", side)
					if change[1] == "-" {
						first = ""
					}
					if side == copied { // it isn't there before
						first, after = "", first+after
					}
					rest := fmt.Sprintf("%s; show(%s); show(%s)", after, original, copied)
					body := before + first + replace(code, "T", kind, "E", value, "REST", rest)
					part := declared("func body() { "+body+" }", replace(copyHelpers, "T", kind, "SHOW", kinds[kind][0]))
					s := c.check(withImports(part))
					if len(s.errs) > 0 {
						continue
					}
					for i, row := range [][]string{source, target, change} {
						used[fmt.Sprint(i, row)] = true
					}
					parts = append(parts, renamed(s.code, fmt.Sprint("_", len(parts)+1)))
				}
				if len(parts) > 0 {
					what := "the original"
					if side == copied {
						what = "the copy"
					}
					pages = append(pages, sample{fmt.Sprintf("%s to %s, and %s changes", value, name, what), joined(parts)})
				}
			}
		}
	}
	for i, file := range []string{"copies/sources.txt", "copies/targets.txt", "copies/changes.txt"} {
		for _, row := range readTable(file) {
			if !used[fmt.Sprint(i, row)] {
				return nil, noPage(file, row)
			}
		}
	}
	return pages, nil
}

// copyHelpers are functions and types that the pages need, for one type of value.
const copyHelpers = `
type holder struct{ v T; k int }

func (h holder) self() holder { return h }

func show(v T) { SHOW }

var b0 = true
`

// renamed returns the declarations of a page, with an ending at every name that the page declares. So several pages
// fit into one, and each has its own types. An embedded field has the name of its type, so it gets the ending, too.
func renamed(page, ending string) string {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "page.go", page, parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	own := map[string]bool{}
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			own[d.Name.Name] = own[d.Name.Name] || d.Recv == nil
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					own[spec.Name.Name] = true
				case *ast.ValueSpec:
					for _, name := range spec.Names {
						own[name.Name] = true
					}
				}
			}
		}
	}
	var code strings.Builder
	at := strings.Index(page, ")\n") + 2 // after the imports
	ast.Inspect(file, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && own[id.Name] && id.Name != "_" {
			end := files.Position(id.End()).Offset
			code.WriteString(page[at:end] + ending)
			at = end
		}
		return true
	})
	return code.String() + page[at:]
}

// joined puts what renamed returns into one page, which runs one after the other.
func joined(parts []string) string {
	page := strings.Join(parts, "\n") + "\nfunc body() {\n"
	for i := range parts {
		page += fmt.Sprintf("\tbody_%d()\n", i+1)
	}
	return pretty(withImports(page + "}\n")) // with a line for each statement, to count those that are refused
}
