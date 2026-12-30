package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"hash/fnv"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// A page can say that some of its parts move to other packages, which it imports. The number decides which
// ones. An action that is in another package can load later.
var divided = regexp.MustCompile(`(?m)^// Divided (\d+): `)

// An act is a function of a page that is an action of its own.
var act = regexp.MustCompile(`(?m)^func (act\d+)\(\) \{`)

// undivided returns the same page in one package. Everything in it stays at its place.
func undivided(code string) string { return strings.Replace(code, "// Divided ", "// divided ", 1) }

// A part is one of the packages of a page.
type part struct {
	path string // its import path
	name string
	code string
	acts map[string]string // the functions of its actions, by the names in the page
}

// parts returns the packages of a page. All of them are in the directory page.
func (c *checker) parts(page, code string) []part {
	one := part{path: "example.test/" + page, name: page, code: strings.Replace(code, "package page", "package "+page, 1), acts: map[string]string{}}
	for _, m := range act.FindAllStringSubmatch(code, -1) {
		one.acts[m[1]] = m[1]
	}
	m := divided.FindStringSubmatch(code)
	if m == nil {
		return []part{one}
	}
	s := c.check(code)
	for _, same := range []bool{true, false} {
		if parts := (&division{source: s, number: m[1], same: same}).run(one.path, page); c.checkParts(parts) == nil {
			return parts
		}
	}
	return []part{one}
}

// checkParts says whether Go accepts the packages.
func (c *checker) checkParts(parts []part) error {
	all := known(maps.Clone(c.pkgs))
	for _, p := range parts {
		files := token.NewFileSet()
		f, err := parser.ParseFile(files, "part.go", p.code, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if all[p.path], err = (&types.Config{Importer: all}).Check(p.path, files, []*ast.File{f}, nil); err != nil {
			return err
		}
	}
	return nil
}

// known has the packages that others can import.
type known map[string]*types.Package

func (k known) Import(path string) (*types.Package, error) {
	if k[path] == nil {
		return nil, errors.New("no package " + path)
	}
	return k[path], nil
}

// A division moves declarations of a page to other packages.
type division struct {
	source
	number string
	same   bool // the packages may use the same names for different things
	list   []*piece
	owner  map[types.Object]*piece // of what the page declares
	names  map[types.Object]string // the new ones
	paths  []string                // of the packages
	local  []string                // how others call them
}

// A piece is what has to stay together: declarations that need each other, and a type with its methods.
type piece struct {
	name  string
	decls []ast.Decl
	needs map[*piece]bool
	group *piece  // one for all that need each other
	home  int     // its package
	only  [4]bool // an action in this package needs it
	state int     // for groups
	low   int
}

// The packages. base is imported by all others, and only the page imports left and right.
const (
	base = iota
	left
	right
	top
)

// pick returns a number below n that only depends on the page and on this name.
func (d *division) pick(name string, n int) int {
	h := fnv.New64a()
	fmt.Fprint(h, d.number, " ", name)
	return int(h.Sum64() >> 7 % uint64(n))
}

func (d *division) run(path, name string) []part {
	d.collect()
	d.assign()
	d.rename()
	names := []string{"base", "left", "right", name}
	d.paths, d.local = []string{path + "/base", path + "/left", path + "/right", path}, slices.Clone(names)
	if d.pick("lib", 10) == 0 {
		// Two packages with the same name.
		d.paths[left], names[left], d.local[left] = path+"/left/lib", "lib", "lib"
		d.paths[right], names[right], d.local[right] = path+"/right/lib", "lib", "lib2"
	}
	var parts []part
	for home := range d.paths {
		p := part{path: d.paths[home], name: names[home], acts: map[string]string{}}
		imports, text := map[string]string{}, ""
		for _, decl := range d.file.Decls {
			i := slices.IndexFunc(d.list, func(x *piece) bool { return slices.Contains(x.decls, decl) })
			if i < 0 || d.list[i].home != home {
				continue
			}
			text += "\n" + d.text(decl, home, imports) + "\n"
			if f, ok := decl.(*ast.FuncDecl); ok && strings.HasPrefix(f.Name.Name, "act") {
				p.acts[f.Name.Name] = d.names[d.info.Defs[f.Name]]
			}
		}
		if text == "" {
			continue
		}
		if home == top && strings.Contains(d.code, "// Readable") {
			p.code = "// Readable\n\n"
		}
		p.code += "package " + p.name + "\n\nimport (\n"
		for _, name := range slices.Sorted(maps.Keys(imports)) {
			p.code += fmt.Sprintf("\t%s %q\n", name, imports[name])
		}
		p.code += ")\n" + text
		parts = append(parts, p)
	}
	return parts
}

// collect finds the pieces and what they need.
func (d *division) collect() {
	d.owner = map[types.Object]*piece{}
	starts := 0
	for _, decl := range d.file.Decls {
		x := &piece{needs: map[*piece]bool{}, decls: []ast.Decl{decl}}
		switch decl := decl.(type) {
		case *ast.GenDecl:
			if decl.Tok == token.IMPORT {
				continue
			}
			for _, s := range decl.Specs {
				names := []*ast.Ident{}
				switch s := s.(type) {
				case *ast.TypeSpec:
					names = append(names, s.Name)
				case *ast.ValueSpec:
					names = s.Names
				}
				for _, id := range names {
					x.name = id.Name
					d.owner[d.info.Defs[id]] = x
				}
			}
		case *ast.FuncDecl:
			if x.name = decl.Name.Name; decl.Recv != nil {
				continue
			}
			if x.name == "init" {
				starts++
				x.name = fmt.Sprint("init", starts)
				break
			}
			d.owner[d.info.Defs[decl.Name]] = x
		}
		d.list = append(d.list, x)
	}
	for _, decl := range d.file.Decls {
		if f, ok := decl.(*ast.FuncDecl); ok && f.Recv != nil {
			t := d.info.Defs[f.Name].(*types.Func).Signature().Recv().Type()
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			x := d.owner[t.(*types.Named).Obj()]
			x.decls = append(x.decls, decl)
		}
	}
	for _, x := range d.list {
		for _, decl := range x.decls {
			ast.Inspect(decl, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if y := d.owner[d.info.Uses[id]]; y != nil && y != x {
						x.needs[y] = true
					}
				}
				return true
			})
		}
	}
}

