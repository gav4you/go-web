// Package spare has start-up code like that of many packages. Page code can't
// translate a part of it, but no page uses that part, and nobody misses it. The rest
// changes something that a page uses, so it has to happen.
package spare

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Nobody uses these.
var (
	Pattern = regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`)
	Quotes  = strings.NewReplacer(`"`, "&quot;", "<", "&lt;")
	Begin   = time.Date(2026, time.December, 29, 19, 0, 0, 0, time.UTC)
	Home    = os.Getenv("HOME") + "/files"
	Wrong   = fmt.Errorf("%d files are missing", half/2)
	Known   = map[string]*regexp.Regexp{"number": regexp.MustCompile("[0-9]+"), "word": Pattern}
	Text    = sync.OnceValue(func() string { return Pattern.String() + Home })
	Input   = bufio.NewReader(os.Stdin)
	Output  = bufio.NewWriter(os.Stdout)
	Log     = log.New(os.Stderr, "spare: ", log.LstdFlags|log.LUTC)
	Host, _ = os.Hostname()
	_       = Known["word"]

	unused, half = errors.New("nobody sees this"), len(os.Args)*0 + 7
)

// Total is what the start left.
var Total = 1

var (
	first  = add(2)
	_      = add(3)
	second = add(4) + first
)

// Sums has its values only after the start-up code of this package. Pointers to it can be
// there before that.
var Sums = struct{ First, Second int }{first, second}

// Hidden gives values of types without a name that no other package can write.
func Hidden() (one, list, both any) {
	return struct{ n int }{1}, []struct{ n int }{{1}, {2}}, struct {
		error
		n int
	}{n: 3}
}

// Second needs a value that nothing else needs.
func Second() int { return second }

func add(n int) int {
	Total = Total*10 + n
	return Total
}
