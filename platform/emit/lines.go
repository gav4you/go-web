package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

// When a page stops, the browser names a place in the JavaScript. The code here
// notes from which line of Go each piece of a module comes.
//
// While a module is put together, marks stand in its code. Each says where the
// code after it comes from, as a number between two bytes that no JavaScript
// has. finish takes them out again, so they never change what a page runs.

// srcLine is a line of a source file. The empty one stands for code that has no
// source, such as the runtime.
type srcLine struct {
	file string // its import path with its name, such as example.org/shop/cart/cart.go
	line int
	name string // the function that starts there, or ""
}

// line returns the line of pos, as Go names it when a program was built with
// -trimpath: without the directories of the computer that built it. What goes wrong
// in the directory library belongs to the line that called it.
func (prog *Program) line(p *pkg, pos token.Pos) srcLine {
	if !pos.IsValid() || p == nil || prog.lib[p.path] == p {
		return srcLine{}
	}
	at := prog.fset.Position(pos)
	name, err := filepath.Rel(p.dir, at.Filename)
	if err != nil || !filepath.IsLocal(name) {
		name = filepath.Base(at.Filename)
	}
	return srcLine{file: path.Join(p.path, filepath.ToSlash(name)), line: at.Line}
}

// mark returns the mark for a line.
func (b *builder) mark(at srcLine) string {
	n, known := b.marks[at]
	if !known {
		n = len(b.lines)
		b.marks[at] = n
		b.lines = append(b.lines, at)
	}
	return "\x01" + strconv.Itoa(n) + "\x01"
}

var marks = regexp.MustCompile("\x01[0-9]+\x01")

// bare returns code without its marks.
func bare(code string) string { return marks.ReplaceAllString(code, "") }

// here returns the mark for the line that f translates.
func (f *fn) here() string { return f.b.mark(f.b.prog.line(f.p, f.at)) }

// own returns code that the translator adds of its own, such as a function around
// something. Nobody wrote it, so it has no line.
func (f *fn) own(code string) string { return f.b.mark(srcLine{}) + code + f.here() }

// from translates something that stands at pos. If that is on another line than
// the code around it, the result says so.
func (f *fn) from(pos token.Pos, translate func() js) js {
	around, before := f.at, f.here()
	f.at = pos
	x, own := translate(), f.here()
	f.at = around
	if own != before {
		x.s = own + x.s + before
	}
	return x
}

// spot returns the position that Go names when e fails, which is that of its
// operator.
func spot(e ast.Expr) token.Pos {
	switch x := e.(type) {
	case *ast.CallExpr:
		return x.Lparen
	case *ast.IndexExpr:
		return x.Lbrack
	case *ast.SliceExpr:
		return x.Lbrack
	case *ast.BinaryExpr:
		return x.OpPos
	case *ast.SelectorExpr:
		return x.X.End() // the dot has to be on this line
	}
	return e.Pos()
}

// origin returns the line where a part of a page begins.
func (b *builder) origin(d *decl) srcLine {
	var name string
	switch d.kind {
	case funcDecl:
		// As Go writes it: form.Entry.Price or form.(*Entry).Add, and with [...] for the
		// types in generic code.
		fn := d.pkg.info.Defs[d.src.Name].(*types.Func)
		some := ""
		if made := b.prog.made[fn]; made != nil {
			fn, some = made.of, "[...]"
		}
		name = fn.Name()
		if n := receiver(fn); n == nil {
			name += some
		} else if _, ok := types.Unalias(fn.Signature().Recv().Type()).(*types.Pointer); ok {
			name = "(*" + n.Obj().Name() + some + ")." + name
		} else {
			name = n.Obj().Name() + some + "." + name
		}
	case varDecl:
		name = d.v.Name()
	case startDecl:
		name = "init"
	default:
		return srcLine{}
	}
	at := b.prog.line(d.pkg, d.pos)
	if at.file != "" {
		at.name = d.pkg.types.Name() + "." + name
	}
	return at
}

// finish takes the marks out of the code of a module, and says what they said.
func (b *builder) finish(code string) (string, []sourcemap.Piece) {
	if i := strings.Index(code, yields_); i >= 0 {
		panic("emit: something waits in a function that isn't a generator: " + code[max(i-200, 0):min(i+200, len(code))])
	}
	var out strings.Builder
	var pieces []sourcemap.Piece
	var at, last srcLine
	row, column := 0, 0
	for i, text := range strings.Split(code, "\x01") {
		if i%2 == 1 {
			n, _ := strconv.Atoi(text)
			at = b.lines[n]
			continue
		}
		out.WriteString(text)
		for line := range strings.Lines(text) {
			// A piece ends with its line, so the next line needs one of its own.
			if at != last || column == 0 {
				pieces = append(pieces, sourcemap.Piece{Row: row, Column: column, File: at.file, Line: at.line, Name: at.name})
				at.name = "" // only where it starts
				last = at
			}
			if strings.HasSuffix(line, "\n") {
				row, column = row+1, 0
				continue
			}
			for _, r := range line {
				column += utf16.RuneLen(r)
			}
		}
	}
	return out.String(), pieces
}
