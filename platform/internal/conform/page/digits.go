package page

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// digits needs every digit of integers with 64 bits, and their overflow.
func digits(s *conform.State, b *web.Browser, e web.Event) {
	hashes(s)
	randoms(s)
	numbered(s)
	edges(s)
	rounding(s)
	everywhere(s)
	s.Int(sink(5000))
}

func sink(n int) int {
	if n == 0 {
		return 0
	}
	return sink(n-1) + 1
}

const (
	offset = 14695981039346656037
	prime  = 1099511628211
)

func hash(text string) uint64 {
	h := uint64(offset)
	for i := range len(text) {
		h ^= uint64(text[i])
		h *= prime
	}
	return h
}

func hashes(s *conform.State) {
	for _, text := range []string{"", "a", "The quick brown fox", "דג"} {
		h := hash(text)
		s.Text(text + " " + strconv.Itoa(int(h>>1)))
		s.Int(int(h), int(uint32(h)), int(h>>32), int(int8(h)), int(h%1000), int(h/1000))
		s.Bool(h > 1<<63, h == hash(text), h&1 == 1)
	}
}

type mixer uint64

type source struct{ at mixer }

// next gives random numbers in the way that is called splitmix64.
func (m *source) next() uint64 {
	m.at += 0x9e3779b97f4a7c15
	z := m.at
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return uint64(z ^ z>>31)
}

func randoms(s *conform.State) {
	m := &source{}
	for range 20 {
		x := m.next()
		s.Int(int(x), int(x%6)+1, int(int64(x)%6))
		s.Float(float64(x>>11)/(1<<53), float64(x), float64(int64(x)))
	}
	seed := 1
	for range 10 {
		seed = seed*6364136223846793005 + 1442695040888963407
		s.Int(seed, seed>>33, -seed)
	}
}

// numbered reads numbers that servers give to things, such as 1893456000000000001.
func numbered(s *conform.State) {
	type post struct {
		ID     int64
		Parent uint64            `json:"parent,omitempty"`
		Likes  map[uint64]string `json:"likes"`
		List   []int
		Size   float64
	}
	var p post
	err := json.Unmarshal([]byte(`{"ID":1893456000000000001,"parent":18446744073709551615,"likes":{"9007199254740993":"a","18446744073709551615":"b","7":"c"},"List":[9223372036854775807,-9223372036854775808,9007199254740992,1],"Size":9007199254740993}`), &p)
	s.Bool(err == nil, p.ID == 1893456000000000001, p.ID == 1893456000000000000, p.Parent == math.MaxUint64)
	s.Int(int(p.ID), int(p.Parent), len(p.Likes))
	s.Int(p.List...)
	s.Float(p.Size)
	s.Text(p.Likes[9007199254740993], p.Likes[9007199254740992], p.Likes[math.MaxUint64], p.Likes[7])
	data, err := json.Marshal(p)
	s.Text(string(data))
	for _, text := range []string{
		`{"ID":9223372036854775808}`, `{"ID":-9223372036854775809}`, `{"parent":18446744073709551616}`, `{"parent":-1}`, `{"ID":9223372036854775807}`, `{"ID":1e3}`, `{"ID":1893456000000000001.0}`,
		`{"likes":{"18446744073709551616":"x"}}`, `{"likes":{"18446744073709551615":"x"}}`, `{"Size":18446744073709551616}`,
	} {
		var q post
		err := json.Unmarshal([]byte(text), &q)
		s.Bool(err == nil)
		s.Int(int(q.ID), int(q.Parent), len(q.Likes))
		s.Float(q.Size)
	}
	for _, text := range []string{"9007199254740993", "-9007199254740993", "9223372036854775807", "-9223372036854775808", "9223372036854775808", "-9223372036854775809", "+9223372036854775807", "000000000000000000000000000012", "99999999999999999999999999"} {
		n, err := strconv.Atoi(text)
		s.Int(n)
		s.Bool(err == nil, n == math.MaxInt64, n == math.MinInt64, n > 1<<53)
		if err != nil {
			s.Text(err.Error())
		}
		s.Text(strconv.Itoa(n), strconv.Itoa(-n))
	}
}

