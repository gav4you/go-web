package careful

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Package encoding/json calls methods of its values. These change and read what stands beside
// the call, and some of them come to variables before their turn.
type (
	ticket struct{ N int }
	hasty  struct{}
	label  string
	stamp  struct{ Text string }
)

var (
	hastyText  = written(json.Marshal(hasty{}))
	hastyTable = written(json.Marshal(map[label]hasty{"a": {}}))
	stamped    = readStamp(`{"a":1}`)
	tickets    int
	heard      []string
	afterwards = strings.ToUpper("after")
	calmText   = written(json.Marshal(hasty{}))
)

func (hasty) MarshalJSON() ([]byte, error)       { return json.Marshal([]string{afterwards}) }
func (l label) MarshalText() ([]byte, error)     { return []byte(afterwards + string(l)), nil }
func (s *stamp) UnmarshalJSON(data []byte) error { s.Text = afterwards + string(data); return nil }

func (t ticket) MarshalJSON() ([]byte, error) {
	tickets += t.N
	heard = append(heard, "m"+strconv.Itoa(t.N))
	return []byte(strconv.Itoa(tickets)), nil
}

func (t *ticket) UnmarshalJSON(data []byte) error {
	tickets++
	t.N = len(data) * tickets
	heard = append(heard, string(data))
	if tickets%7 == 0 {
		return errors.New("seven")
	}
	return nil
}

func written(data []byte, err error) string { return string(data) + fmt.Sprint(err) }

func readStamp(text string) (s stamp) {
	if err := json.Unmarshal([]byte(text), &s); err != nil {
		panic(err)
	}
	return s
}

func with[T any](f func(any) ([]byte, error), x T) string { return written(f(x)) }

// Hooks uses these methods in every way in which JSON is written and read.
func Hooks(s *conform.State, b *web.Browser, e web.Event) {
	tickets, heard = 0, nil
	say := func(list ...any) { s.Text(fmt.Sprintln(list...)) }
	stops := func(f func()) {
		defer func() { say("stopped", recover()) }()
		f()
	}
	say(hastyText, hastyTable, calmText, stamped)

	list := []int{1, 2, 3}
	say(tickets, written(json.Marshal(ticket{2})), tickets, len(heard))
	sum := tickets + len(written(json.Marshal(ticket{3}))) + tickets
	say(sum, tickets)
	var out strings.Builder
	enc := json.NewEncoder(&out)
	say(tickets, enc.Encode([]ticket{{1}, {2}}), tickets, out.String(), heard)
	list[tickets-tickets], list[1] = len(written(json.Marshal(ticket{4}))), tickets
	say(list, heard)

	var one ticket
	say(tickets, json.Unmarshal([]byte("[1]"), &one), one, tickets)
	one, tickets = ticket{tickets}, 0
	var all struct {
		A, B ticket
		C    []ticket
		D    map[string]*ticket
	}
	err := json.Unmarshal([]byte(`{"A":1,"B":[2],"C":[3,4,5],"D":{"x":6,"y":7,"z":null}}`), &all)
	say(err, tickets, heard, all.A, all.B, all.C, len(all.D), *all.D["x"], all.D["z"])
	dec := json.NewDecoder(strings.NewReader("1 2 [3] 4"))
	for i := range 5 {
		say(i, tickets, dec.Decode(&one), one, tickets, dec.InputOffset())
	}

	// The functions themselves are values, too.
	marshal, unmarshal, valid := json.Marshal, json.Unmarshal, json.Valid
	say(written(marshal(list)), unmarshal([]byte("5"), &list), unmarshal([]byte("[5]"), &list), list, valid([]byte("[")))
	say(with(json.Marshal, ticket{1}), with(json.Marshal, &ticket{1}), with(json.Marshal, []any{ticket{2}, nil}))
	say(with(func(v any) ([]byte, error) { return json.MarshalIndent(v, ">", "  ") }, map[string]ticket{"b": {1}, "a": {5}}), tickets)
	say(map[string]func([]byte, any) error{"u": json.Unmarshal}["u"]([]byte(`{"N":1}`), &struct{ N *ticket }{}), tickets)
	for _, place := range []any{nil, one, (*ticket)(nil)} {
		stops(func() { say(json.Unmarshal([]byte("1"), place)) })
	}
	stops(func() {
		defer say("deferred", tickets, written(json.Marshal(ticket{1})), tickets)
		tickets = 1000
	})
	s.Int(tickets, len(heard))
}
