// Package tools has page code that uses Go's own packages, in the style of ordinary
// programs. Page code gets these packages from the source of the Go that is installed.
package tools

import (
	"bytes"
	"cmp"
	"container/heap"
	"container/list"
	"container/ring"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/bits"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

const story = `The quick brown fox jumps over the lazy dog. The dog sleeps, and the fox
runs on: over hills, "through" the woods — and home.

L'été, la forêt est à lui. Ὀδυσσεύς isst Käse; ДОМ, дом. ǅ ß ŉ 😀 e` + "\u0301" + `!`

// Counting finds out which words come most often.
func Counting(s *conform.State, b *web.Browser, e web.Event) {
	words := strings.FieldsFunc(strings.ToLower(story), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) && r != '\''
	})
	counts := map[string]int{}
	for _, w := range words {
		counts[w]++
	}
	type entry struct {
		word  string
		times int
	}
	var most []entry
	for w, n := range counts {
		most = append(most, entry{w, n})
	}
	sort.Slice(most, func(i, j int) bool {
		if most[i].times != most[j].times {
			return most[i].times > most[j].times
		}
		return most[i].word < most[j].word
	})
	s.Text(fmt.Sprint(most[:5]), fmt.Sprint(len(most)))
	slices.SortStableFunc(most, func(a, b entry) int { return cmp.Compare(len(a.word), len(b.word)) })
	s.Text(fmt.Sprint(most[:9]))
	slices.SortFunc(most, func(a, b entry) int {
		return cmp.Or(-cmp.Compare(a.times, b.times), strings.Compare(b.word, a.word))
	})
	s.Text(fmt.Sprint(most[:5]))
	s.Text(slices.Sorted(maps.Keys(counts))...)

	// What sorts a list changes it, and what searches it counts on that.
	names := []string{"pear", "Apple", "fig", "Éclair", "apple"}
	sort.Strings(names)
	s.Text(names...)
	i, found := slices.BinarySearch(names, "fig")
	s.Int(i, sort.SearchStrings(names, "b"), slices.Index(names, "Éclair"))
	s.Bool(found, slices.IsSorted(names), slices.Contains(names, "Fig"))
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	s.Text(strings.Join(names, " "))
	names = slices.Compact(append(names, "Apple", "Apple"))
	names = slices.DeleteFunc(names, func(t string) bool { return len(t) > 5 })
	s.Text(strings.Join(slices.Insert(names, 1, "one", "two"), " "))
	slices.Reverse(names)
	s.Text(names...)
	s.Text(slices.MaxFunc(names, func(a, b string) int { return cmp.Compare(len(a), len(b)) }))
	for part := range slices.Chunk([]int{1, 2, 3, 4, 5}, 2) {
		s.Int(len(part), slices.Max(part))
	}
	groups := map[bool][]string{}
	for i, w := range slices.Backward(words) {
		groups[i%2 == 0] = append(groups[i%2 == 0], w)
	}
	s.Text(groups[true][0], groups[false][0])
	other := maps.Clone(counts)
	delete(other, "fox")
	maps.DeleteFunc(other, func(w string, n int) bool { return n > 2 })
	s.Bool(maps.Equal(counts, other))
	s.Int(len(counts), len(other))
}

// queue is a heap of tasks. The most urgent one comes first.
type queue []*task

type task struct {
	name          string
	urgent, place int
}

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].urgent > q[j].urgent }
func (q queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].place, q[j].place = i, j
}
func (q *queue) Push(x any) {
	t := x.(*task)
	t.place = len(*q)
	*q = append(*q, t)
}
func (q *queue) Pop() any {
	old := *q
	t := old[len(old)-1]
	old[len(old)-1] = nil
	*q = old[:len(old)-1]
	return t
}

// cache forgets what nobody has asked for the longest time.
type cache struct {
	size  int
	order *list.List
	items map[string]*list.Element
}

type item struct {
	key   string
	value int
}

