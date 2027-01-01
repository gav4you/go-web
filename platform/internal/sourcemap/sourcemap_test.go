package sourcemap

import (
	"reflect"
	"testing"
)

var pieces = []Piece{
	{Row: 0, Column: 7, File: "example.org/shop/cart/cart.go", Line: 31, Name: "cart.Add"},
	{Row: 0, Column: 19, File: "example.org/shop/cart/cart.go", Line: 32},
	{Row: 0, Column: 1200, File: "example.org/shop/cart/cart.go", Line: 4},
	{Row: 0, Column: 1201},
	{Row: 2, Column: 0, File: "example.org/shop/page.go", Line: 100000, Name: "shop.Open"},
	{Row: 2, Column: 33, File: "example.org/shop/page.go", Line: 1},
	{Row: 2, Column: 40, File: "example.org/shop/other.js", Line: 7},
}

func TestThereAndBack(t *testing.T) {
	data := Encode(pieces)
	m, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.pieces, pieces) {
		t.Errorf("got  %v\nwant %v\n%s", m.pieces, pieces, data)
	}
}

func TestFind(t *testing.T) {
	m, err := Decode(Encode(pieces))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		row, column int
		file        string
		line        int
		name        string
	}{
		{0, 0, "", 0, ""},
		{0, 7, "example.org/shop/cart/cart.go", 31, "cart.Add"},
		{0, 18, "example.org/shop/cart/cart.go", 31, "cart.Add"},
		{0, 19, "example.org/shop/cart/cart.go", 32, "cart.Add"},
		{0, 1200, "example.org/shop/cart/cart.go", 4, "cart.Add"},
		{0, 9999, "", 0, ""},
		{1, 5, "", 0, ""},
		{2, 0, "example.org/shop/page.go", 100000, "shop.Open"},
		{2, 39, "example.org/shop/page.go", 1, "shop.Open"},
		{2, 40, "example.org/shop/other.js", 7, ""},
		{9, 0, "", 0, ""},
		{-1, 0, "", 0, ""},
	} {
		if p := m.Find(c.row, c.column); p.File != c.file || p.Line != c.line || p.Name != c.name {
			t.Errorf("%d:%d is from %+v, not %s:%d in %s", c.row, c.column, p, c.file, c.line, c.name)
		}
	}
}

func TestDamaged(t *testing.T) {
	for _, text := range []string{
		``, `[]`, `{"version":2}`,
		`{"version":3,"sources":["a"],"names":[],"mappings":"AA"}`,        // two numbers
		`{"version":3,"sources":["a"],"names":[],"mappings":"ACAA"}`,      // a second source
		`{"version":3,"sources":["a"],"names":[],"mappings":"AAAAA"}`,     // a name
		`{"version":3,"sources":["a"],"names":[],"mappings":"DAAA"}`,      // a column below zero
		`{"version":3,"sources":["a"],"names":[],"mappings":"A!AA"}`,      // not a digit
		`{"version":3,"sources":["a"],"names":[],"mappings":"AAAg"}`,      // half a number
		`{"version":3,"sources":["a"],"names":[],"mappings":"ggggggggA"}`, // a number with 45 bits
	} {
		if m, err := Decode([]byte(text)); err == nil {
			t.Errorf("%s gives %v", text, m.pieces)
		}
	}
}
