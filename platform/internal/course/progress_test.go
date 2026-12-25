package course

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

const length = 1000

func TestApply(t *testing.T) {
	now := Progress{Course: 1, Position: 10, Version: 3, Key: "a-3"}
	change := func(f func(*Progress)) Progress {
		p := Progress{Course: 1, Position: 20, Version: 4, Key: "a-4"}
		f(&p)
		return p
	}
	for _, c := range []struct {
		name   string
		change Progress
		want   Outcome
	}{
		{"next", change(func(p *Progress) {}), Accepted},
		{"done", change(func(p *Progress) { p.Done, p.Position = true, 0 }), Accepted},
		{"at the end", change(func(p *Progress) { p.Position = length }), Accepted},
		{"again", now, Repeated},
		{"same version, other change", change(func(p *Progress) { p.Version = 3 }), Conflict},
		{"same key, other content", change(func(p *Progress) { *p = now; p.Position++ }), Conflict},
		{"older", change(func(p *Progress) { p.Version = 2 }), Conflict},
		{"too new", change(func(p *Progress) { p.Version = 5 }), Conflict},
		{"other course", change(func(p *Progress) { p.Course = 2 }), Invalid},
		{"before the start", change(func(p *Progress) { p.Position = -1 }), Invalid},
		{"after the end", change(func(p *Progress) { p.Position = length + 1 }), Invalid},
		{"no version", change(func(p *Progress) { p.Version = 0 }), Invalid},
		{"no key", change(func(p *Progress) { p.Key = "" }), Invalid},
		{"long key", change(func(p *Progress) { p.Key = strings.Repeat("k", MaxKey+1) }), Invalid},
	} {
		got, outcome := Apply(now, c.change, length)
		want := now
		if c.want == Accepted {
			want = c.change
		}
		if outcome != c.want || got != want {
			t.Errorf("%s: got %+v, %v; want %+v, %v", c.name, got, outcome, want, c.want)
		}
	}
}

// Two pages send changes over a network that loses requests and answers. A
// store must keep every change that it said yes to until a later one replaces
// it, and must never apply one twice.
func TestLossyNetwork(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for round := range 2000 {
		store := Progress{Course: 1}
		applied := map[string]int{}
		for step := range 30 {
			page := string(rune('a' + random.IntN(2)))
			base := store.Version
			if random.IntN(4) == 0 {
				base = random.IntN(base + 1) // this page missed something
			}
			change := Progress{Course: 1, Position: random.IntN(length), Version: base + 1, Key: fmt.Sprint(page, "-", step)}
			for try := 0; try < 3; try++ {
				if random.IntN(3) == 0 {
					continue // the request is lost
				}
				before := store
				next, outcome := Apply(store, change, length)
				store = next
				switch outcome {
				case Accepted:
					applied[change.Key]++
				case Repeated:
					if before != change {
						t.Fatalf("round %d: %+v counts as a repetition of %+v", round, change, before)
					}
				case Conflict:
					if store != before {
						t.Fatalf("round %d: a conflict changed the store", round)
					}
				default:
					t.Fatalf("round %d: %+v is not valid", round, change)
				}
			}
			if applied[change.Key] > 1 {
				t.Fatalf("round %d: a change was applied %d times", round, applied[change.Key])
			}
		}
	}
}

func TestClock(t *testing.T) {
	for ms, want := range map[int]string{0: "0:00", 999: "0:00", 1000: "0:01", 59999: "0:59", 60000: "1:00", 605000: "10:05", 3600000: "60:00"} {
		if got := Clock(ms); got != want {
			t.Errorf("Clock(%d) = %q, want %q", ms, got, want)
		}
	}
}