func (c *cache) put(key string, value int) {
	if at := c.items[key]; at != nil {
		at.Value.(*item).value = value
		c.order.MoveToFront(at)
		return
	}
	c.items[key] = c.order.PushFront(&item{key, value})
	if c.order.Len() > c.size {
		last := c.order.Back()
		delete(c.items, c.order.Remove(last).(*item).key)
	}
}

func (c *cache) get(key string) (int, bool) {
	at, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(at)
	return at.Value.(*item).value, true
}

// Queues uses the packages under container.
func Queues(s *conform.State, b *web.Browser, e web.Event) {
	q := queue{}
	for i, name := range []string{"wash", "cook", "read", "sleep", "call"} {
		heap.Push(&q, &task{name: name, urgent: (i*7 + 3) % 5})
	}
	late := q[len(q)-1]
	late.urgent = 9
	heap.Fix(&q, late.place)
	for q.Len() > 0 {
		t := heap.Pop(&q).(*task)
		s.Text(fmt.Sprintf("%s %d", t.name, t.urgent))
	}
	c := &cache{2, list.New(), map[string]*list.Element{}}
	c.put("a", 1)
	c.put("b", 2)
	n, ok := c.get("a")
	c.put("c", 3)
	_, gone := c.get("b")
	s.Int(n, c.order.Len())
	s.Bool(ok, gone)
	for at := c.order.Front(); at != nil; at = at.Next() {
		s.Text(at.Value.(*item).key)
	}
	r := ring.New(4)
	for i := range r.Len() {
		r.Value = i * i
		r = r.Next()
	}
	r.Move(2).Do(func(x any) { s.Int(x.(int)) })
	s.Int(bits.OnesCount(255), bits.LeadingZeros64(1), bits.Len(1000), bits.TrailingZeros(96), int(bits.Reverse8(6)))
}

// slow gives one byte each time, and an error at the end.
type slow struct {
	text []byte
	err  error
}

func (r *slow) Read(p []byte) (int, error) {
	if len(r.text) == 0 {
		return 0, r.err
	}
	if len(p) == 0 {
		return 0, nil
	}
	p[0] = r.text[0]
	r.text = r.text[1:]
	return 1, nil
}

// upper is a writer that passes everything on in capital letters.
type upper struct{ to io.Writer }

func (u upper) Write(p []byte) (int, error) { return u.to.Write(bytes.ToUpper(p)) }

var errTorn = errors.New("torn")

// Streams reads and writes.
func Streams(s *conform.State, b *web.Browser, e web.Event) {
	var out strings.Builder
	n, err := io.Copy(upper{&out}, io.LimitReader(strings.NewReader("read only this much"), 14))
	s.Int(int(n))
	s.Text(out.String(), fmt.Sprint(err))

	all, err := io.ReadAll(&slow{[]byte("é, and then"), errTorn})
	s.Text(string(all), err.Error())
	s.Bool(err == errTorn)

	var both, copied bytes.Buffer
	from := io.TeeReader(io.MultiReader(strings.NewReader("one\ntwo"), bytes.NewBufferString("\nthree")), &copied)
	fmt.Fprintf(io.MultiWriter(&both, &out), "%05.1f|%x", 3.14159, "ü")
	_, err = both.ReadFrom(from)
	s.Bool(err == nil, bytes.Equal(both.Bytes()[len("003.1|c3bc"):], copied.Bytes()))
	for {
		line, err := both.ReadString('\n')
		s.Text(line)
		if err != nil {
			s.Bool(err == io.EOF)
			break
		}
	}
	s.Text(out.String())
	s.Int(both.Len(), both.Cap()-both.Available())

	r := strings.NewReader("né 😀")
	for {
		c, size, err := r.ReadRune()
		if err != nil {
			break
		}
		s.Int(int(c), size)
	}
	at, err := r.Seek(-4, io.SeekEnd)
	s.Int(int(at), r.Len())
	head := make([]byte, 6)
	k, err := io.ReadFull(r, head)
	s.Int(k)
	s.Bool(errors.Is(err, io.ErrUnexpectedEOF))
	k, err = r.ReadAt(head[:3], 1)
	s.Text(fmt.Sprint(k, err, head))
}

