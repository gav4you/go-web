package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gav4you/go-web/platform/internal/grid/values"
)

// listJumps lists functions whose statements jump to each other by chance, with goto, break and
// continue: forwards, backwards, out of loops and into the middle of what another goto goes over.
func listJumps() {
	for i := range 700 {
		name := fmt.Sprintf("jumps_%03d", i)
		add(name, []string{"x", "30"}, "s.I(run_"+name+"(s, x))")
		j := &jumper{roll: values.Dice(i)}
		b := j.body(3)
		j.aim(b, nil)
		// Nothing jumps any more when left is used up, so all of them end.
		j.text.WriteString("func run_" + name + "(s *State, x int) (r int) {\nleft := 40\nvar fs []func() int\n")
		j.write(b, "")
		j.text.WriteString("for _, f := range fs {\ns.I(f())\n}\ns.I(left)\nreturn r + x\n}\n")
		fns[len(fns)-1].code = j.text.String()
	}
}

type jumper struct {
	roll  func(int) int
	count int // of names
	text  strings.Builder
}

// statement is a statement of such a function.
type statement struct {
	text string // of one without other statements in it
	// Others have a list of statements behind each head.
	heads  []string
	bodies []*body

	jump     string // what it does at the end: "goto", "break" or "continue"
	declares bool   // whether it declares a variable, which Go lets no goto jump over
	last     bool   // whether Go wants nothing after it, not even a label
	loop     bool   // whether continue can name it, and break, too
	choice   bool   // whether only break can name it
	literal  bool   // whether a function literal is around its bodies, which no jump leaves
	label    string // the name for break and continue
}

type body struct {
	list   []*statement
	labels map[int][]string // the labels before each statement, and those at the end
}

// spot is a statement in a body.
type spot struct {
	body *body
	at   int
}

func (p spot) statement() *statement { return p.body.list[p.at] }

func (j *jumper) name(kind string) string {
	j.count++
	return fmt.Sprintf("%s%d", kind, j.count)
}

// step changes x, so that the conditions after it are other ones, and takes a note.
func (j *jumper) step() string {
	j.count++
	return fmt.Sprintf("x = (x*7 + %d) %% 1009\ns.I(x)", j.count)
}

func (j *jumper) condition() string {
	by := j.roll(4) + 2
	return fmt.Sprintf("x%%%d %s %d", by, []string{"==", "!=", "<"}[j.roll(3)], j.roll(by))
}

func (j *jumper) body(depth int) *body {
	b := &body{labels: map[int][]string{}}
	for range j.roll(4) + 2 {
		b.list = append(b.list, j.statement(depth))
	}
	return b
}

