package main

import (
	"strings"
	"testing"
)

// visits makes some visitors of each kind: told of them read that a part is missing when they press the button, and
// behind of ten do when nginx stands in front.
func visits(told, behind int) (list []visit) {
	add := func(n, told int, v visit) {
		for i := range n {
			if v.Sent = "works"; i < told {
				v.Sent = "told"
			}
			list = append(list, v)
		}
	}
	add(300, told, visit{Part: 0.5, Page: "/", Opened: "works"})
	add(1, 0, visit{Part: 0.5, Page: "/hand", Opened: "SILENT"})
	add(10, behind, visit{Part: 1, Page: "/", Behind: "all", Opened: "works"})
	add(1, 0, visit{Part: 1, Page: "/hand", Behind: "all", Opened: "SILENT"})
	return list
}

func TestCompare(t *testing.T) {
	recorded, wrong := count(visits(200, 1))
	if wrong != "" {
		t.Fatal(wrong)
	}
	for _, c := range []struct {
		told, behind int
		worse        string
	}{
		{200, 1, ""},
		{220, 1, ""},
		{221, 1, tables[0].title},
		{150, 0, ""},
		{200, 2, tables[2].title}, // one more of ten counts, although it's one more of 200 altogether
	} {
		now, _ := count(visits(c.told, c.behind))
		if err := compare(strings.ReplaceAll(recorded, "\n", "\r\n"), now); (err != nil) != (c.worse != "") || err != nil && !strings.HasPrefix(err.Error(), c.worse+": ") {
			t.Errorf("%d and %d told: got %v, want something about %q", c.told, c.behind, err, c.worse)
		}
	}
	// Where nginx isn't installed, nobody is behind it.
	without, wrong := count(visits(200, 1)[:301])
	if err := compare(recorded, without); wrong != "" || err != nil || strings.Contains(without, tables[2].title) {
		t.Errorf("without nginx: %q, %v, and\n%s", wrong, err, without)
	}
}

// TestCount checks that the cases which have to come out worse are asked for.
func TestCount(t *testing.T) {
	for _, behind := range []string{"", "all"} {
		list := visits(0, 0)
		for i, v := range list {
			if v.Page == "/hand" && v.Behind == behind {
				list[i].Opened = "works"
			}
		}
		if _, wrong := count(list); !strings.HasPrefix(wrong, "the page by hand never fails") {
			t.Errorf("behind %q: got %q", behind, wrong)
		}
	}
	silent := visits(0, 0)
	silent[0].Sent = "SILENT"
	if _, wrong := count(silent); !strings.Contains(wrong, "isn't told") {
		t.Errorf("a silent one: got %q", wrong)
	}
}