// Words changes and measures texts.
func Words(s *conform.State, b *web.Browser, e web.Event) {
	s.Text(strings.ToUpper(story), strings.ToLower(story), strings.ToTitle("ǆ straße"), strings.Title("hello wörld"))
	s.Bool(strings.EqualFold("ΌΣΟΣ", "όσος"), strings.EqualFold("Straße", "STRASSE"))
	caesar := func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return 'a' + (r-'a'+13)%26
		case r >= 'A' && r <= 'Z':
			return 'A' + (r-'A'+13)%26
		case r == ' ':
			return -1
		}
		return r
	}
	s.Text(strings.Map(caesar, "Hello, Wörld"), strings.Map(caesar, strings.Map(caesar, "Hello")))
	s.Text(strings.NewReplacer("<", "&lt;", ">", "&gt;", "&", "&amp;").Replace("a<b && c>d"))
	s.Text(strings.NewReplacer("a", "b", "b", "a", "é", "").Replace("abbaé"))
	for line := range strings.Lines(story) {
		s.Int(len(line), strings.IndexFunc(line, unicode.IsPunct), strings.LastIndexAny(line, "aeiou"))
	}
	for part := range strings.SplitSeq("a, b,,c", ",") {
		before, after, found := strings.Cut(part, " ")
		s.Text(before + "|" + after)
		s.Bool(found)
	}
	s.Text(strings.TrimFunc("123abc456", unicode.IsDigit), strings.Trim("--a-b--", "-"), strings.TrimLeft("xxyx", "x"), strings.TrimPrefix("unhappy", "un"))
	s.Text(strings.SplitN("a:b:c:d", ":", 3)...)
	s.Text(strings.SplitAfter("a:b:c", ":")...)
	s.Int(strings.Count("cheese", "e"), strings.Count("é—a", ""), strings.LastIndex("go gopher", "go"), strings.IndexByte("né", 0xa9))
	for _, r := range "aÉ5 \t€٣Ⅷ\u00ad😀" {
		s.Bool(unicode.IsLetter(r), unicode.IsUpper(r), unicode.IsDigit(r), unicode.IsNumber(r), unicode.IsSpace(r), unicode.IsPrint(r), unicode.IsSymbol(r), unicode.In(r, unicode.Latin, unicode.Greek))
		s.Int(int(unicode.ToLower(r)), int(unicode.SimpleFold(r)), utf8.RuneLen(r))
	}
	p := append([]byte("aé"), 0xff, 0xe2, 0x82, 'b', 0xc3)
	for len(p) > 0 {
		r, size := utf8.DecodeRune(p)
		s.Int(int(r), size)
		s.Bool(utf8.Valid(p), utf8.FullRune(p))
		p = p[size:]
	}
	s.Int(len(utf16.Encode([]rune("a😀"))), utf8.RuneCount([]byte{'n', 0xc3, 0xa9, 0xff}))
	s.Text(string(bytes.Title([]byte("one two"))))
	s.Text(string(bytes.Join(bytes.Fields([]byte(" a  b ")), []byte("+"))))
	s.Text(string(bytes.TrimSpace([]byte("\t x \n"))))
	s.Bool(bytes.Contains([]byte("né"), []byte{0xc3}), string(p) == "", string([]byte{0xff}) == "a", string([]byte{0xff}) != string([]byte{0xfe}))

	var text strings.Builder
	for _, c := range []byte("né€") {
		text.WriteByte(c)
	}
	text.WriteRune('\n')
	text.WriteString("end")
	fmt.Fprint(&text, 1, 2)
	s.Text(text.String())
	s.Int(text.Len())
}

// account is what several goroutines share on a server. A page has only one, but it can use
// the same code.
type account struct {
	mu    sync.RWMutex
	once  sync.Once
	money map[string]int
}

