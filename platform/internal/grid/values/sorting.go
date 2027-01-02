package values

import (
	"cmp"
	"container/heap"
	lists "container/list"
	"container/ring"
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// Entry is something to sort. Entries with the same key can be told apart.
type Entry struct{ Key, At int }

// Entries is a sort.Interface.
type Entries []Entry

func (r Entries) Len() int           { return len(r) }
func (r Entries) Less(i, j int) bool { return r[i].Key < r[j].Key }
func (r Entries) Swap(i, j int)      { r[i], r[j] = r[j], r[i] }

// order makes n entries in one of the orders that sorting treats in a way of its own.
func order(roll func(int) int, n int) []Entry {
	l := make([]Entry, n)
	kind := roll(9)
	for i := range l {
		key := 0
		switch kind {
		case 0:
			key = roll(1 << 20)
		case 1:
			key = roll(4)
		case 2:
			key = i
		case 3:
			key = n - i
		case 4:
			key = min(i, n-i)
		case 5:
			key = i % 7
		case 6:
			key = 1
		case 7:
			if key = i; roll(20) == 0 {
				key = roll(n)
			}
		case 8:
			key = i ^ 5
		}
		l[i] = Entry{key, i}
	}
	return l
}

// Sorts sorts n entries in every way. Those with the same key have to end up in the same order
// as in Go, also where Go doesn't promise one, and Go compares as many of them.
func Sorts(s *State, seed, n int) {
	rows := order(Dice(seed), n)
	calls := 0
	note := func(l []Entry) {
		s.L(fmt.Sprint(l))
		s.I(calls)
		calls = 0
	}
	by := func(a, b Entry) int { calls++; return cmp.Compare(a.Key, b.Key) }
	for i, f := range []func(l []Entry){
		func(l []Entry) { slices.SortFunc(l, by) },
		func(l []Entry) { slices.SortStableFunc(l, by) },
		func(l []Entry) { sort.Slice(l, func(i, j int) bool { calls++; return l[i].Key < l[j].Key }) },
		func(l []Entry) { sort.SliceStable(l, func(i, j int) bool { calls++; return l[i].Key < l[j].Key }) },
		func(l []Entry) { sort.Sort(Entries(l)) },
		func(l []Entry) { sort.Stable(Entries(l)) },
		func(l []Entry) { sort.Sort(sort.Reverse(Entries(l))) },
		func(l []Entry) { sort.Stable(sort.Reverse(Entries(l))) },
		func(l []Entry) { copy(l, slices.SortedFunc(slices.Values(l), by)) },
		func(l []Entry) { copy(l, slices.SortedStableFunc(slices.Values(l), by)) },
	} {
		l := slices.Clone(rows)
		f(l)
		note(l)
		if i > 5 {
			continue
		}
		s.Show(sort.IsSorted(Entries(l)), slices.IsSortedFunc(l, by), sort.SliceIsSorted(l, func(i, j int) bool { return l[i].Key < l[j].Key }))
		if n > 0 {
			s.Show(slices.BinarySearchFunc(l, l[n/2].Key, func(r Entry, key int) int { calls++; return cmp.Compare(r.Key, key) }))
			s.Show(slices.MaxFunc(rows, by).At, slices.MinFunc(rows, by).At)
		}
	}
	// What compares two in no order at all does no harm.
	roll := Dice(seed + 1)
	odd := slices.Clone(rows)
	slices.SortFunc(odd, func(a, b Entry) int { calls++; return roll(3) - 1 })
	note(odd)
	sort.Slice(odd, func(i, j int) bool { calls++; return roll(2) == 0 })
	note(odd)
	sort.SliceStable(odd, func(i, j int) bool { calls++; return roll(2) == 0 })
	note(odd)

	// Plain numbers.
	l := make([]int, n)
	for i, r := range rows {
		l[i] = r.Key - 3
	}
	m := slices.Clone(l)
	sort.Ints(m)
	s.L(fmt.Sprint(m, sort.IntsAreSorted(l), sort.IntsAreSorted(m)))
	m = slices.Clone(l)
	slices.Sort(m)
	s.L(fmt.Sprint(m, slices.IsSorted(l), slices.IsSorted(m)))
	x := sort.IntSlice(slices.Clone(l))
	x.Sort()
	s.L(fmt.Sprint(x, x.Search(2), sort.SearchInts(x, 5), slices.Sorted(slices.Values(l))))
	sort.Sort(sort.Reverse(x))
	s.L(fmt.Sprint(x))
	s.Show(sort.Search(n, func(i int) bool { s.I(i); return m[i] >= 2 }))
	s.Show(sort.Find(n, func(i int) int { s.I(i); return 2 - m[i] }))

	// This one also takes what isn't a slice.
	type word string
	text, table, asked := "", map[int]int{}, 0
	for i, r := range rows {
		text += string(rune('À' + r.Key))
		table[i/2] = r.Key
	}
	var few [3]int
	copy(few[:], l)
	for _, list := range []any{text, table, few, [0]int{}, word("ab"), m, ""} {
		s.Show(sort.SliceIsSorted(list, func(i, j int) bool { asked = asked*31 + i; return roll(9) == 0 }), asked)
	}
	s.B(sort.SliceIsSorted(text, func(i, j int) bool { return text[i] < text[j] }))
}

// Slowly sorts numbers that are decided while they are compared, so that sorting them takes
// as long as it can. Go changes to another way of sorting then.
func Slowly(s *State, n int) {
	keys, order := make([]int, n), make([]int, n)
	for i := range keys {
		keys[i], order[i] = n, i
	}
	next, last, calls := 0, 0, 0
	slices.SortFunc(order, func(a, b int) int {
		calls++
		if keys[a] == n && keys[b] == n {
			if a == last {
				keys[a] = next
			} else {
				keys[b] = next
			}
			next++
		}
		if keys[a] == n {
			last = a
		} else if keys[b] == n {
			last = b
		}
		return keys[a] - keys[b]
	})
	s.L(fmt.Sprint(order, keys))
	s.I(calls)
	r := make(Entries, n)
	for i := range r {
		r[i] = Entry{keys[i], i}
	}
	sort.Sort(r)
	s.L(fmt.Sprint(r))
	r = r[:0]
	for i := range keys {
		r = append(r, Entry{keys[i], i})
	}
	sort.Slice(r, func(i, j int) bool { return r[i].Key < r[j].Key })
	s.L(fmt.Sprint(r))
}

// Ordered sorts some of the values of a list, which can have several that are equal and not
// the same, such as 0 and -0, and some that are in no order, such as NaN.
func Ordered[T cmp.Ordered](s *State, roll func(int) int, from []T) {
	l := make([]T, roll(30))
	for i := range l {
		l[i] = from[roll(len(from))]
	}
	m := slices.Clone(l)
	slices.Sort(m)
	Of(s, m)
	s.Show(slices.IsSorted(l), slices.IsSorted(m))
	Of(s, slices.Sorted(slices.Values(l)))
	x := from[roll(len(from))]
	s.Show(slices.BinarySearch(m, x))
	s.Show(slices.Index(l, x), slices.Contains(m, x), slices.Equal(l, m), slices.Equal(m, slices.Clone(m)))
	Of(s, slices.Compact(m))
	s.Show(slices.Compare(l, m), slices.Compare(m, l))
	if len(l) > 0 || roll(9) == 0 {
		s.A(slices.Max(l))
		s.A(slices.Min(l))
	}
}

// Floats and Strings do the same with the functions of package sort.
func Floats(s *State, roll func(int) int) {
	l := make([]float64, roll(40))
	for i := range l {
		l[i] = Xfloat64[roll(len(Xfloat64))]
	}
	m := slices.Clone(l)
	sort.Float64s(m)
	Of(s, m)
	x := sort.Float64Slice(slices.Clone(l))
	x.Sort()
	Of(s, x)
	y := Xfloat64[roll(len(Xfloat64))]
	s.Show(sort.Float64sAreSorted(l), sort.Float64sAreSorted(m), x.Search(y), sort.SearchFloat64s(x, y))
	copy(x, l)
	sort.Stable(x)
	Of(s, x)
	if x.Len() > 1 {
		x.Swap(0, 1)
		s.Show(x.Less(0, 1), x.Less(1, 0))
	}
}

func Strings(s *State, roll func(int) int) {
	l := make([]string, roll(40))
	for i := range l {
		l[i] = Xstring[roll(len(Xstring))]
	}
	m := slices.Clone(l)
	sort.Strings(m)
	Of(s, m)
	x := sort.StringSlice(slices.Clone(l))
	x.Sort()
	y := Xstring[roll(len(Xstring))]
	s.Show(slices.Equal(x, m), sort.StringsAreSorted(l), sort.StringsAreSorted(m), x.Search(y), sort.SearchStrings(m, y))
	if x.Len() > 1 {
		x.Swap(0, 1)
		s.Show(x.Less(0, 1), x.Less(1, 0))
	}
	n := make(sort.IntSlice, 3)
	n[1] = roll(3) - 1
	n.Swap(0, 1)
	s.Show(n.Len(), n.Less(0, 1), n[0])
}

// Slices does things with a slice of any type. Elements come out of from, and same says
// which are equal.
func Slices[T any](s *State, roll func(int) int, from []T, same func(a, b T) bool) {
	pick := func(n int) []T {
		l := make([]T, n, n+roll(4))
		for i := range l {
			l[i] = from[roll(len(from))]
		}
		return l
	}
	l := pick(roll(7))
	for range 4 {
		i, j := roll(len(l)+1), roll(len(l)+1)
		if i > j {
			i, j = j, i
		}
		if roll(40) == 0 {
			j += 3 // too far
		}
		r := l
		switch roll(26) {
		case 0:
			r = slices.Insert(l, i, pick(roll(4))...)
		case 1:
			r = slices.Insert(l, i, l[min(i, len(l)):min(j, len(l))]...) // a part of the same list
		case 2:
			r = slices.Delete(l, i, j)
		case 3:
			r = slices.Replace(l, i, j, pick(roll(4))...)
		case 4:
			k := roll(len(l) + 1)
			r = slices.Replace(l, i, j, l[k:]...)
		case 5:
			slices.Reverse(l)
		case 6:
			r = slices.Clone(l)
			s.B(r == nil)
		case 7:
			r = append(slices.Grow(l, roll(9)), pick(1)...)
		case 8:
			r = append(slices.Clip(l), pick(1)...)
		case 9:
			r = slices.Concat(l, pick(roll(3)), nil, l)
		case 10:
			r = slices.Repeat(l, roll(4))
		case 11:
			for x := range slices.Chunk(l, 1+roll(3)) {
				Of(s, x)
				x = append(x, from[0]) // that doesn't reach the next part
			}
		case 12:
			r = slices.CompactFunc(l, same)
		case 13:
			x := from[roll(len(from))]
			r = slices.DeleteFunc(l, func(y T) bool { return same(x, y) })
		case 14:
			x := from[roll(len(from))]
			is := func(y T) bool { s.I(len(s.Notes)); return same(x, y) }
			s.Show(slices.IndexFunc(l, is), slices.ContainsFunc(l, is))
		case 15:
			s.Show(slices.EqualFunc(l, pick(roll(4)), same), slices.EqualFunc(l, l, same))
			s.Show(slices.CompareFunc(l, pick(roll(4)), func(a, b T) int {
				if same(a, b) {
					return 0
				}
				return roll(3) - 1
			}))
		case 16:
			for i, x := range slices.All(l) {
				s.I(i)
				s.A(x)
				if roll(5) == 0 {
					break
				}
			}
		case 17:
			for i, x := range slices.Backward(l) {
				s.I(i)
				s.A(x)
			}
		case 18:
			r = slices.Collect(slices.Values(l))
			s.B(r == nil)
		case 19:
			r = slices.AppendSeq(l, slices.Values(pick(roll(4))))
		case 20:
			r = append(l[:i], pick(1)...)
		case 21:
			if len(l) > 0 {
				l[roll(len(l))] = from[roll(len(from))]
			}
		case 22:
			if roll(9) == 0 {
				r = slices.Repeat(l, -1)
			}
		case 23:
			if roll(9) == 0 {
				r = slices.Grow(l, -1)
			}
		case 24:
			if roll(9) == 0 {
				_ = slices.Chunk(l, 0)
			}
		case 25:
			clear(l[i:min(j, len(l))])
		}
		Of(s, r)
		Of(s, l)
		l = r
	}
}

// Alike does what needs == with a slice.
func Alike[T comparable](s *State, roll func(int) int, from []T) {
	var l, m []T
	for range roll(9) {
		l = append(l, from[roll(len(from))])
	}
	for range roll(3) {
		m = append(m, from[roll(len(from))])
	}
	x := from[roll(len(from))]
	s.Show(slices.Index(l, x), slices.Contains(l, x), slices.Equal(l, m), slices.Equal(m, l[:min(len(l), len(m))]), slices.Equal(l, slices.Clone(l)))
	Of(s, slices.Compact(l))
	Of(s, l)
	s.A(cmp.Or(m...))
}

// Maps does things with maps. The order of their elements is different each time in Go, so
// this only looks at the whole.
func Maps[K, V comparable](s *State, roll func(int) int, keys []K, elems []V) {
	pick := func() map[K]V {
		if roll(9) == 0 {
			return nil
		}
		m := map[K]V{}
		for range roll(6) {
			m[keys[roll(len(keys))]] = elems[roll(len(elems))]
		}
		return m
	}
	note := func(m map[K]V) {
		s.Show(m == nil, len(m))
		for _, k := range keys {
			x, ok := m[k]
			s.B(ok)
			s.A(x)
		}
	}
	m, o := pick(), pick()
	same := func(a, b V) bool { return a == b }
	for range 3 {
		switch roll(9) {
		case 0:
			c := maps.Clone(m)
			note(c)
			if c != nil {
				c[keys[0]] = elems[0]
			}
		case 1:
			if m != nil || roll(5) == 0 {
				maps.Copy(m, o)
			}
		case 2:
			x := elems[roll(len(elems))]
			maps.DeleteFunc(m, func(_ K, y V) bool { return x == y })
		case 3:
			s.Show(maps.Equal(m, o), maps.Equal(m, maps.Clone(m)), maps.EqualFunc(m, o, same), maps.EqualFunc(o, o, same))
		case 4:
			if m != nil || roll(5) == 0 {
				maps.Insert(m, maps.All(o))
			}
		case 5:
			c := maps.Collect(maps.All(m))
			note(c)
		case 6:
			n := 0
			for k := range maps.Keys(m) {
				if _, ok := m[k]; ok {
					n++
				}
			}
			for x := range maps.Values(m) {
				if slices.Contains(elems, x) {
					n += 100
				}
			}
			s.I(n)
		case 7:
			m, o = o, m
		case 8:
			for k := range maps.All(m) {
				delete(m, k)
				break
			}
			s.I(len(m))
			m = pick()
		}
		note(m)
	}
}

// ListOf changes two lists of package container/list.
func ListOf(s *State, roll func(int) int) {
	both := []*lists.List{lists.New(), new(lists.List)}
	var all []*lists.Element // also those that have been removed
	for i := range 8 {
		l := both[roll(2)]
		var e, mark *lists.Element
		if len(all) > 0 {
			e, mark = all[roll(len(all))], all[roll(len(all))]
		}
		op := roll(16)
		if e == nil && op > 3 {
			op %= 4
		}
		switch op {
		case 0, 1, 2:
			all = append(all, l.PushBack(i))
		case 3:
			all = append(all, l.PushFront(i))
		case 4, 5:
			if e := l.InsertBefore(i, mark); e != nil { // nil if mark is in the other list
				all = append(all, e)
			}
		case 6:
			if e := l.InsertAfter(i, mark); e != nil {
				all = append(all, e)
			}
		case 7, 8:
			s.A(l.Remove(e))
		case 9:
			l.MoveToFront(e)
		case 10:
			l.MoveToBack(e)
		case 11:
			l.MoveBefore(e, mark)
		case 12:
			l.MoveAfter(e, mark)
		case 13:
			l.PushBackList(both[roll(2)])
		case 14:
			l.PushFrontList(both[roll(2)])
		case 15:
			if roll(4) == 0 {
				s.I(l.Init().Len())
			}
			if roll(20) == 0 {
				l.MoveToBack(nil)
			}
		}
		for _, l := range both {
			s.I(l.Len())
			for e := l.Front(); e != nil; e = e.Next() {
				s.A(e.Value)
			}
			for e := l.Back(); e != nil; e = e.Prev() {
				s.A(e.Value)
			}
		}
	}
}

// Rings does the same with package container/ring.
func Rings(s *State, roll func(int) int) {
	make := func(n, from int) *ring.Ring {
		r := ring.New(n)
		for i := range r.Len() {
			r.Value = from + i
			r = r.Next()
		}
		return r
	}
	a, b := make(roll(7)-1, 0), make(roll(5), 10)
	for range 4 {
		var r *ring.Ring
		switch roll(7) {
		case 0:
			r = a.Move(roll(12) - 6)
		case 1:
			r = a.Link(b)
		case 2:
			r = a.Unlink(roll(9) - 1)
		case 3:
			r = a.Next()
		case 4:
			r = a.Prev()
		case 5:
			r = a.Link(a.Move(roll(5)))
		case 6:
			r = new(ring.Ring) // a ring of its own
			r.Value = "x"
		}
		for _, r := range []*ring.Ring{a, b, r} {
			s.I(r.Len())
			r.Do(func(x any) { s.A(x) })
		}
		if r != nil && roll(2) == 0 {
			a = r
		}
	}
}

// Queue is a heap that knows where its entries are.
type Queue struct {
	Entries
	Where map[int]int
}

func (q Queue) Swap(i, j int) {
	q.Entries.Swap(i, j)
	q.Where[q.Entries[i].At], q.Where[q.Entries[j].At] = i, j
}

func (q *Queue) Push(x any) {
	r := x.(Entry)
	q.Where[r.At] = len(q.Entries)
	q.Entries = append(q.Entries, r)
}

func (q *Queue) Pop() any {
	n := len(q.Entries) - 1
	r := q.Entries[n]
	q.Entries = q.Entries[:n]
	delete(q.Where, r.At)
	return r
}

// Heaps changes a heap.
func Heaps(s *State, roll func(int) int) {
	q := &Queue{Entries: order(roll, roll(12)), Where: map[int]int{}}
	for i := range q.Entries {
		q.Where[i] = i
	}
	heap.Init(q)
	for i := range 6 {
		n := len(q.Entries)
		switch op := roll(6); {
		case op < 2:
			heap.Push(q, Entry{roll(20), 100 + i})
		case op == 2 && (n > 0 || roll(9) == 0):
			s.Show(heap.Pop(q))
		case op == 3 && n > 0:
			s.Show(heap.Remove(q, roll(n)))
		case op > 3 && n > 0:
			k := roll(n)
			q.Entries[k].Key = roll(20)
			heap.Fix(q, k)
		}
		s.T(fmt.Sprint(q.Entries, q.Where))
	}
}

// Locks uses what package sync has for a page, which has nobody to wait for.
func Locks(s *State, n int) {
	calls := 0
	count := func() { calls++; s.I(calls) }
	switch n {
	case 0:
		var m sync.Mutex
		s.B(m.TryLock())
		s.B(m.TryLock())
		m.Unlock()
		m.Lock()
		s.B(m.TryLock())
		m.Unlock()
		func(l sync.Locker) { l.Lock(); s.B(m.TryLock()); l.Unlock() }(&m)
	case 1:
		var m sync.RWMutex
		m.RLock()
		s.Show(m.TryRLock(), m.TryLock())
		m.RUnlock()
		s.B(m.TryLock())
		m.RUnlock()
		s.Show(m.TryLock(), m.TryRLock(), m.TryLock())
		m.Unlock()
		m.Lock()
		m.Unlock()
		l := m.RLocker()
		l.Lock()
		s.B(m.TryLock())
		l.Unlock()
		s.B(m.TryLock())
	case 2:
		var o sync.Once
		o.Do(count)
		o.Do(count)
		o.Do(nil)
		s.I(calls)
	case 3:
		f := sync.OnceFunc(count)
		s.I(calls)
		f()
		f()
	case 4:
		f := sync.OnceValue(func() []int { count(); return []int{calls} })
		f()[0]++
		s.Show(f())
	case 5:
		f := sync.OnceValues(func() (int, error) { count(); return calls, nil })
		s.Show(f())
		s.Show(f())
	case 6:
		var p sync.Pool
		s.A(p.Get())
		p.Put(1)
		s.A(p.Get())
		p.New = func() any { count(); return "new" }
		s.A(p.Get())
		for i := range 5 {
			p.Put(i)
		}
		p.Put(nil)
		for range 7 {
			s.A(p.Get())
		}
	case 7:
		var g sync.WaitGroup
		g.Wait()
		g.Add(3)
		g.Done()
		g.Add(-2)
		g.Wait()
		s.I(1)
		g.Done()
	case 8:
		var o sync.Once
		o.Do(nil)
	case 9:
		f := sync.OnceFunc(func() { panic("no") })
		f()
	}
}

// Synced does things by chance with a sync.Map. Range gives its entries in any order.
func Synced(s *State, roll func(int) int) {
	keys := []any{1, "1", 1.0, zero, -zero, math.NaN(), nil, Num(1), Pair{1, "a"}, [1]any{1}, true, []int{1}}
	things := []any{1, 2, "a", nil, Tag("a"), Pair{1, "a"}, []int{1}}
	var m sync.Map
	key := func() any { return keys[min(roll(len(keys)), roll(20))] } // seldom one that can't be a key
	thing := func() any { return things[min(roll(len(things)), roll(12))] }
	step := func() {
		defer func() {
			if e := recover(); e != nil {
				s.T(fmt.Sprint("panic ", e))
			}
		}()
		switch k, v := key(), thing(); roll(12) {
		case 0, 1:
			m.Store(k, v)
		case 2:
			s.Show(m.Load(k))
		case 3, 4:
			s.Show(m.LoadOrStore(k, v))
		case 5:
			s.Show(m.LoadAndDelete(k))
		case 6:
			m.Delete(k)
		case 7:
			s.Show(m.Swap(k, v))
		case 8:
			s.B(m.CompareAndSwap(k, thing(), v))
		case 9:
			s.B(m.CompareAndDelete(k, things[roll(6)])) // Go keeps a lock when the comparison panics
		case 10:
			if roll(4) == 0 {
				m.Clear()
			}
		case 11:
			// What is deleted meanwhile doesn't come any more, but Clear begins with a new tree.
			n, way := 0, roll(3)
			m.Range(func(k, v any) bool {
				if n++; n == 1 && way == 0 {
					m.Clear()
				} else if way == 1 && k == k {
					m.Store(k, 5) // each NaN would be a new entry
				}
				return way < 2 || n < 2
			})
			s.I(n)
		}
	}
	for range 14 {
		step()
	}
	var all []string
	for k, v := range m.Range {
		all = append(all, fmt.Sprintf("%#v %#v", k, v))
	}
	slices.Sort(all)
	s.T(strings.Join(all, "|"))
}

// guarded has all locks that package fmt can print.
type guarded struct {
	sync.Mutex
	rw   sync.RWMutex
	once sync.Once
	wait sync.WaitGroup
	n    atomic.Int64
	ok   atomic.Bool
}

// LocksPrinted prints locks after each of some steps.
func LocksPrinted(s *State, roll func(int) int) {
	g, readers := new(guarded), 0
	show := func() {
		s.T(fmt.Sprintf("%v", g))
		s.T(fmt.Sprintf("%+v", g))
		s.T(fmt.Sprintf("%#v", g))
	}
	show()
	for range 12 {
		safely(s, func() {
			switch roll(9) {
			case 0:
				if !g.TryLock() {
					g.Unlock()
				}
			case 1:
				if g.rw.TryRLock() {
					readers++
				}
			case 2:
				if readers > 0 {
					g.rw.RUnlock()
					readers--
				}
			case 3:
				if g.rw.TryLock() {
					show()
					g.rw.Unlock()
				}
			case 4:
				g.once.Do(func() {
					show()
					if roll(2) == 0 {
						panic("no")
					}
				})
			case 5:
				g.wait.Add(roll(1<<31) - 1<<20)
			case 6:
				g.wait.Done()
			case 7:
				g.n.Add(int64(roll(100)))
			case 8:
				g.ok.Store(roll(2) == 0)
			}
		})
		show()
	}
}
