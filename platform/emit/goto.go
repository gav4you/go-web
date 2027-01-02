package emit

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// JavaScript has no goto. But it can leave a block that has a name, and begin a loop with a
// name again. So the statements between a goto and a label further down are such a block, and
// everything from a label that something jumps back to is such a loop, which ends after one
// round if nothing jumps:
//
//	again:                            again:for(;;){
//		n++                               done:{n++;
//		if n > 9 { goto done }            if(n>9)break done;
//		goto again                        continue again;}
//	done:
//		return n                          return n;break;}
//
// A block can't begin outside of a loop and end inside. A goto that leads into the middle of
// such a loop goes to its beginning first, with a variable that says to go on from there.

// stretch is a part of a list of statements that is a block or a loop for a goto.
type stretch struct {
	from, to int
	frame    frame
	on       string // the variable that says at the beginning to go on to the end, or ""
	last     bool   // whether this is where it wants to go
}

// block translates a list of statements.
func (f *fn) block(list []ast.Stmt) {
	stretches, vars := f.stretches(list)
	for _, v := range vars {
		f.line("let " + v + "=0;")
	}
	var open []*stretch
	for i := range len(list) + 1 {
		for n := len(open) - 1; n >= 0 && open[n].to == i; n-- {
			if open[n].frame.loop {
				f.line("break;")
			}
			f.indent--
			f.line("}")
			f.around = f.around[:len(f.around)-1]
			open = open[:n]
		}
		for _, s := range stretches {
			if s.from != i {
				continue
			}
			head := s.frame.label + "{"
			if s.frame.loop {
				head = s.frame.label + "for(;;){"
			}
			f.line(head)
			f.indent++
			f.around = append(f.around, &s.frame)
			open = append(open, s)
			if s.on != "" {
				f.line("if(" + s.on + "){")
				f.indent++
				if s.last {
					f.line(s.on + "=0;")
				}
				f.line("break " + strings.TrimSuffix(s.frame.label, ":") + ";")
				f.indent--
				f.line("}")
			}
		}
		if i < len(list) {
			f.stmt(list[i])
		}
	}
}

// stretches returns the blocks and loops that a list of statements needs for the gotos in it,
// those that begin first and are around others first, and the names of variables for gotos that lead into a loop.
func (f *fn) stretches(list []ast.Stmt) (all []*stretch, vars []string) {
	labels := map[types.Object]int{}
	for i, s := range list {
		for l, ok := s.(*ast.LabeledStmt); ok; l, ok = l.Stmt.(*ast.LabeledStmt) {
			if o := f.p.info.Defs[l.Label]; o != nil {
				labels[o] = i
			}
		}
	}
	if len(labels) == 0 {
		return nil, nil
	}

	// Where something jumps back to, and for the other gotos the first one to each label.
	first := map[types.Object]int{}
	var order []types.Object
	for i, s := range list {
		ast.Inspect(s, func(n ast.Node) bool {
			b, ok := n.(*ast.BranchStmt)
			if !ok || b.Tok != token.GOTO {
				return true
			}
			o := f.p.info.Uses[b.Label]
			to, ok := labels[o]
			if !ok {
				return true
			}
			if b.Pos() > o.Pos() {
				if !slices.ContainsFunc(all, func(s *stretch) bool { return s.frame.to == o }) {
					all = append(all, &stretch{from: to, to: len(list), frame: frame{label: f.temp() + ":", loop: true, to: o}})
				}
			} else if _, ok := first[o]; !ok {
				first[o] = i
				order = append(order, o)
			}
			return true
		})
	}
	loops := slices.Clone(all)
	slices.SortStableFunc(loops, func(a, b *stretch) int { return a.from - b.from })
	for _, o := range order {
		from, to, on := first[o], labels[o], ""
		label := f.temp() + ":"
		for _, l := range loops {
			if l.from <= from || l.from >= to {
				continue
			}
			s := &stretch{from: from, to: l.from, frame: frame{label: label, to: o}, on: on}
			if on == "" {
				on = f.temp()
				vars = append(vars, on)
			}
			s.frame.on = on
			all = append(all, s)
			from = l.from
		}
		all = append(all, &stretch{from: from, to: to, frame: frame{label: label, to: o}, on: on, last: true})
	}

	// Two of them can't overlap. Go doesn't let a goto jump over the declaration of a variable,
	// so a block may begin earlier.
	for changed := true; changed; {
		changed = false
		for _, a := range all {
			for _, b := range all {
				if a.from < b.from && b.from < a.to && a.to < b.to {
					b.from, changed = a.from, true
				}
			}
		}
	}
	slices.SortStableFunc(all, func(a, b *stretch) int { return cmp.Or(a.from-b.from, b.to-a.to) })
	return all, vars
}

// jumpTo translates a goto.
func (f *fn) jumpTo(x *ast.BranchStmt) {
	o := f.p.info.Uses[x.Label]
	back := x.Pos() > o.Pos()
	at := len(f.around) - 1
	for f.around[at].to != o || f.around[at].loop != back {
		at--
	}
	if on := f.around[at].on; on != "" {
		f.line(on + "=1;")
	}
	tok := token.BREAK
	if back {
		tok = token.CONTINUE
	}
	f.line(f.jump(jump{at, tok}, true) + ";")
}

// needsName reports whether a break or continue for the loop or switch s needs a name, because it
// may stand in a loop for a goto.
func (f *fn) needsName(s ast.Stmt) bool {
	found := false
	ast.Inspect(s, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BranchStmt:
			o := f.p.info.Uses[n.Label]
			found = found || n.Tok == token.GOTO && n.Pos() > o.Pos() && s.Pos() <= o.Pos()
		}
		return !found
	})
	return found
}