func (a *account) add(name string, n int) int {
	a.once.Do(func() { a.money = map[string]int{"start": 1} })
	a.mu.Lock()
	a.money[name] += n
	a.mu.Unlock()
	a.mu.RLock()
	n = a.money[name]
	a.mu.RUnlock()
	return n
}

var shared account

// A setting is a line such as: price = 12.50
type setting struct {
	name  string
	value any
}

// settings reads one setting from each line, and says which lines have none.
func settings(text string) (list []setting, wrong error) {
	n := 0
	for line := range strings.Lines(text) {
		n++
		line, _, _ = strings.Cut(line, "#")
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			wrong = errors.Join(wrong, fmt.Errorf("line %d: %q has no value", n, line))
			continue
		}
		v, err := read(strings.TrimSpace(value))
		if err != nil {
			wrong = errors.Join(wrong, fmt.Errorf("line %d: %w", n, err))
			continue
		}
		list = append(list, setting{strings.TrimSpace(name), v})
	}
	return list, wrong
}

func read(value string) (any, error) {
	if value == "" {
		return nil, strconv.ErrSyntax
	}
	if strings.ContainsRune("\"'`", rune(value[0])) {
		return strconv.Unquote(value)
	}
	if b, err := strconv.ParseBool(value); err == nil && len(value) > 1 {
		return b, nil
	}
	n, err := strconv.ParseInt(value, 0, 32)
	if err == nil || errors.Is(err, strconv.ErrRange) {
		return n, err
	}
	if per, ok := strings.CutSuffix(value, "%"); ok {
		f, err := strconv.ParseFloat(per, 64)
		return f / 100, err
	}
	return strconv.ParseFloat(value, 64)
}

// Settings reads a text with settings.
func Settings(s *conform.State, b *web.Browser, e web.Event) {
	list, err := settings(`# a shop
price = 12.50
count=0x_1F # hexadecimal
name = "caf\u00e9 \x41\101\n"
raw = ` + "`a\\n`" + `
sign = '\''
rate = 19%
open = true
big = 1e400
large = 3_000_000_000
none
empty =
odd = 1.2.3
text = "never ends
half = .5e-3
least = -0b1000_0000
`)
	for _, x := range list {
		s.Text(fmt.Sprintf("%s: %T %[2]v", x.name, x.value))
	}
	s.Text(err.Error())
	var number *strconv.NumError
	if errors.As(err, &number) {
		s.Text(number.Func, number.Num, number.Err.Error())
	}
	s.Bool(errors.Is(err, strconv.ErrRange), errors.Is(err, strconv.ErrSyntax))

	total := 0.0
	for _, price := range strings.Fields("0.1 0.2 0.3 1e-2 99.99") {
		f, err := strconv.ParseFloat(price, 32)
		s.Bool(err == nil)
		s.Float(f)
		f, _ = strconv.ParseFloat(price, 64)
		total += f
	}
	s.Float(total)

	var amounts struct{ Net, Tax json.Number }
	s.Bool(json.Unmarshal([]byte(`{"Net": 1234567890123456789, "Tax": 0.19}`), &amounts) == nil)
	net, err := amounts.Net.Int64()
	s.Text(fmt.Sprint(net, err))
	_, err = amounts.Tax.Int64()
	s.Text(err.Error())
	tax, err := amounts.Tax.Float64()
	s.Float(tax * float64(net))
}

// Locks uses what package sync has for pages.
func Locks(s *conform.State, b *web.Browser, e web.Event) {
	s.Int(shared.add("a", 1), shared.add("b", 2), shared.add("a", 3), len(shared.money))
	var mu sync.Mutex
	s.Bool(mu.TryLock(), mu.TryLock())
	mu.Unlock()
	pool := sync.Pool{New: func() any { return new(bytes.Buffer) }}
	buf := pool.Get().(*bytes.Buffer)
	buf.WriteString("from the pool")
	s.Text(buf.String())
}
