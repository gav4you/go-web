package page

import (
	"strconv"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// really is the value of State.Count for which the texts are really long.
const really = 5

// long goes through texts in all the ways that could take a time with the
// square of their length. The browser test looks at the time for long ones.
func long(s *conform.State, b *web.Browser, e web.Event) {
	n := 2000
	if s.Count == really {
		n = 24000
	}
	for _, words := range []string{"hello world ", "שלום עולם ", "a😀b é "} {
		t := strings.Repeat(words, n)
		s.Int(cut(t), ends(t), reads(t), pieces(t), jumps(t), meets(t), longer(words, n/4), len(hex(t)))
		again := strings.Repeat(words, n)
		s.Int(alike(t, again), alike(t+"a", again+"b"), alike("a"+t, "b"+again))
		s.Int(len(strings.TrimSpace(strings.Repeat(" ", n)+t)), len(strings.Fields(t)))
		pair := struct{ A, B string }{t + "א", again + "ב"}
		same := 0
		for i := range len(pair.A) {
			if pair.A[i] == pair.B[i] {
				same++
			}
		}
		s.Int(same)
	}
}

// cut takes off one word after the other.
func cut(t string) int {
	sum := 0
	for {
		i := strings.Index(t, " ")
		if i < 0 {
			return sum
		}
		sum += i*3 + int(t[0])
		t = t[i+1:]
	}
}

// ends takes off letters at the start and at the end.
func ends(t string) int {
	sum := 0
	for len(t) > 9 {
		start, end := 1, len(t)-1
		for t[start]>>6 == 2 {
			start++
		}
		for t[end]>>6 == 2 {
			end--
		}
		sum += int(t[0]) + len(t[end:])
		t = t[start:end]
	}
	return sum
}

// reads looks at every byte, from both sides.
func reads(t string) int {
	sum := 0
	for i := 0; i < len(t); i++ {
		sum += int(t[i]) * (i % 7)
	}
	for i := len(t) - 1; i >= 0; i-- {
		sum += int(t[i]) * (i % 5)
	}
	return sum
}

// pieces cuts out the words in their order.
func pieces(t string) int {
	sum, start := 0, 0
	for i := range len(t) {
		if t[i] == ' ' {
			word := t[start:i]
			sum += len(word) * int(word[0])
			start = i + 1
		}
	}
	return sum
}

// jumps cuts out words here and there.
func jumps(t string) int {
	var starts []int
	for i, r := range t {
		if r == ' ' {
			starts = append(starts, i)
		}
	}
	sum := 0
	for i := range len(starts) - 1 {
		k := i * 7919 % (len(starts) - 1)
		word := t[starts[k]+1 : starts[k+1]]
		sum += len(word)*k%11 + int(word[0])
	}
	return sum
}

// meets goes from both sides to the middle.
func meets(t string) int {
	i, j, sum := 0, len(t)-1, 0
	for ; i < j; i, j = i+1, j-1 {
		if t[i] == t[j] {
			sum++
		}
		if t[i] == ' ' && t[j]>>6 != 2 {
			sum += len(t[i:j])
		}
	}
	return sum
}

// alike counts the bytes that two texts have in common at the start.
func alike(a, b string) int {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return i
}

// hex looks into three texts in turn.
func hex(t string) string {
	const digits = "0123456789abcdef"
	other := "ABCDEFGHIJKLMNOP"
	var out []byte
	for i := 0; i < len(t); i++ {
		out = append(out, digits[t[i]>>4], other[t[i]&15])
	}
	return string(out)
}

// longer asks for the length of a text that gets longer.
func longer(word string, n int) int {
	t := ""
	for i := range n {
		if len(t) > 0 {
			t += ", "
		}
		t += word + strconv.Itoa(i)
	}
	return len(t)
}