func (j *jumper) statement(depth int) *statement {
	what := j.roll(20)
	if depth == 0 {
		what = j.roll(11)
	}
	switch what {
	case 0, 1, 2:
		return &statement{text: j.step()}
	case 3, 4, 5, 6:
		return &statement{text: "if left--; left > 0 && " + j.condition() + " {", jump: "goto"}
	case 7:
		return &statement{text: "if left--; left <= 0 {\nreturn x\n}\nif true {", jump: "goto"}
	case 8:
		return &statement{text: "if " + j.condition() + " {", jump: []string{"break", "continue"}[j.roll(2)]}
	case 9: // each time that something passes here, there is a new variable
		v := j.name("v")
		return &statement{text: fmt.Sprintf("%s := x\nfs = append(fs, func() int { %[1]s++; return %[1]s })\n%[1]s += 10000", v), declares: true}
	case 10:
		return &statement{text: []string{"defer func(n int) { s.I(n + x) }(x)", "if x%17 == 3 {\nreturn left\n}", "r += x"}[j.roll(3)]}
	case 11:
		return &statement{heads: []string{"{"}, bodies: []*body{j.body(depth - 1)}}
	case 12:
		return &statement{heads: []string{"if " + j.condition() + " {"}, bodies: []*body{j.body(depth - 1)}}
	case 13:
		v := j.name("v")
		return &statement{heads: []string{"if " + v + " := x % 5; " + v + " > 2 {", "} else {\ns.I(" + v + ")"}, bodies: []*body{j.body(depth - 1), j.body(depth - 1)}}
	case 14:
		heads := []string{"switch x % 4 {\ncase 0, 3:", "case 1:", "default:"}
		if j.roll(2) == 0 {
			heads[0] = "switch {\ncase " + j.condition() + ":"
			heads[1] = "case " + j.condition() + ":"
		}
		s := &statement{heads: heads, choice: true}
		for i := range heads {
			b := j.body(depth - 1)
			if i < 2 && j.roll(3) == 0 {
				b.list = append(b.list, &statement{text: "fallthrough", last: true})
			}
			s.bodies = append(s.bodies, b)
		}
		return s
	case 15:
		return &statement{heads: []string{"s.I(func() int {"}, bodies: []*body{j.body(depth - 1)}, literal: true}
	}
	v := j.name("i")
	head := []string{
		"for V := range 3 {\ns.I(V)",
		"for V := 0; V < 3; V++ {\ns.I(V)",
		"for V := range Upto(s, 3) {\ns.I(V)",
		"for V := range Upto(s, 2) {\nfs = append(fs, func() int { V++; return V })",
		"for V, w := range []int{x, 5} {\ns.I(V + w)",
		"for left > 0 && x%7 != 0 {\nleft--",
		"for {\nif left--; left <= 0 || x%5 == 1 {\nbreak\n}",
	}[j.roll(7)]
	return &statement{heads: []string{strings.ReplaceAll(head, "V", v)}, bodies: []*body{j.body(depth - 1)}, loop: true}
}

// aim says where the jumps in a body go, and gives these places labels.
func (j *jumper) aim(b *body, around []spot) {
	for i, s := range b.list {
		here := append(slices.Clip(around), spot{b, i})
		switch s.jump {
		case "goto":
			var to []spot
			for _, p := range here {
				for at := range len(p.body.list) + 1 {
					if at > 0 && p.body.list[at-1].last || at > p.at+1 && p.body.list[at-1].declares {
						break
					}
					to = append(to, spot{p.body, at})
				}
			}
			p := to[j.roll(len(to))]
			labels := p.body.labels[p.at]
			if p.at < len(p.body.list) && p.statement().label != "" {
				labels = append(slices.Clip(labels), p.statement().label)
			}
			if len(labels) == 0 || j.roll(3) == 0 {
				labels = []string{j.name("L")}
				p.body.labels[p.at] = append(p.body.labels[p.at], labels[0])
			}
			s.text += "\ngoto " + labels[j.roll(len(labels))] + "\n}"
		case "break", "continue":
			var out []*statement
			for _, p := range around {
				if o := p.statement(); o.loop || o.choice && s.jump == "break" {
					out = append(out, o)
				}
			}
			switch {
			case out == nil:
				s.text += "\n" + j.step() + "\n}"
			case j.roll(2) == 0:
				s.text += "\n" + s.jump + "\n}"
			default:
				o := out[j.roll(len(out))]
				if o.label == "" {
					o.label = j.name("L")
				}
				s.text += "\n" + s.jump + " " + o.label + "\n}"
			}
		}
		if s.literal {
			here = nil
		}
		for _, inner := range s.bodies {
			j.aim(inner, here)
		}
	}
}

// write writes the statements of a body. Go wants one after a label, but not before a }.
func (j *jumper) write(b *body, end string) {
	for i, s := range append(slices.Clip(b.list), nil) {
		for _, l := range b.labels[i] {
			j.text.WriteString(l + ":\n")
		}
		if s == nil {
			j.text.WriteString(end)
			break
		}
		if s.label != "" {
			j.text.WriteString(s.label + ":\n")
		}
		j.text.WriteString(s.text)
		for i, inner := range s.bodies {
			j.text.WriteString(s.heads[i] + "\n")
			end := ""
			if s.choice {
				end = ";\n"
			}
			j.write(inner, end)
		}
		if s.literal {
			j.text.WriteString("return x\n}())")
		} else if s.bodies != nil {
			j.text.WriteString("}")
		}
		j.text.WriteString("\n")
	}
}
