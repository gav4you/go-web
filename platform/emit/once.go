package emit

import "go/ast"

// What Go does once, page code has to do once, too. The translator evaluates many values
// before their turn, see ahead, keep and hold, and has to take each of them from its variable
// later. Where it forgets this, a page would do something twice, and nobody would hear of it.
// That is a mistake in the translator. So it looks for such mistakes itself, and stops the
// build when it finds one.

// keepAs notes that name has the value of e from now on. Someone has to ask for it.
func (f *fn) keepAs(e ast.Expr, name string) {
	f.kept[e] = name
	f.waiting = append(f.waiting, e)
}

// keptName returns the name that has the value of e, or "" if there is none.
func (f *fn) keptName(e ast.Expr) string {
	name := f.kept[e]
	if name != "" {
		f.asked[e] = true
	}
	return name
}

// complete looks whether someone has asked for all values that were kept. It is called at the
// end of a function.
func (f *fn) complete() {
	if len(f.b.errs) == 0 {
		for _, e := range f.waiting {
			if !f.asked[e] {
				f.b.fail(e.Pos(), "Go Web has forgotten here what it had already worked out. Please report this")
			}
		}
	}
	f.waiting = nil
}

// once says that the call or the function literal e is being translated.
func (f *fn) once(e ast.Expr) {
	if f.did[e] && len(f.b.errs) == 0 {
		f.b.fail(e.Pos(), "Go Web would do this twice. Please report this")
	}
	f.did[e] = true
}
