// Package jobs holds a page with jobs that share package variables with it. As in package
// refused, a comment stands where a job has to be refused, and all others are accepted.
package jobs

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gav4you/go-web/platform/emit/testdata/jobs/apart"
	"github.com/gav4you/go-web/platform/emit/testdata/jobs/other"
	"github.com/gav4you/go-web/platform/web"
)

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "result", Do: result},
	{Name: "change", On: "click", ID: "change", Do: change},
}, Jobs: []web.Job{
	{Name: "counts", Do: counts},
	{Name: "reads", Do: reads},
	{Name: "looks", Do: looks},
	{Name: "started", Do: startedAt},
	{Name: "chance", Do: byChance},
	{Name: "hidden", Do: hidden},
	{Name: "caches", Do: caches},
	{Name: "elsewhere", Do: elsewhere},
	{Name: "apart", Do: apart.Job},
	{Name: "moves", Do: moves},
	{Name: "sorts", Do: sorts},
	{Name: "tables", Do: tables},
	{Name: "texts", Do: texts},
	{Name: "times", Do: times},
	{Name: "functions", Do: functions},
	{Name: "mistakes", Do: mistakes},
	{Name: "own", Do: own},
	{Name: "waits", Do: waits},
	{Name: "together", Do: together},
}}

type State struct {
	N     int
	Marks []mark
}

func open(s *State, b *web.Browser, start web.Start) {
	name = start.Data
	json.Unmarshal([]byte(start.Data), &settings)
	b.Work("result", "counts", "")
}

func result(s *State, b *web.Browser, e web.Event) {}

func change(s *State, b *web.Browser, e web.Event) {
	s.N++
	limit = s.N
	sizes["a"] = s.N
	points[0].X++
	corner := &corners[0]
	corner.rename("b")
	s.Marks = marks
	s.Marks[0].text = "changed"
	other.Limit++
	other.Add("c")
	p := &depth
	*p = 5
	select {
	case news <- "changed":
	default:
	}
}

type (
	point  struct{ X, Y int }
	corner struct{ name string }
	mark   struct{ text string }
	level  int
	rule   struct {
		Name string
		Max  float64
	}
)

func (c *corner) rename(name string) { c.name = name }

var (
	count    int
	limit    = 3
	name     string
	settings struct{ Size uint8 }
	sizes    = map[string]int{"a": 1}
	points   = []point{{1, 2}}
	corners  = []corner{{"a"}}
	marks    = []mark{{"a"}}
	depth    level
)

func counts(input string, tell func(string)) (string, error) {
	count++ // refused: the job "counts" uses the variable jobs.count, and its value changes while the page runs. A job has package variables of its own, and new ones each time. Hand over what the job needs in its input, or use a variable inside of the function
	return "", nil
}

func reads(input string, tell func(string)) (string, error) {
	if limit > 5 { // refused: uses the variable jobs.limit, and its value changes
		tell(name)                      // refused: uses the variable jobs.name, and its value changes
		tell(fmt.Sprint(settings.Size)) // refused: uses the variable jobs.settings
	}
	return strconv.Itoa(int(depth)), nil // refused: uses the variable jobs.depth
}

// looks uses variables that nobody sets again, but the page changes what they hold.
func looks(input string, tell func(string)) (string, error) {
	n := sizes["a"]       // refused: uses the variable jobs.sizes, and what it holds can change while the page runs. A job has package variables of its own, and new ones each time. Hand over what the job needs in its input, or make it inside of the function
	n += points[0].Y      // refused: uses the variable jobs.points, and what it holds
	tell(corners[0].name) // refused: uses the variable jobs.corners, and what it holds
	tell(marks[0].text)   // refused: uses the variable jobs.marks, and what it holds
	return strconv.Itoa(n), nil
}

var (
	started = time.Now()
	day     = started.Format("Monday")
	dice    = rand.IntN(6)
	salt    string
	deck    = make([]uint16, 52)
	half    = dice / 2
	first   = deck[0]
)

