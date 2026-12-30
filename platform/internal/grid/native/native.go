// Package native runs the page of package grid as ordinary Go.
package native

import (
	"bufio"
	"encoding/json"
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
	"unicode/utf16"

	"github.com/gav4you/go-web/platform/internal/grid/values"
	"github.com/gav4you/go-web/platform/web"
)

// Run runs every case and writes the results as JSON for grid.js. "cases" holds a
// list for each function, with a list for each of its cases. That starts with
// whether the case stopped, or with what Go said then if page code has to say the
// same, and goes on with its notes.
func Run(page web.Page[values.State], cases map[string]int, to io.Writer) error {
	if n, err := strconv.Atoi(os.Getenv("GRID_PANIC")); err == nil {
		for _, a := range page.Actions {
			if a.Name == "panic" {
				a.Do(new(values.State), new(web.Browser), web.Event{Name: a.Name, Num: n})
			}
		}
	}
	w := bufio.NewWriter(to)
	out := json.NewEncoder(w)
	out.SetEscapeHTML(false)
	fmt.Fprintf(w, `{"full":%t,"cases":{`, full)
	for i, a := range page.Actions {
		if i > 0 {
			w.WriteString(",")
		}
		list := make([][]any, cases[a.Name])
		for n := range list {
			var s values.State
			if a.Name == "panic" {
				list[n] = []any{crash(n)}
				continue
			}
			list[n] = append([]any{stops(func() { a.Do(&s, new(web.Browser), web.Event{Name: a.Name, Num: n}) })}, notes(s)...)
		}
		fmt.Fprintf(w, "%q:", a.Name)
		if err := out.Encode(list); err != nil {
			return err
		}
	}
	w.WriteString("}}\n")
	return w.Flush()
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
			text := strings.TrimPrefix(x.Error(), "runtime error: ")
			if strings.HasPrefix(text, "value method ") {
				// Page code doesn't name the method, see README.md in package emit.
				text = "invalid memory address or nil pointer dereference"
			}
			stopped = text
		case string:
			stopped = x
		case error: // Go asks for the text when nobody has recovered
			stopped = x.Error()
		case fmt.Stringer:
			stopped = x.String()
		}
	}()
	f()
	return false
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
	for _, r := range text {
		for _, unit := range utf16.AppendRune(nil, r) {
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
