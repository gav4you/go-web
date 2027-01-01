package page

import (
	"encoding/json"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// A call on the right of = can replace the struct or array that the left side is
// a part of. The value belongs into the new one.

type row struct {
	cells [2]int
	n     int
}

type shop struct {
	cells [2]int
	row   row
	rows  [2]row
	lists [2][]int
	turns int
}

func (b *shop) reset() int {
	*b = shop{turns: b.turns + 1}
	return 5 + b.turns
}

func (b *shop) renew() row {
	b.reset()
	return row{n: b.turns, cells: [2]int{8, 9}}
}

func (b *shop) list(n int) []int {
	b.reset()
	return []int{n}
}

func (b *shop) say(s *conform.State) {
	s.Int(b.cells[0], b.cells[1])
	s.Int(b.row.n, b.rows[0].n, b.rows[1].n, len(b.lists[0]), len(b.lists[1]), b.turns)
	s.Int(b.row.cells[0], b.row.cells[1])
	s.Int(b.rows[1].cells[0], b.rows[1].cells[1])
}

// framed has a row that it doesn't name.
type framed struct {
	row
	width int
}

// Nothing points to a pane or a window. But something points to a knob.
type knob struct{ n int }

type pane struct {
	n    int
	knob knob
	side [2]knob
}

type window struct {
	pane  pane
	panes [2]pane
}

var (
	tray  = [3]int{1, 2, 3}
	trays [2][2]int
	house window
)

func empty(n int) int {
	tray, trays, house = [3]int{}, [2][2]int{}, window{}
	return n
}

func emptyKnob(n int) knob { return knob{empty(n)} }

func renewed(s *conform.State, b *web.Browser, e web.Event) {
	var x shop
	x.cells[1] = x.reset()
	x.say(s)
	x.row.n = x.reset()
	x.say(s)
	x.row.cells[0] = x.reset()
	x.say(s)
	x.rows[1].n = x.reset()
	x.say(s)
	x.rows[1].cells[1] = x.reset() * 2
	x.say(s)
	x.row = x.renew()
	x.say(s)
	x.rows[1] = x.renew()
	x.say(s)
	x.row.cells = x.renew().cells
	x.say(s)
	x.lists[1] = append(x.list(1), 2)
	x.say(s)
	x.lists[0] = append(append([]int{}, x.list(3)...), 4)
	x.say(s)
	p := &x
	p.cells[0] = p.reset()
	p.rows[0].n = max(p.reset(), 1)
	x.say(s)
	f := p.reset
	x.cells[1] = -f()
	x.say(s)
	for i := 0; i < 3; x.cells[i%2] = x.reset() {
		i++
	}
	x.say(s)

	order := &steps{}
	x.cells[order.say("a", 1)] = x.reset() + order.say("b", 2)
	x.rows[order.say("c", 0)].cells[order.say("d", 1)] = order.say("e", 3) + x.reset()
	x.say(s)
	s.Text(order.text)

	tray[1] = empty(4)
	s.Int(tray[0], tray[1], tray[2])
	trays[1][0] = empty(5)
	s.Int(trays[1][0])
	house.pane.n = empty(6)
	s.Int(house.pane.n)
	house.pane = pane{n: empty(7)}
	s.Int(house.pane.n)
	house.panes[1] = pane{n: empty(8)}
	s.Int(house.panes[1].n)
	house.pane.side[1] = emptyKnob(9)
	s.Int(house.pane.side[1].n)
	house.panes[0].knob = emptyKnob(10)
	s.Int(house.panes[0].knob.n)
	at := &house.panes[0].knob
	house.panes[0].knob = emptyKnob(11)
	s.Int(house.panes[0].knob.n, at.n)

	y := framed{width: 3}
	again := func() int { y = framed{width: y.width + 1}; return y.width }
	y.cells[1] = again()
	s.Int(y.cells[0], y.cells[1])
	y.n = again()
	s.Int(y.n, y.width)
	y.row.n = again()
	s.Int(y.n, y.width)
	y.row = row{n: again()}
	s.Int(y.n, y.width)
	grid := [2][2][2]int{}
	grid[1][0][1] = func() int { grid[1] = [2][2]int{{1, 2}, {3, 4}}; return 6 }()
	s.Int(grid[1][0][0], grid[1][0][1], grid[1][1][0])

	// Elements that a call puts into a slice.
	items := []item{{1, "a"}, {2, "b"}, {3, "c"}}
	items[0].N = len(append(items[:0], item{7, "d"}))
	s.Int(items[0].N)
	items[1].N = copy(items, items[1:])
	s.Int(items[0].N, items[1].N, items[2].N)
	items[2].S = func() string { items[2] = item{9, "e"}; return "f" }()
	s.Text(items[0].S, items[1].S, items[2].S)
	s.Int(items[2].N)
	panes := [][2]pane{{{n: 1}, {n: 2}}, {{n: 3}, {n: 4}}}
	panes[0][1].n = len(append(panes[:0], panes[1]))
	s.Int(panes[0][0].n, panes[0][1].n)

	var doc struct {
		Part struct {
			OK   bool
			List [2]int
		}
	}
	doc.Part.OK = json.Unmarshal([]byte(`{"Part":{"OK":false,"List":[1,2]}}`), &doc) == nil
	s.Bool(doc.Part.OK)
	s.Int(doc.Part.List[0], doc.Part.List[1])
}
