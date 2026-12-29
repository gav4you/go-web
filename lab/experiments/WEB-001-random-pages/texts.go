package main

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"strconv"
	"strings"
)

// readLines returns the lines of a file as they are, without those that are empty or a comment.
func readLines(name string) (lines []string) {
	text, err := fs.ReadFile(tables, name)
	if err != nil {
		panic(err)
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines
}

// marks stand for what can't be seen, or not at the end of a line.
var marks = strings.NewReplacer("^t", "\t", "^n", "\n", "^r", "\r", "^0", "\x00", "^b", "\ufeff", "^u", "\u2028", "^d", "\x7f", "^s", " ", "^e", "")

// allTexts puts every value of the table into everything that can stand around it.
func allTexts() (list []string) {
	var values, some []string
	for _, line := range readLines("json/values.txt") {
		value, isSome := strings.CutPrefix(line, "^+")
		values = append(values, value)
		if isSome {
			some = append(some, value)
		}
	}
	seen := map[string]bool{}
	add := func(around, values []string) {
		for _, a := range around {
			for _, v := range values {
				if text := marks.Replace(strings.ReplaceAll(a, "@", v)); !seen[text] {
					seen[text] = true
					list = append(list, text)
				}
			}
		}
	}
	add(readLines("json/around.txt"), values)
	add(readLines("json/whole.txt"), some)
	return list
}

// textPage reads each text into a new struct, into one whose two fields share a value, and into one that keeps what
// it got from the texts before. Then it writes all of them as JSON.
const textPage = `
type T struct {
	A KIND
	B KIND ` + "`json:\",omitempty\"`" + `
}

var kept T

func body() {
TEXTS}

func one(s string) {
	var empty T
	note.Bool(json.Unmarshal([]byte(s), &empty) == nil)
	show(empty.A)
	show(empty.B)
	old := OLD
	filled := T{old, old}
	note.Bool(json.Unmarshal([]byte(s), &filled) == nil)
	show(filled.A)
	show(filled.B)
	show(old)
	note.Bool(json.Unmarshal([]byte(s), &kept) == nil)
	show(kept.A)
	show(kept.B)
	text, err := json.Marshal(empty)
	note.Text(string(text))
	note.Bool(err == nil)
	text, err = json.Marshal(&filled)
	note.Text(string(text))
	note.Bool(err == nil)
	text, err = json.Marshal(kept)
	note.Text(string(text))
	note.Bool(err == nil)
	text, err = json.Marshal(kept.A)
	note.Text(string(text))
	note.Bool(err == nil)
}

func show(v KIND) { SHOW }

DECLARED
`

// texts writes the pages that read all texts into fields of all types.
func (c *checker) texts() (pages []sample, err error) {
	texts := allTexts()
	for i, row := range readTable("json/types.txt") {
		row = append(row, "")
		// In another order for each type, so that the texts before one are not always like it.
		r := rand.New(rand.NewPCG(0, uint64(i)))
		list := append([]string{}, texts...)
		r.Shuffle(len(list), func(i, k int) { list[i], list[k] = list[k], list[i] })
		size := 11 + 7*strings.Count(row[2]+row[3], "note.")
		for len(list) > 0 {
			var calls strings.Builder
			n := min(6000/size, len(list))
			for _, text := range list[:n] {
				fmt.Fprintf(&calls, "\tone(%s)\n", strconv.Quote(text))
			}
			list = list[n:]
			code := withImports(strings.NewReplacer("KIND", row[0], "OLD", row[1], "SHOW", row[2], "DECLARED", row[3], "TEXTS", calls.String()).Replace(textPage))
			if len(c.check(code).errs) > 0 {
				return nil, noPage("json/types.txt", row)
			}
			pages = append(pages, sample{fmt.Sprintf("JSON into %s with %s: part %d", row[0], row[1], 1+len(pages)), code})
		}
	}
	return pages, nil
}

// compareTexts does the same with JSON.
func compareTexts(c *checker, p platform, small bool) (bool, error) {
	pages, err := c.texts()
	if err != nil {
		return false, err
	}
	fmt.Printf("%d texts in JSON for %d types.\n", len(allTexts()), len(readTable("json/types.txt")))
	p.ends = true
	return compareLists(c, p, small, nil, list{"pages with JSON", pages})
}