func init() {
	salt = strconv.Itoa(rand.Int())
	deal(deck)
}

func deal(deck []uint16) {
	for i, n := range rand.Perm(len(deck)) {
		deck[i] = uint16(n)
	}
}

func startedAt(input string, tell func(string)) (string, error) {
	tell(day)                                // refused: uses the variable jobs.day, and its first value comes from the clock or from chance. A job has package variables of its own, and new ones each time. Hand over what the job needs in its input
	return time.Since(started).String(), nil // refused: uses the variable jobs.started, and its first value comes from the clock
}

func byChance(input string, tell func(string)) (string, error) {
	tell(salt)              // refused: uses the variable jobs.salt, and its first value comes from the clock or from chance
	tell(fmt.Sprint(deck))  // refused: uses the variable jobs.deck, and its first value comes
	tell(fmt.Sprint(half))  // refused: uses the variable jobs.half, and its first value comes
	tell(fmt.Sprint(first)) // refused: uses the variable jobs.first, and its first value comes
	return strconv.Itoa(rand.IntN(6)), nil
}

func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

var (
	next     = counter()
	commands = map[string]func() int{}
	table    = sync.OnceValue(func() []int32 { return []int32{1, 2} })
	rng      = rand.New(rand.NewPCG(1, 2))
)

func init() { commands["next"] = counter() }

// hidden calls functions that change what only they see.
func hidden(input string, tell func(string)) (string, error) {
	n := next()                               // refused: uses the variable jobs.next, and what it holds
	n += commands["next"]()                   // refused: uses the variable jobs.commands, and what it holds
	n += int(table()[0])                      // refused: uses the variable jobs.table, and what it holds
	return strconv.Itoa(n + rng.IntN(6)), nil // refused: uses the variable jobs.rng, and what it holds
}

var (
	squares []int64
	once    sync.Once
	letters map[rune]bool
)

func caches(input string, tell func(string)) (string, error) {
	if squares == nil { // refused: uses the variable jobs.squares, and its value changes
		squares = []int64{0, 1, 4}
	}
	once.Do(fill) // refused: uses the variable jobs.once
	return "", nil
}

func fill() {
	letters = map[rune]bool{'a': true} // refused: uses the variable jobs.letters
}

func elsewhere(input string, tell func(string)) (string, error) {
	tell(strconv.Itoa(other.Limit))     // refused: uses the variable other.Limit, and its value changes
	tell(strings.Join(other.List, ",")) // refused: uses the variable other.List
	return time.Now().In(time.Local).String(), nil
}

// The start-up code of this package fills a table of another one, whose job doesn't have that.
func init() { apart.Table["a"] = "b" }

var (
	queue   = []float32{1, 2, 3}
	pairs   = [][2]string{{"b", "a"}}
	names   = []string{"b", "a"}
	rules   = []rule{{"a", 1.5}}
	numbers = []int{3, 1, 2}
)

// moves changes what variables of its own hold, also through other names.
func moves(input string, tell func(string)) (string, error) {
	first := queue[:1] // refused: uses the variable jobs.queue, and what it holds
	first[0] = 5
	for i := range pairs { // refused: uses the variable jobs.pairs, and what it holds
		pairs[i][0], pairs[i][1] = pairs[i][1], pairs[i][0]
	}
	return "", nil
}

func sorts(input string, tell func(string)) (string, error) {
	slices.Sort(numbers) // refused: uses the variable jobs.numbers, and what it holds
	list := names        // refused: uses the variable jobs.names, and what it holds
	sort.Strings(list)
	r := &rules[0] // refused: uses the variable jobs.rules, and what it holds
	r.Max++
	return "", nil
}

var (
	news  = make(chan string, 3)
	seats = make(chan bool, 2)
)

func waits(input string, tell func(string)) (string, error) {
	seats <- true // refused: uses the variable jobs.seats, and what it holds
	select {
	case text := <-news: // refused: uses the variable jobs.news, and what it holds
		tell(text)
	default:
	}
	return "", nil
}

