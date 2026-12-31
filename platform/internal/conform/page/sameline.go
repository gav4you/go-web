package page

import (
	"fmt"
	"os"
	"time"

	"github.com/gav4you/go-web/platform/internal/conform"
)

// Statements with several places, in which a call changes what the others lead to.
type tally struct{ n, m int }

func (t *tally) first() int { return t.n }

type desk struct{ tally }

type office struct {
	desk
	k int
}

type twins [2]int

func (r *twins) last() int { return r[1] }

func sameLine(s *conform.State) {
	lengthsFirst(s)
	placesThenRound(s)
	oneEntryAfterTheOther(s)
	boundToTheVariable(s)
	inTheirTurn(s)
}

func lengthsFirst(s *conform.State) {
	text, places, list, by := "abc", [3]int{}, []int{1, 2, 3}, map[string]int{}
	longer := func(more string) (int, string) { text += more; return len(text), text + "!" }
	shorter := func() ([]int, int) { list = list[:1]; return []int{7, 8}, 5 }
	// len and max don't wait for the call, and the text itself does.
	places[len(text)&1], text = longer("d")
	s.Int(places[:]...)
	places[max(len(text), 2)%3], text = longer("e")
	s.Int(places[:]...)
	by[text], text = longer("f")
	s.Int(by["abcd!e!f"], by["abcd!e!"], len(by))
	list, places[len(list)-1] = shorter()
	s.Int(places[:]...)
	s.Int(list...)
	list, places[cap(list[:1:len(list)])] = shorter()
	s.Int(places[:]...)
}

func placesThenRound(s *conform.State) {
	// The round's value is read when Go knows the places for it.
	list, places, sum := []int{1, 2, 3}, [2]int{}, 0
	more := func() int {
		for i := range list {
			list[i] += 10
		}
		return len(list) & 1
	}
	n, i := 0, 0
	for places[more()], n = range list {
		sum = sum*100 + n
	}
	s.Int(sum, places[0], places[1])
	for i, places[more()] = range list {
		s.Int(i, places[1])
	}
	for i, list[more()] = range list {
		s.Int(list...)
	}
	array := [3]int{4, 5, 6}
	change := func() int { array[0]++; array[2] += 5; return 0 }
	for places[change()], n = range &array {
		s.Int(n)
	}
	for places[change()], n = range array {
		s.Int(n)
	}
	// A map may grow in the loop's own place.
	table := map[int]int{0: 5}
	for _, table[len(table)] = range table {
		n++
	}
	s.Bool(n > 21, len(table) > 1)
	s.Int(table[0])
}

func oneEntryAfterTheOther(s *conform.State) {
	order := ""
	say := func(name string, x any) any { order += name; return x }
	try := func(do func() int) {
		defer func() { s.Text(fmt.Sprint(recover(), " ", order)); order = "" }()
		s.Int(do())
	}
	try(func() int {
		return len(map[any]any{say("a", 1): say("b", 2), say("c", 3): say("d", 4)})
	})
	try(func() int {
		return len(map[any]any{say("a", []int{1}): say("b", 2), say("c", 3): say("d", 4)})
	})
	try(func() int {
		return len(map[any]any{say("a", 1): say("b", 2), say("c", []int{3}): say("d", 4), say("e", 5): say("f", 6)})
	})
	try(func() int {
		return len(map[[2]any]any{{say("a", 1), say("b", 2)}: say("c", 3), {say("d", 4), say("e", say)}: say("f", 6), {say("g", 7)}: nil})
	})
}

func boundToTheVariable(s *conform.State) {
	var o office
	var r struct{ twins }
	var v any
	var k int
	change := func() int { o.n++; o.desk.tally.n *= 3; r.twins = twins{8, 9}; return o.n }
	v, k = o.first, change()
	s.Int(v.(func() int)(), k)
	v, k = r.last, change()
	s.Int(v.(func() int)(), k)
	o, r.twins = office{desk{tally{5, 6}}, 7}, twins{}
	both := []any{o.first, change(), r.last, o.desk.first}
	s.Int(both[0].(func() int)(), both[1].(int), both[2].(func() int)(), both[3].(func() int)())
}

// inTheirTurn reads the environment and the clock beside calls that change them.
func inTheirTurn(s *conform.State) {
	const name = "GOWEB_SAME_LINE"
	defer os.Unsetenv(name)
	set := func(value string) int { os.Setenv(name, value); return len(value) & 1 }
	words, by := []string{"p", "q"}, map[string]int{}
	set("a")
	by[os.Getenv(name)] = set("b")
	by[os.Getenv(name)] += set("cc")
	by[os.Getenv(name)], words[set("d")] = 5, "r"
	s.Text(fmt.Sprint(by, words))
	text, n := os.Getenv(name), set("e")
	words[set("f")], text = os.Getenv(name)+text, words[set("gg")]
	s.Text(fmt.Sprint(words, text, n))
	var value any
	value, text = os.Getenv(name), words[set("h")]
	s.Text(fmt.Sprint(value, text, []string{os.Getenv(name), words[set("i")]}, os.Getenv(name)))

	wait := func() int {
		began := time.Now()
		for time.Since(began) < 2*time.Millisecond {
		}
		return 0
	}
	value, text = time.Now(), words[wait()]
	s.Bool(time.Since(value.(time.Time)) >= 2*time.Millisecond)
}
