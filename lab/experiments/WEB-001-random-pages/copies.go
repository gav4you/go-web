package main

import (
	"fmt"
	"go/ast"
	"go/types"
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
					parts = append(parts, s.renamed(fmt.Sprint("_", len(parts)+1)))
				}
				if len(parts) > 0 {
					what := "the original"
					if side == copied {
						what = "the copy"
					}
					page := strings.Join(parts, "\n")
					page += "\nfunc body() {\n"
					for i := range parts {
						page += fmt.Sprintf("\tbody_%d()\n", i+1)
					}
					pages = append(pages, sample{fmt.Sprintf("%s to %s, and %s changes", value, name, what), withImports(page + "}\n")})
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
// fit into one, and each has its own types.
func (s source) renamed(ending string) string {
	own := func(o types.Object) bool {
		return o != nil && o.Pkg() != nil && o.Parent() == o.Pkg().Scope() && o.Pkg().Path() == "page"
	}
	var cuts []cut
	for _, names := range []map[*ast.Ident]types.Object{s.info.Defs, s.info.Uses} {
		for id, o := range names {
			// An embedded field has the name of its type.
			if f, ok := o.(*types.Var); ok && f.Embedded() {
				t := types.Unalias(f.Type())
				if p, ok := t.(*types.Pointer); ok {
					t = types.Unalias(p.Elem())
				}
				if n, ok := t.(*types.Named); ok {
					o = n.Obj()
				}
			}
			if own(o) {
				cuts = append(cuts, s.cut(id.End(), id.End(), ending))
			}
		}
	}
	code := s.apply(cuts...)
	return code[strings.Index(code, ")\n")+2:]
}