// together has goroutines and channels of its own.
func together(input string, tell func(string)) (string, error) {
	parts, wait := make(chan int), new(sync.WaitGroup)
	for i := range 3 {
		wait.Go(func() { parts <- i * i })
	}
	go func() {
		wait.Wait()
		close(parts)
	}()
	n := 0
	for {
		select {
		case x, ok := <-parts:
			if !ok {
				return strconv.Itoa(n), nil
			}
			n += x
		case <-time.After(time.Minute):
			return "", errNone
		}
	}
}

const most = 10

type shape struct {
	Name  string
	Sides []uint
}

var (
	small  = []uint{2, 3, 5, 7}
	shapes = map[string]shape{"square": {"square", []uint{1, 1, 1, 1}}, "line": {Name: "line"}}
	grid   [8][8]uint
	kept   = &shape{Name: "kept"}
	filled = make([]uint, most)
)

func init() {
	for i := range filled {
		filled[i] = uint(i * i)
	}
	grid[1][2] = 5
}

// tables only looks at tables, and changes others of the same types.
func tables(input string, tell func(string)) (string, error) {
	list := make([]uint, 5, most)
	copy(list, small)
	list = append(list, small...)
	for i, n := range small {
		list[i] += n + small[len(small)-1-i]
	}
	mine := map[string]shape{}
	for name, s := range shapes {
		mine[name] = shape{Name: s.Name + kept.Name}
	}
	if s, ok := shapes["square"]; ok {
		list = append(list, sum(s.Sides), uint(len(s.Sides)))
	}
	other := grid
	other[1][1] = grid[1][2]
	row := grid[1]
	row[0] = 1
	slices.Sort(list)
	list = append(list, slices.Max(filled), sum(filled[1:3]), sum(other[1][:]), sum(row[:]))
	return fmt.Sprint(list, len(mine)), nil
}

func sum(list []uint) (n uint) {
	for _, x := range list {
		n += x
	}
	return n
}

var (
	safe   = strings.NewReplacer("<", "&lt;", ">", "&gt;")
	words  = strings.Fields("one two three")
	upper  = strings.ToUpper
	double = scale(2)
)

func scale(f float64) func(float64) float64 { return func(x float64) float64 { return x * f } }

func texts(input string, tell func(string)) (string, error) {
	return safe.Replace(strings.Join(words, "<")), nil
}

var (
	epoch    = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	holidays = []time.Time{epoch.AddDate(0, 0, 5), epoch.AddDate(0, 11, 24)}
	zone     = time.FixedZone("here", 3600)
)

func times(input string, tell func(string)) (string, error) {
	t := epoch.Add(5 * time.Hour).In(zone)
	for _, day := range holidays {
		if day.After(t) {
			t = day.AddDate(1, 0, 0)
		}
	}
	return t.Sub(epoch).String(), nil
}

func functions(input string, tell func(string)) (string, error) {
	return upper(fmt.Sprint(double(4))), nil
}

var errNone = errors.New("none")

type problem struct{ Where string }

func (p *problem) Error() string { return "problem in " + p.Where }

var errWhere = &problem{"b"}

func mistakes(input string, tell func(string)) (string, error) {
	err := error(&problem{Where: input})
	if errors.Is(err, errNone) || input == "b" {
		return "", errWhere
	}
	return "", errors.Join(err, fmt.Errorf("a: %w", errNone))
}

// own has all that it changes in variables of its own.
func own(input string, tell func(string)) (string, error) {
	count, numbers := 0, []int{3, 1, 2}
	sizes := map[string]int{}
	next := counter()
	slices.Sort(numbers)
	for _, n := range numbers {
		count += n + next()
		sizes[input] = n
	}
	started := time.Now()
	r := rand.New(rand.NewPCG(1, 2))
	return fmt.Sprint(count, sizes, time.Since(started) >= 0, r.IntN(5)), nil
}
