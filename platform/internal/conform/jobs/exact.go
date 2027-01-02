package jobs

import (
	"fmt"
	"strconv"

	"github.com/gav4you/go-web/platform/internal/conform/jobs/kit"
	"github.com/gav4you/go-web/platform/web"
)

// Exact calculates at the limits of its types, and with lists of every kind. The page and the job
// do the same, because a job gets quicker code for some of it.
var Exact = page{Open: exact, Actions: []action{{Name: "result", Do: kit.Event}}, Jobs: []web.Job{{Name: "sums", Do: sums}}}

func exact(s *state, b *web.Browser, start web.Start) {
	text, _ := sums("", nil)
	kit.Say(s, b, text)
	b.Work("result", "sums", "")
}

// sums returns numbers that come out differently when any of its calculations does.
func sums(input string, tell func(string)) (string, error) {
	var signed, unsigned [6]uint32
	for _, a := range []int64{0, 1, -7, 1<<32 + 5, 1<<53 - 1, 1 << 53, 1<<53 + 1, 1<<63 - 1, 1 - 1<<53, -1 << 53, -1<<53 - 1, -1 << 63} {
		for _, b := range []int64{0, 1, 2, -2, 3, 1 << 31, 1<<53 - 1, 1<<62 + 1, -1<<53 - 1, -1 << 63} {
			note(&signed, results(a, b))
		}
	}
	for _, a := range []uint64{0, 1, 7, 1<<32 - 1, 1<<53 - 1, 1 << 53, 1<<53 + 1, 1 << 63, 1<<64 - 1} {
		for _, b := range []uint64{0, 1, 2, 3, 1 << 31, 1<<53 - 1, 1<<63 + 1, 1<<64 - 1} {
			note(&unsigned, results(a, b))
		}
	}
	return fmt.Sprint(signed, unsigned, lists()), nil
}

// results has no loop, so only a job takes it for something that runs often.
func results[T int64 | uint64](a, b T) [6]T {
	return [...]T{a + b, a - b, a * b, a &^ b, a ^ b, a/(b|1) - a%(b|1)}
}

func note[T int64 | uint64](sums *[6]uint32, all [6]T) {
	for i, n := range all {
		for _, c := range fmt.Sprint(n) {
			sums[i] = sums[i]*31 + uint32(c)
		}
		if n == 0 && 1/float64(n) < 0 { // In JavaScript, 0 times a number below 0 is -0.
			sums[i]++
		}
	}
}

// lists makes, changes and reads lists of whole numbers, fractions and texts.
func lists() string {
	whole, parts, words := make([]int, 3, 5), make([]float64, 3, 5), make([]string, 3, 5)
	for i := range 40 {
		whole, parts, words = append(whole, i*i-9), append(parts, float64(i)/8), append(words, strconv.Itoa(i))
	}
	short := append(parts[:20], 0.5) // This changes parts, too.
	parts = append(parts, short[19:]...)
	clear(whole[:2])
	var table [4][5]float64
	sum := 0
	for i := range table {
		for j := range table[i] {
			table[i][j] = parts[i*8+j]*float64(whole[i+j]) + table[i/2][j]
			sum += whole[i*5+j] ^ len(words[i*j])
		}
	}
	return fmt.Sprint(parts[18:23], len(parts), sum, table, words[1:5])
}