// assign gives every piece a package. What it needs has to be in the same one, or in one that this imports.
func (d *division) assign() {
	// What an action in left needs is in left or in base.
	var only func(x *piece, home int)
	only = func(x *piece, home int) {
		if x.only[home] {
			return
		}
		x.only[home] = true
		for y := range x.needs {
			only(y, home)
		}
	}
	for _, x := range d.list {
		if strings.HasPrefix(x.name, "act") {
			if home := []int{left, left, right, right, top}[d.pick(x.name, 5)]; home != top {
				only(x, home)
			}
		}
	}
	// Tarjan's algorithm finds what needs each other, and before that everything that it needs.
	var stack []*piece
	count := 0
	var visit func(x *piece)
	visit = func(x *piece) {
		count++
		x.state, x.low = count, count
		stack = append(stack, x)
		for _, y := range d.list { // in a fixed order
			if !x.needs[y] {
				continue
			}
			if y.state == 0 {
				visit(y)
				x.low = min(x.low, y.low)
			} else if y.group == nil {
				x.low = min(x.low, y.state)
			}
		}
		if x.low < x.state {
			return
		}
		i := slices.Index(stack, x)
		group := slices.Clone(stack[i:])
		stack = stack[:i]
		for _, y := range group {
			y.group = x
		}
		home := d.home(group)
		for _, y := range group {
			y.home = home
		}
	}
	for _, x := range d.list {
		if x.state == 0 {
			visit(x)
		}
	}
}

