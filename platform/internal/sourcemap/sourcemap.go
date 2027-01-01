// Package sourcemap writes and reads source maps: files that lead from a place in
// JavaScript to the line that it was made from. Browsers know them, and so do
// most programs that collect the errors of a website. The format is ECMA-426,
// https://tc39.es/ecma426/.
package sourcemap

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// A Piece is a part of a JavaScript file that comes from one line of another
// file. It ends where the next one starts, or with its own line.
type Piece struct {
	Row, Column int    // where it starts, both from 0. A column is a unit of UTF-16
	File        string // the other file, or "" if this part has no source
	Line        int    // the line there, from 1
	Name        string // of the function that starts here, or ""
}

// file is a map as it is written.
type file struct {
	Version  int      `json:"version"`
	Sources  []string `json:"sources"`
	Names    []string `json:"names"`
	Mappings string   `json:"mappings"`
}

const digits = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// Encode writes a map with these pieces, which are in the order of the file.
func Encode(pieces []Piece) []byte {
	f := file{Version: 3, Sources: []string{}, Names: []string{}}
	index := func(list *[]string, known map[string]int, s string) int {
		n, ok := known[s]
		if !ok {
			n = len(*list)
			known[s] = n
			*list = append(*list, s)
		}
		return n
	}
	sources, names := map[string]int{}, map[string]int{}
	var b strings.Builder
	// Each number is the difference to the last one of its kind.
	number := func(last *int, n int) {
		d := (n - *last) << 1
		if d < 0 {
			d = -d | 1
		}
		*last = n
		for ; d > 31; d >>= 5 {
			b.WriteByte(digits[d&31|32])
		}
		b.WriteByte(digits[d])
	}
	var row, column, source, line, col, name int
	first := true
	for _, p := range pieces {
		for ; row < p.Row; row++ {
			b.WriteByte(';')
			column, first = 0, true
		}
		if !first {
			b.WriteByte(',')
		}
		first = false
		number(&column, p.Column)
		if p.File == "" {
			continue
		}
		number(&source, index(&f.Sources, sources, p.File))
		number(&line, p.Line-1)
		number(&col, 0)
		if p.Name != "" {
			number(&name, index(&f.Names, names, p.Name))
		}
	}
	f.Mappings = b.String()
	text, err := json.Marshal(f)
	if err != nil {
		panic(err) // there are only texts and numbers in it
	}
	return append(text, '\n')
}

// A Map finds the source of a place.
type Map struct {
	pieces []Piece
}

// Decode reads a map.
func Decode(data []byte) (*Map, error) {
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.Version != 3 {
		return nil, fmt.Errorf("a source map of version %d", f.Version)
	}
	broken := errors.New("a damaged source map")
	m := new(Map)
	var source, line, col, name int
	for row, text := range strings.Split(f.Mappings, ";") {
		column := 0
		for piece := range strings.SplitSeq(text, ",") {
			if piece == "" {
				continue
			}
			var numbers []int
			n, shift := 0, 0
			for i := range len(piece) {
				d := strings.IndexByte(digits, piece[i])
				if d < 0 || shift > 30 {
					return nil, broken
				}
				n |= d & 31 << shift
				if shift += 5; d > 31 {
					continue
				}
				if n&1 > 0 {
					n = -n
				}
				numbers = append(numbers, n/2)
				n, shift = 0, 0
			}
			if shift > 0 || !slices.Contains([]int{1, 4, 5}, len(numbers)) {
				return nil, broken
			}
			p := Piece{Row: row}
			for i, last := range []*int{&column, &source, &line, &col, &name}[:len(numbers)] {
				if *last += numbers[i]; *last < 0 {
					return nil, broken
				}
			}
			p.Column = column
			if len(numbers) > 1 {
				if source >= len(f.Sources) {
					return nil, broken
				}
				p.File, p.Line = f.Sources[source], line+1
			}
			if len(numbers) > 4 {
				if name >= len(f.Names) {
					return nil, broken
				}
				p.Name = f.Names[name]
			}
			m.pieces = append(m.pieces, p)
		}
	}
	return m, nil
}

// Find returns the piece that a place belongs to, both numbers from 0. Name is
// the function around it then. A place without a source gives an empty File.
func (m *Map) Find(row, column int) Piece {
	n := sort.Search(len(m.pieces), func(i int) bool {
		p := m.pieces[i]
		return p.Row > row || p.Row == row && p.Column > column
	})
	if n == 0 || m.pieces[n-1].Row != row {
		return Piece{}
	}
	found := m.pieces[n-1]
	for i := n - 1; i >= 0 && found.File != "" && found.Name == ""; i-- {
		switch p := m.pieces[i]; p.File {
		case found.File:
			found.Name = p.Name
		case "": // the translator added something to the function
		default:
			return found // the file before this one
		}
	}
	return found
}
