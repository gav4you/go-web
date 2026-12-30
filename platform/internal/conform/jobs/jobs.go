// Package jobs has small pages with jobs, which a browser does beside the page.
package jobs

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gav4you/go-web/platform/internal/conform/jobs/kit"
	"github.com/gav4you/go-web/platform/internal/conform/jobs/later"
	"github.com/gav4you/go-web/platform/internal/conform/parts"
	"github.com/gav4you/go-web/platform/web"
)

type (
	state  = parts.State
	page   = web.Page[state]
	action = web.Action[state]
)

// Done has one job after the other done, and writes down what they say.
var Done = page{Open: open, Actions: []action{
	{Name: "count", Do: counted},
	{Name: "read", Do: read},
	{Name: "fail", Do: failed},
	{Name: "last", Do: last},
}, Jobs: []web.Job{{Name: "primes", Do: primes}, {Name: "words", Do: words}, {Name: "fails", Do: fails}, {Name: "early", Do: early}}}

func open(s *state, b *web.Browser, start web.Start) { b.Work("count", "primes", "20000") }

func counted(s *state, b *web.Browser, e web.Event) {
	kit.Event(s, b, e)
	if !e.Part {
		b.Work("read", "words", `{"Text":"Straße 日本 🙂 \u0000 end\r\n","Times":3}`)
	}
}

func read(s *state, b *web.Browser, e web.Event) {
	var a answer
	if err := json.Unmarshal([]byte(e.Body), &a); err != nil {
		kit.Say(s, b, err.Error())
		return
	}
	kit.Say(s, b, e.ID, strconv.Itoa(len(a.Words)), a.Words[len(a.Words)-1], strconv.Itoa(len(a.Text)), strconv.Itoa(a.Counts["日本"]))
	b.Work("fail", "fails", "")
}

func failed(s *state, b *web.Browser, e web.Event) {
	kit.Event(s, b, e)
	if !e.Part {
		b.Work("last", "early", "\xffx")
	}
}

func last(s *state, b *web.Browser, e web.Event) {
	kit.Event(s, b, e)
	kit.Say(s, b, strconv.Itoa(len(e.Body)))
}

// primes counts the prime numbers up to a limit.
func primes(input string, tell func(string)) (string, error) {
	limit, err := strconv.Atoi(input)
	if err != nil {
		return "", err
	}
	out := make([]bool, limit+1)
	count := 0
	for i := 2; i <= limit; i++ {
		tell(strconv.Itoa(i*4/limit*25) + " %")
		if out[i] {
			continue
		}
		count++
		for j := i * i; j <= limit; j += i {
			out[j] = true
		}
	}
	return strconv.Itoa(count), nil
}

type question struct {
	Text  string
	Times int
}

type answer struct {
	Text   string
	Words  []string
	Counts map[string]int
}

// words takes a text apart. Its input and its result are JSON.
func words(input string, tell func(string)) (string, error) {
	var q question
	if err := json.Unmarshal([]byte(input), &q); err != nil {
		return "", err
	}
	a := answer{Text: strings.Repeat(q.Text, q.Times), Counts: map[string]int{}}
	a.Words = strings.Fields(a.Text)
	for _, w := range a.Words {
		a.Counts[w]++
	}
	data, err := json.Marshal(a)
	return string(data), err
}

var errNothing = errors.New("there is nothing")

func fails(input string, tell func(string)) (string, error) {
	tell("")
	tell("")
	tell("almost")
	tell("")
	if input == "" {
		return "never seen", fmt.Errorf("fails: %w", errNothing)
	}
	return "", nil
}

// squares gets its values from start-up code, which also prints. In a browser, that runs in
// the page, and once more in the program of each job.
var squares = make(map[int]int)

func init() {
	for i := range 10 {
		squares[i] = i * i
	}
	println("squares are there")
}

// limits is a list that the jobs only look at, while they change others of the same type.
var limits = []int{3, 5, 8}

// early uses what start-up code has made. Its input has a byte that is no letter, and so has
// its result.
func early(input string, tell func(string)) (string, error) {
	fmt.Println("early begins")
	list := make([]int, len(limits))
	for i, limit := range limits {
		for j := range limit {
			list[i] += squares[j]
		}
	}
	slices.Reverse(list)
	return fmt.Sprint(list, most(limits), input) + "\xfe", nil
}

func most(list []int) int { return slices.Max(list) }

// Several has more jobs done at once than most computers have processors.
var Several = page{Open: all, Actions: []action{{Name: "sum", Do: summed}}, Jobs: []web.Job{{Name: "sum", Do: sum}}}

const several = 40

func all(s *state, b *web.Browser, start web.Start) {
	for i := range several {
		b.Work("sum", "sum", strconv.Itoa(i*1000)+" "+strconv.Itoa((i+1)*1000))
	}
}

func summed(s *state, b *web.Browser, e web.Event) {
	n, err := strconv.Atoi(e.Body)
	if !e.OK || err != nil {
		kit.Event(s, b, e)
		return
	}
	s.Count += n
	s.Log = append(s.Log, e.Body)
	if len(s.Log) == several {
		b.SetText("out", strconv.Itoa(s.Count))
	}
}

// sum adds the numbers from one to another.
func sum(input string, tell func(string)) (string, error) {
	from, to, _ := strings.Cut(input, " ")
	i, err := strconv.Atoi(from)
	end, err2 := strconv.Atoi(to)
	n := 0
	for ; i < end; i++ {
		n += i
	}
	return strconv.Itoa(n), errors.Join(err, err2)
}

// Ended has jobs that would go on for years.
var Ended = page{Open: endless, Actions: []action{
	{Name: "turn", Do: kit.Event},
	{Name: "click", On: "click", ID: "button", Do: clicked},
	{Name: "stop", On: "click", ID: "press", Do: stop},
	{Name: "more", On: "click", ID: "counted", Do: more},
}, Jobs: []web.Job{{Name: "forever", Do: forever}, {Name: "sum", Do: sum}}}