// home finds a package for pieces that need each other.
func (d *division) home(group []*piece) int {
	fits := func(home int) bool {
		for _, x := range group {
			if x.name == "body" && home != top {
				return false
			}
			for _, other := range []int{left, right} {
				if x.only[other] && home != base && home != other {
					return false
				}
			}
			for y := range x.needs {
				if y.group != x.group && y.home != base && y.home != home {
					return false
				}
			}
		}
		return true
	}
	wants := [][]int{
		{base, base, base, top, top},
		{base, base, left, left, left, left, top},
		{base, base, left, left, left, right, right, right, top},
	}[d.pick("homes", 3)]
	home := wants[d.pick(group[0].name, len(wants))]
	for _, x := range group {
		if strings.HasPrefix(x.name, "act") && (x.only[left] || x.only[right]) {
			// Only in a package that isn't imported by others it can load later.
			if home = left; x.only[right] {
				home = right
			}
		}
		if slices.Contains([]string{"start", "spent", "enough", "full", "clip", "bytes", "runes"}, x.name) {
			home = base // everything needs these
		}
	}
	for _, home := range []int{home, left, right, top, base} {
		if fits(home) {
			return home
		}
	}
	return top
}

// rename gives new names to everything that other packages can't use with the old ones.
func (d *division) rename() {
	d.names = map[types.Object]string{}
	again := d.same && d.pick("names", 2) == 0
	count := map[string]int{}
	for _, decl := range d.file.Decls {
		ast.Inspect(decl, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			obj := d.info.Defs[id]
			if obj == nil || id.Name == "_" || id.Name == "body" || id.Name == "init" {
				return true
			}
			x := d.owner[obj]
			v, isVar := obj.(*types.Var)
			f, isFunc := obj.(*types.Func)
			switch {
			case x != nil && again:
				// Every package counts from 0.
				kind := fmt.Sprintf("%T", obj)
				kind = kind[strings.Index(kind, ".")+1:][:1]
				key := fmt.Sprint(kind, x.home)
				d.names[obj] = fmt.Sprint(kind, count[key])
				count[key]++
			case x != nil, isVar && v.IsField(), isFunc && f.Signature().Recv() != nil:
				if !obj.Exported() {
					d.names[obj] = "X" + id.Name
				}
			}
			return true
		})
	}
	// An embedded field has the name of its type.
	for _, decl := range d.file.Decls {
		ast.Inspect(decl, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := d.info.Defs[id].(*types.Var); ok && v.Embedded() {
					if name := d.names[d.info.Uses[id]]; name != "" {
						d.names[v] = name
					}
				}
			}
			return true
		})
	}
}

// text returns a declaration as it is written in the package home, and notes what it has to import.
func (d *division) text(decl ast.Decl, home int, imports map[string]string) string {
	var cuts []cut
	at := func(p token.Pos) int { return int(p - decl.Pos()) }
	ast.Inspect(decl, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Field:
			// What had no capital letter wasn't a part of any JSON.
			if len(n.Names) > 0 {
				if v, ok := d.info.Defs[n.Names[0]].(*types.Var); ok && v.IsField() && !v.Exported() {
					end := n.Type.End()
					if n.Tag != nil {
						end = n.Tag.End()
					}
					cuts = append(cuts, cut{at(n.Type.End()), at(end), " `json:\"-\"`"})
				}
			}
		case *ast.Ident:
			obj := d.info.Uses[n]
			if obj == nil {
				obj = d.info.Defs[n]
			}
			if p, ok := obj.(*types.PkgName); ok {
				imports[n.Name] = p.Imported().Path()
				return true
			}
			name := n.Name
			if d.names[obj] != "" {
				name = d.names[obj]
			}
			if x := d.owner[obj]; x != nil && x.home != home {
				imports[d.local[x.home]] = d.paths[x.home]
				name = d.local[x.home] + "." + name
			}
			if name != n.Name {
				cuts = append(cuts, cut{at(n.Pos()), at(n.End()), name})
			}
		}
		return true
	})
	slices.SortStableFunc(cuts, func(a, b cut) int { return a.from - b.from })
	text := d.code[decl.Pos()-d.file.FileStart : decl.End()-d.file.FileStart]
	var b strings.Builder
	last := 0
	for _, c := range cuts {
		b.WriteString(text[last:c.from] + c.with)
		last = c.to
	}
	return b.String() + text[last:]
}
