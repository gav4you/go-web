// Package programs has small functions that calculate what pages often do. Go runs them, and page code does.
package programs

import (
	"encoding/json"
	"strconv"
	"strings"
)

type Program struct {
	Name string
	Run  func() string
}

var All = []Program{
	{"numbers in a new list", newNumbers},
	{"counting in a new list", counting},
	{"fractions in a new list", newFractions},
	{"texts in a new list", newTexts},
	{"truths in a new list", newTruths},
	{"records in a new list", newRecords},
	{"a table of new lists", table},
	{"an array of numbers", array},
	{"an array of records", arrayOfRecords},
	{"two arrays with the same numbers", same},
	{"the least and the most of three numbers", numbers},
	{"the least and the most of three texts", texts},
	{"the least and the most of three fractions", fractions},
	{"a list grows", grow},
	{"parts of a list", parts},
	{"the words of a text are counted", words},
	{"a text is cut and put together", cut},
	{"what a text starts with, ends with and has", find},
	{"letters outside of ASCII", letters},
	{"a number from a text", number},
	{"a text that isn't a number", noNumber},
	{"numbers with more than 53 bits", large},
	{"a checksum", checksum},
	{"functions from a loop", loop},
	{"a record is copied", copied},
	{"JSON from a record", toJSON},
	{"JSON into a record", fromJSON},
	{"JSON that is wrong", wrongJSON},
}

type point struct{ X, Y int }

func say(numbers ...int) string {
	text := ""
	for i, n := range numbers {
		if i > 0 {
			text += " "
		}
		text += strconv.Itoa(n)
	}
	return text
}

func truth(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func newNumbers() string {
	list := make([]int, 3)
	return say(list...)
}

func counting() string {
	bins := make([]int, 3)
	for i := 0; i < 7; i++ {
		bins[i%3]++
	}
	return say(bins...)
}

func newFractions() string {
	list := make([]float64, 2)
	list[0] += 0.5
	return truth(list[0] == 0.5) + " " + truth(list[1] == 0) + " " + truth(list[0]+list[1] > 0.4)
}

func newTexts() string {
	list := make([]string, 3)
	list[1] += "b"
	return "[" + list[0] + "|" + list[1] + "|" + list[2] + "]"
}

func newTruths() string {
	list := make([]bool, 2)
	return truth(list[0]) + " " + truth(!list[0]) + " " + truth(list[0] == false)
}

func newRecords() string {
	list := make([]point, 2)
	list[1].X = 3
	return say(list[0].X, list[1].X, list[1].Y)
}

func table() string {
	rows := make([][]int, 2)
	for i := range rows {
		rows[i] = make([]int, 2)
	}
	rows[1][1] = 4
	return say(rows[0][0], rows[1][0], rows[1][1])
}

func array() string {
	var list [30]int
	list[2] += 5
	return say(list[0], list[2], len(list))
}

func arrayOfRecords() string {
	var list [3]point
	list[2].Y++
	return say(list[0].X, list[2].Y, len(list))
}

func same() string {
	a, b := [3]int{1, 2, 3}, [3]int{1, 2, 3}
	first := a == b
	b[2] = 4
	return truth(first) + " " + truth(a == b)
}

func numbers() string {
	a, b, c := 3, 1, 2
	return say(min(a, b, c), max(a, b, c))
}

func texts() string {
	a, b, c := "c", "a", "b"
	return min(a, b, c) + " " + max(a, b, c)
}

func fractions() string {
	a, b, c := 2.5, 0.5, 1.5
	return truth(min(a, b, c) == 0.5) + " " + truth(max(a, b, c) == 2.5)
}

func grow() string {
	var list []int
	for i := 0; i < 100; i++ {
		list = append(list, i)
	}
	return say(len(list), list[0], list[99])
}

func parts() string {
	list := []int{1, 2, 3, 4, 5}
	n := copy(list[1:], list[3:])
	return say(append(list[:2], list[4:]...)...) + " " + strconv.Itoa(n)
}

func words() string {
	count := map[string]int{}
	for _, word := range strings.Fields(" to be  or not to be ") {
		count[word]++
	}
	delete(count, "or")
	sum := 0
	for _, n := range count {
		sum += n
	}
	return say(len(count), count["to"], count["or"], sum)
}

func cut() string {
	list := strings.Split("milk,bread,,salt", ",")
	return strings.Join(list, "+") + " " + strings.ReplaceAll("a-b-c", "-", "_") + " " + strings.Repeat("ab", 3) + strconv.Itoa(len(list))
}

func find() string {
	s := "The quick brown fox"
	return truth(strings.HasPrefix(s, "The")) + " " + truth(strings.HasSuffix(s, "The")) + " " + truth(strings.Contains(s, "brown")) + " " + say(strings.Index(s, "quick"), strings.Index(s, "slow"))
}

func letters() string {
	s := " Größe 4 € "
	sum := 0
	for _, r := range s {
		sum += int(r)
	}
	return strings.ToUpper(strings.TrimSpace(s)) + " " + say(len(s), len([]rune(s)), int([]byte(s)[4]), sum)
}

func number() string {
	n, err := strconv.Atoi("-1234")
	return say(n+1) + " " + truth(err == nil)
}

func noNumber() string {
	_, err := strconv.Atoi("12 \"apples\"")
	return err.Error()
}

func large() string {
	n := 9007199254740993
	m := n * 3
	return say(n, m, m/7, m%1000, -n)
}

func checksum() string {
	sum := uint32(2166136261)
	for _, b := range []byte("The quick brown fox") {
		sum ^= uint32(b)
		sum *= 16777619
	}
	return strconv.Itoa(int(sum))
}

func loop() string {
	var list []func() int
	for i := 0; i < 3; i++ {
		list = append(list, func() int { return i * i })
	}
	return say(list[0](), list[1](), list[2]())
}

func copied() string {
	a := point{1, 2}
	b := a
	p := &a
	p.X = 5
	return say(a.X, b.X, b.Y)
}

type order struct {
	Name   string
	Lines  []point
	Sizes  [2]int
	Notes  map[string]string
	Paid   bool
	Weight float64
	Tags   []string `json:"tags,omitempty"`
}

func toJSON() string {
	text, err := json.Marshal(order{Name: `Ada "A" <Lovelace>`, Lines: []point{{1, 2}, {3, 4}}, Sizes: [2]int{5, 6}, Notes: map[string]string{"b": "2", "a": "1"}, Weight: 1.5})
	if err != nil {
		return err.Error()
	}
	return string(text)
}

func fromJSON() string {
	var o order
	if err := json.Unmarshal([]byte(`{"Name":"Ada","Lines":[{"X":1},{"X":2,"Y":3}],"Sizes":[7,8],"Notes":{"a":"b"},"Paid":true,"tags":["x","y"]}`), &o); err != nil {
		return err.Error()
	}
	return o.Name + " " + say(len(o.Lines), o.Lines[1].Y, o.Lines[0].Y, o.Sizes[1]) + " " + o.Notes["a"] + " " + truth(o.Paid) + " " + strings.Join(o.Tags, "-")
}

func wrongJSON() string {
	var o order
	return truth(json.Unmarshal([]byte(`{"Name":`), &o) == nil) + truth(json.Unmarshal([]byte(`{"Name":5}`), &o) == nil)
}
