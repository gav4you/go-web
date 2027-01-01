package web_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/gav4you/go-web/platform/web"
)

// arranged does what Arrange asks for, and counts the moves.
func arranged(t *testing.T, before, after []string) (moves int) {
	t.Helper()
	b := &web.Browser{}
	b.Arrange("list", before, after, func(id string) { b.Add("list", "li", id) })
	now := slices.Clone(before)
	for _, e := range b.Take() {
		switch e.Op {
		case "add":
			now = append(now, e.Text)
		case "remove":
			now = slices.DeleteFunc(now, func(id string) bool { return id == e.ID })
		case "move":
			moves++
			now = slices.DeleteFunc(now, func(id string) bool { return id == e.ID })
			at := len(now)
			if e.Name != "" {
				at = slices.Index(now, e.Name)
			}
			now = slices.Insert(now, at, e.ID)
		}
	}
	if !slices.Equal(now, after) {
		t.Errorf("from %q: got %q, want %q", before, now, after)
	}
	return moves
}

func TestArrange(t *testing.T) {
	for _, x := range []struct {
		before, after string
		moves         int
	}{
		{"", "", 0}, {"", "abc", 0}, {"abc", "", 0}, {"abc", "abc", 0}, {"abc", "ac", 0}, {"abc", "abcd", 0},
		{"abc", "dabc", 1}, {"abcd", "dabc", 1}, {"abcd", "bcda", 1}, {"abcd", "dcba", 3}, {"abc", "axbyc", 2}, {"abc", "def", 0},
	} {
		if moves := arranged(t, letters(x.before), letters(x.after)); moves != x.moves {
			t.Errorf("from %q to %q: %d moves, want %d", x.before, x.after, moves, x.moves)
		}
	}
	r := rand.New(rand.NewPCG(1, 2))
	some := func() (list []string) {
		for _, n := range r.Perm(12)[:r.IntN(13)] {
			list = append(list, strconv.Itoa(n))
		}
		return list
	}
	for range 5000 {
		arranged(t, some(), some())
	}
}

func letters(s string) (list []string) {
	for _, r := range s {
		list = append(list, string(r))
	}
	return list
}