func endless(s *state, b *web.Browser, start web.Start) { b.Work("turn", "forever", "1") }

func clicked(s *state, b *web.Browser, e web.Event) { kit.Say(s, b, "clicked") }

func stop(s *state, b *web.Browser, e web.Event) {
	b.Cancel("turn")
	b.Work("turn", "sum", "0 10")
}

// more asks for more of them than can run at once, and for a short one behind them.
func more(s *state, b *web.Browser, e web.Event) {
	for i := range 100 {
		b.Work("turn", "forever", strconv.Itoa(i+2))
	}
	b.Work("turn", "sum", "0 100")
}

func forever(input string, tell func(string)) (string, error) {
	tell("turn " + input)
	n := 0
	for i := 0; i >= 0; i++ {
		n ^= i
	}
	return strconv.Itoa(n), nil
}

// Fallen has jobs that stop the page. Its field says what goes wrong.
var Fallen = page{Open: quiet, Actions: []action{
	{Name: "press", On: "input", ID: "field", Do: fall},
	{Name: "result", Do: kit.Event},
	{Name: "turn", Do: beside},
}, Jobs: []web.Job{{Name: "falls", Do: falls}, {Name: "forever", Do: forever}}}

func quiet(s *state, b *web.Browser, start web.Start) { kit.Say(s, b, "open") }

func fall(s *state, b *web.Browser, e web.Event) {
	switch e.Value {
	case "nothing":
		b.Work("result", "no"+e.ID, "") // it has no job with this name
	case "beside":
		b.Work("turn", "forever", "")
	default:
		b.Work("result", "falls", e.Value)
	}
}

// beside starts the job that stops the page when another one runs.
func beside(s *state, b *web.Browser, e web.Event) { b.Work("result", "falls", "panic") }

type odd struct{ N int }

func (o odd) Error() string { return "odd " + strconv.Itoa(o.N) }

func falls(input string, tell func(string)) (string, error) {
	tell("it begins")
	switch list := []int{1}; input {
	case "panic":
		panic(odd{len(input)})
	case "index":
		return "", odd{list[len(input)]}
	case "deep":
		return strconv.Itoa(deep(1)), nil
	case "twice":
		defer func() { panic(odd{2}) }()
		panic(odd{1})
	}
	return input, nil
}

func deep(n int) int { return deep(n+1) + 1 }

// Lost asks for a job with each press, and its answers go to code that comes later.
var Lost = page{Open: quiet, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: lost},
	{Name: "stop", On: "click", ID: "press", Do: dropped},
	{Name: "result", Do: later.Result},
}, Jobs: []web.Job{{Name: "slow", Do: later.Slow}}}

func lost(s *state, b *web.Browser, e web.Event) {
	s.Count++
	b.Work("result", "slow", strconv.Itoa(s.Count))
}

func dropped(s *state, b *web.Browser, e web.Event) { b.Cancel("result") }

// Lasting has a job that goes on for a while, so that somebody can leave the page meanwhile.
var Lasting = page{Open: lasting, Actions: []action{{Name: "result", Do: kit.Event}}, Jobs: []web.Job{{Name: "long", Do: long}}}

func lasting(s *state, b *web.Browser, start web.Start) { b.Work("result", "long", "12") }

// long says after each round which one that was.
func long(input string, tell func(string)) (string, error) {
	rounds, err := strconv.Atoi(input)
	n := uint32(1)
	for i := range rounds {
		for range 20_000_000 {
			n = n*1664525 + 1013904223
		}
		tell(strconv.Itoa(i))
	}
	return strconv.FormatUint(uint64(n), 10), err
}

// Slowly does in the page what a job should do. And it asks for something with each letter.
var Slowly = page{Open: slowly, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: slow},
	{Name: "click", On: "click", ID: "press", Do: clicked},
	{Name: "typed", On: "input", ID: "field", Do: typed},
	{Name: "searched", On: "input", ID: "inside", Do: typed},
	{Name: "another", On: "click", ID: "counted", Do: another},
	{Name: "result", Do: kit.Event},
}, Jobs: []web.Job{{Name: "forever", Do: forever}, {Name: "sum", Do: sum}}}

// another begins a job with each press, and the page wants the answers of all.
func another(s *state, b *web.Browser, e web.Event) { b.Work("result", "forever", "more") }

func slowly(s *state, b *web.Browser, start web.Start) {
	wait(250 * time.Millisecond)
	kit.Say(s, b, "open")
}

func slow(s *state, b *web.Browser, e web.Event) {
	wait(250 * time.Millisecond)
	kit.Say(s, b, "slow")
}

func wait(long time.Duration) {
	for begun := time.Now(); time.Since(begun) < long; {
	}
}

// typed looks at the last letter in the field.
func typed(s *state, b *web.Browser, e web.Event) {
	last := e.Value[len(e.Value)-1:]
	switch last {
	case "a": // a new job for each letter
		b.Work("result", "forever", e.Value)
	case "b": // only the last one counts
		b.Cancel("result")
		b.Work("result", "forever", e.Value)
	case "c": // a request for each letter
		b.Fetch("result", "reply.json?q="+e.Value, 5000)
	case "d":
		b.Cancel("result")
		b.Fetch("result", "reply.json?q="+e.Value, 5000)
	case "e": // one job for each half
		b.Cancel("result")
		b.Work("result", "sum", "0 5")
		b.Work("result", "sum", "5 10")
	case "f": // a new job, when the one before is done
		b.Work("result", "sum", "0 "+strconv.Itoa(len(e.Value)))
	}
}
