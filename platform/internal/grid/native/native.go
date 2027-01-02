// Package native runs the page of package grid as ordinary Go.
package native

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/go-web/platform/internal/grid/values"
	"github.com/gav4you/go-web/platform/web"
)

// Run runs every case and writes the results as JSON for grid.js. "cases" holds a
// list for each function, with a list for each of its cases. That starts with
// whether the case stopped, or with what Go said then if page code has to say the
// same, and goes on with its notes.
func Run(page web.Page[values.State], cases map[string]int, to io.Writer) error {
	room()
	if n, err := strconv.Atoi(os.Getenv("GRID_PANIC")); err == nil {
		for _, a := range page.Actions {
			if a.Name == "panic" {
				a.Do(new(values.State), new(web.Browser), web.Event{Name: a.Name, Num: n})
			}
		}
	}
	w := bufio.NewWriter(to)
	fmt.Fprintf(w, `{"full":%t,"cases":{`, full)
	for i, a := range page.Actions {
		if i > 0 {
			w.WriteString(",")
		}
		fmt.Fprintf(w, "%q:[", a.Name)
		for n := range cases[a.Name] {
			var s values.State
			var stopped any
			do := func() { a.Do(&s, new(web.Browser), web.Event{Name: a.Name, Num: n}) }
			switch {
			case a.Name == "panic":
				stopped = crash(n)
			case turns:
				stopped = waits(do, strings.HasPrefix(a.Name, "Sleep"))
			default:
				stopped = stops(do)
			}
			if n > 0 {
				w.WriteString(",\n")
			}
			between := "["
			for _, x := range append([]any{stopped}, notes(s)...) {
				w.WriteString(between)
				between = ","
				if text, ok := x.(string); ok {
					quote(w, text)
				} else {
					fmt.Fprint(w, x) // an integer or a bool
				}
			}
			w.WriteString("]")
		}
		w.WriteString("]")
	}
	w.WriteString("}}\n")
	return w.Flush()
}

// quote writes a text as JSON. A byte that is no letter gets the form that it has in page
// code, see loose.go in package emit. JSON of Go has no form for it.
func quote(w *bufio.Writer, text string) {
	w.WriteByte('"')
	for i, r := range text {
		switch {
		case r == utf8.RuneError && !strings.HasPrefix(text[i:], "\ufffd"):
			fmt.Fprintf(w, `\udc%02x`, text[i])
		case r < ' ' || r == '"' || r == '\\':
			fmt.Fprintf(w, `\u%04x`, r)
		default:
			w.WriteRune(r)
		}
	}
	w.WriteByte('"')
}

func stops(f func()) (stopped any) {
	defer func() {
		x := recover()
		if x == nil {
			return
		}
		stopped = true
		switch x := x.(type) {
		case runtime.Error:
			stopped = strings.TrimPrefix(x.Error(), "runtime error: ")
		case string:
			stopped = x
		case error: // Go asks for the text when nobody has recovered
			stopped = x.Error()
		case fmt.Stringer:
			stopped = x.String()
		}
	}()
	room()
	f()
	return false
}

// room gives the goroutine a stack that has room for every case. With gcshrinkstackoff=1 it then
// never moves. Go goes wrong when it does that between two panics, and the second came from a
// deferred function that is nil: it recovers again and again, or crashes.
func room() { large(0) }

//go:noinline
func large(i int) byte {
	var a [32 << 10]byte
	return a[i]
}

// turns says that the page has goroutines. Then each case is one, and there is one processor.
var turns = os.Getenv("GRID_TURNS") != ""

// waits is stops for a page with goroutines. For a case that waits for good it returns the
// beginning of what Go says when all of a program does that. A case that sleeps gets time for it.
func waits(f func(), sleeps bool) (stopped any) {
	ended := false
	go func() {
		stopped = stops(f)
		ended = true
	}()
	for i := 0; i < 1000 && !ended; i++ {
		runtime.Gosched() // returns when all others wait
	}
	for i := 0; i < 3000 && !ended && sleeps; i++ {
		time.Sleep(time.Millisecond)
	}
	if !ended {
		return "all goroutines are asleep"
	}
	return stopped
}

// crash runs a case of the function panic in a program of its own, and returns what
// Go writes then. Only Go knows how it writes a value there.
func crash(n int) string {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "GRID_PANIC="+strconv.Itoa(n))
	out, _ := cmd.CombinedOutput()
	text, _, _ := strings.Cut(string(out), "\n\ngoroutine ")
	text, _, _ = strings.Cut(text, "\n[signal ")
	text = strings.TrimPrefix(strings.TrimPrefix(text, "panic: "), "runtime error: ")
	return address.ReplaceAllString(strings.ReplaceAll(text, "\n\t", "\n"), "$1")
}

// Long texts are only compared by a sum, unless someone looks for a difference.
var full = os.Getenv("GRID_FULL") != ""

// sum is FNV-1a over what JavaScript counts as the letters of a text.
func sum(text string) string {
	sum, n := uint32(2166136261), 0
	for i, r := range text {
		units := utf16.AppendRune(nil, r)
		if r == utf8.RuneError && !strings.HasPrefix(text[i:], "\ufffd") {
			units[0] = 0xdc00 + uint16(text[i])
		}
		for _, unit := range units {
			sum = (sum ^ uint32(unit)) * 16777619
			n++
		}
	}
	return fmt.Sprintf("%d letters with the sum %d", n, sum)
}

// Go writes where a value is if it can't write the value.
var address = regexp.MustCompile(`^(\(.*\)) 0x[0-9a-f]+$`)

// notes writes numbers in a way that shows every bit of them.
func notes(s values.State) []any {
	var list []any
	for _, x := range s.Notes {
		switch x.Kind {
		case 0:
			if x.Int > 1<<53-1 || x.Int < 1-1<<53 {
				list = append(list, fmt.Sprintf("integer %d", x.Int))
			} else {
				list = append(list, x.Int)
			}
		case 1:
			bits := math.Float64bits(x.Float)
			if math.IsNaN(x.Float) {
				bits = 0x7ff8000000000000 // Go and browsers may differ in bits that nobody sees
			}
			list = append(list, fmt.Sprintf("float %016x", bits))
		case 2:
			list = append(list, "text "+x.Text)
		case 3:
			list = append(list, x.Bool)
		case 4:
			if x.Any == nil {
				list = append(list, "type nil")
			} else {
				list = append(list, "type "+reflect.TypeOf(x.Any).String())
			}
		case 5:
			if full {
				list = append(list, "text "+x.Text)
			} else {
				list = append(list, sum(x.Text))
			}
		}
	}
	return list
}