func edges(s *conform.State) {
	high, low := math.MaxInt64, math.MinInt64
	s.Int(high+1, low-1, -low, low/-1, low%-1, high*high, low*low, high*2, low*2, ^high, ^low, high-low, low-high, low>>63, high<<1, high<<63, low<<1)
	s.Int(min(high, low), max(high, low), min(high, 3, 1<<60), max(low, -5, -1<<60), min(low, low+1))
	high++
	s.Int(high)
	high--
	s.Int(high)
	var u uint64
	u--
	s.Text(strconv.Itoa(int(u>>1)), strconv.Itoa(int(u)))
	s.Bool(u == math.MaxUint64, u > 1<<63, -u == 1, ^u == 0)
	u += 2
	s.Int(int(u), int(-u>>1), int(^u>>1))
	s.Int(int(uint64(low)>>1), int(int32(low>>20)), int(uint16(high>>3)), int(int64(uint64(low))), int(uint64(high)+5))
	switch u - 2 {
	case math.MaxUint64:
		s.Text("the largest")
	default:
		s.Text("something else")
	}
	// Loops that start with large numbers and end with small ones.
	for i := -(1<<53 + 2); i < -(1<<53 - 3); i++ {
		s.Int(i)
		s.Bool(i == -(1<<53-1), i == -(1<<53))
	}
	start := 1<<53 + 2
	for i := start; i > 1<<53-3; i-- {
		s.Int(i)
		s.Bool(i == 1<<53-1, i == 1<<53)
	}
	n := low
	count := 0
	for n < 0 {
		n /= 1000
		count++
	}
	s.Int(count)
	for i := range int64(3) {
		s.Int(int(i) + high)
	}
	for _, k := range []uint{0, 1, 31, 32, 52, 53, 62, 63, 64, 200} {
		s.Int(1<<k, -1<<k, high>>k, low>>k, int(uint64(math.MaxUint64)>>k), int(uint64(math.MaxUint64)<<k>>1))
	}
}

// rounding goes between integers and floats, where only some digits stay.
func rounding(s *conform.State) {
	for _, n := range []int64{1<<53 + 1, 1<<53 + 3, -(1<<53 + 1), 1<<60 + 1<<36, 1<<60 + 1<<36 + 1, -(1<<60 + 1<<36 + 1), 1<<62 - 1, math.MaxInt64, math.MinInt64, 1<<24 + 1, 1<<40 + 1} {
		s.Float(float64(n), float64(float32(n)), float64(n)/2, float64(uint64(n)), float64(float32(uint64(n))))
		s.Bool(float64(n) == 1<<53, float64(n+1) == float64(n))
	}
	for _, x := range []float64{1 << 53, 1<<53 + 2, 1e17, -1e18, 9223372036854774784, -9223372036854775808, 123456789012345678} {
		s.Int(int(x), int(x)+1, int(int64(x)>>3))
	}
	for _, x := range []float64{1 << 63, 1.5e19, 18446744073709549568} {
		s.Int(int(uint64(x)>>1), int(uint64(x)%1000))
	}
	a, z := int64(1<<53+65), uint64(1<<63+66)
	s.Text(string(rune(a)), string(rune(z)))
}

// everywhere keeps large integers in all kinds of variables.
func everywhere(s *conform.State) {
	type pair struct{ A, B int64 }
	const big = 1<<60 + 7
	x := pair{big, -big}
	y := x
	y.A++
	s.Bool(x == y, x == pair{big, -big}, [2]int64{big, 1} == [2]int64{big, 1}, [2]int64{big, 1} == [2]int64{big + 1, 1})
	m := map[int64]int{big: 1, big + 1: 2}
	m[big] += 5
	m[big+1]++
	s.Int(m[big], m[big+1], m[big+2], len(m))
	delete(m, big)
	s.Int(len(m))
	list := []int64{big, big + 1}
	list[0] -= big
	list[1] %= 1000
	list = append(list, big<<1)
	s.Int(int(list[0]), int(list[1]), int(list[2]))
	sum := 0
	add := func(n ...int) {
		for _, n := range n {
			sum += n
		}
	}
	add(big, big, big, big, big, big, big, big, big)
	s.Int(sum)
	s.Count = big
	s.Count++
	s.Table["big"] = big
	s.Table["big"] *= 3
}
