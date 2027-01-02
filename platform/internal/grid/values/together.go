package values

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Here are programs with goroutines, as people write them. Each one returns what happened, in the
// order in which it happened. That is certain, because Go with one processor goes on with the
// goroutine that was started or woken last, and then with the others in their turn.

// A diary has a line for everything that happens.
type diary struct{ strings.Builder }

func (d *diary) add(list ...any) { d.WriteString(fmt.Sprintln(list...)) }

// Steady returns what f gives two times one after the other. When the computer lets a native
// program wait in the middle, Go goes on with another goroutine there, and the order changes.
func Steady(f func() string) string {
	for last := f(); ; {
		again := f()
		if again == last {
			return last
		}
		last = again
	}
}

// Settled lets all others go on until each of them has ended or waits.
func Settled() {
	for range 60 {
		runtime.Gosched()
	}
}

// others lets those go on first that wait for their turn. runtime.Gosched does so, too, but now
// and then Go goes on with who has called that before all others.
func others() {
	c := make(chan bool)
	go close(c)
	go func() {}() // this one comes next, and the one before goes to the end of the queue
	<-c
}

func PingPong(n int) string {
	var d diary
	ping, pong := make(chan int), make(chan int)
	go func() {
		defer close(pong)
		for x := range ping {
			d.add("ping", x)
			pong <- x * 2
		}
	}()
	for i := range n {
		ping <- i
		d.add("pong", <-pong)
	}
	close(ping)
	x, ok := <-pong
	d.add(x, ok)
	return d.String()
}

// Produce has some that send, and some that receive.
func Produce(room, senders, receivers int) string {
	var d diary
	c := make(chan string, room)
	var sent, received sync.WaitGroup
	for i := range senders {
		sent.Add(1)
		go func() {
			defer sent.Done()
			for k := range 4 {
				c <- fmt.Sprint(i, "-", k)
				d.add("sent", i, k, len(c), cap(c))
			}
		}()
	}
	for i := range receivers {
		received.Add(1)
		go func(name string) {
			defer received.Done()
			for x := range c {
				d.add(name, "got", x)
			}
			d.add(name, "ends")
		}(string(rune('a' + i)))
	}
	sent.Wait()
	d.add("all sent")
	close(c)
	received.Wait()
	return d.String()
}

type job struct{ id, size int }

type result struct {
	job
	worker int
	sum    int
}

// Pool has workers that do jobs.
func Pool(workers, jobs int) string {
	var d diary
	todo, done := make(chan job, jobs), make(chan result, jobs)
	worker := func(id int, todo <-chan job, done chan<- result) {
		for j := range todo {
			sum := 0
			for i := range j.size {
				sum += i
			}
			done <- result{j, id, sum}
		}
	}
	for id := range workers {
		go worker(id, todo, done)
	}
	for i := range jobs {
		todo <- job{i, i * 10}
	}
	close(todo)
	for range jobs {
		r := <-done
		d.add(r.id, r.worker, r.sum, r)
	}
	return d.String()
}

func generate(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			out <- i
		}
	}()
	return out
}

func each[T, U any](in <-chan T, f func(T) U) <-chan U {
	out := make(chan U)
	go func() {
		defer close(out)
		for x := range in {
			out <- f(x)
		}
	}()
	return out
}

func only[C ~<-chan T, T any](in C, f func(T) bool) C {
	out := make(chan T, 1)
	go func() {
		defer close(out)
		for x := range in {
			if f(x) {
				out <- x
			}
		}
	}()
	return C(out)
}

func merge[T any](in ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, c := range in {
		wg.Go(func() {
			for x := range c {
				out <- x
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// Pipeline hands numbers from one channel to the next one.
func Pipeline(n, stages, ways int) string {
	var d diary
	var ends []<-chan string
	for way := range ways {
		c := generate(n)
		for i := range stages {
			c = each(c, func(x int) int { return x*(i+2) + way })
		}
		c = only(c, func(x int) bool { return x%3 != 0 })
		ends = append(ends, each(c, func(x int) string { return fmt.Sprintf("%d:%03d", way, x) }))
	}
	for s := range merge(ends...) {
		d.add(s)
	}
	return d.String()
}

// Primes is the best known program with channels.
func Primes(n int) string {
	var d diary
	c := make(chan int)
	go func(c chan<- int) {
		for i := 2; ; i++ {
			c <- i
		}
	}(c)
	for range n {
		prime := <-c
		d.add(prime)
		next := make(chan int)
		go func(in <-chan int, out chan<- int) {
			for {
				if i := <-in; i%prime != 0 {
					out <- i
				}
			}
		}(c, next)
		c = next
	}
	return d.String()
}

type account struct {
	sync.Mutex
	total int
	log   *diary
}

func (a *account) pay(name string, n int, wait chan bool) {
	a.Lock()
	defer a.Unlock()
	before := a.total
	if wait != nil {
		<-wait
	}
	a.total = before + n
	a.log.add(name, a.total)
}

// Accounts has a lock that is held while its owner waits for somebody.
func Accounts(people, slow int) string {
	var d diary
	a := account{log: &d}
	var wg sync.WaitGroup
	wait := make(chan bool)
	for i := range people {
		wg.Add(1)
		var c chan bool
		if i == slow {
			c = wait
		}
		pay := a.pay
		go func() { defer wg.Done(); pay(fmt.Sprint("person ", i), i+1, c) }()
	}
	go func() {
		for a.TryLock() {
			d.add("nobody has the lock")
			a.Unlock()
			others()
			if slow >= people {
				break
			}
		}
		d.add("go on")
		if slow < people {
			wait <- true
		}
	}()
	wg.Wait()
	d.add(a.total)
	return d.String()
}

// ReadOrWrite has some that read together, and some that write alone.
func ReadOrWrite(readers, writers, first int) string {
	var d diary
	var mu sync.RWMutex
	value, inside := 0, 0
	var wg sync.WaitGroup
	step := make(chan bool)
	write := func(name int) {
		defer wg.Done()
		mu.Lock()
		defer mu.Unlock()
		value++
		d.add("writer", name, value, inside)
		<-step
	}
	read := func(name int) {
		defer wg.Done()
		mu.RLock()
		inside++
		d.add("reader", name, value, inside, mu.TryLock())
		<-step
		inside--
		mu.RUnlock()
	}
	for i := range max(readers, writers) {
		if first == 0 && i < readers {
			wg.Add(1)
			go read(i)
		}
		if i < writers {
			wg.Add(1)
			go write(i)
		}
		if first > 0 && i < readers {
			wg.Add(1)
			go read(i)
		}
	}
	for i := range readers + writers {
		d.add("step", i)
		step <- true
	}
	wg.Wait()
	d.add(mu.TryRLock(), mu.TryLock())
	mu.RUnlock()
	l := mu.RLocker()
	l.Lock()
	l.Unlock()
	d.add(mu.TryLock())
	return d.String()
}

// A queue waits with sync.Cond when it is full or empty.
type queue[T any] struct {
	mu          sync.Mutex
	full, empty *sync.Cond
	list        []T
	room        int
	closed      bool
}

func newQueue[T any](room int) *queue[T] {
	q := &queue[T]{room: room}
	q.full, q.empty = sync.NewCond(&q.mu), sync.NewCond(&q.mu)
	return q
}

func (q *queue[T]) put(x T) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.list) == q.room && !q.closed {
		q.full.Wait()
	}
	if q.closed {
		return false
	}
	q.list = append(q.list, x)
	q.empty.Signal()
	return true
}

func (q *queue[T]) take() (x T, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.list) == 0 && !q.closed {
		q.empty.Wait()
	}
	if len(q.list) == 0 {
		return x, false
	}
	x, q.list = q.list[0], q.list[1:]
	q.full.Signal()
	return x, true
}

func (q *queue[T]) close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.empty.Broadcast()
	q.full.Broadcast()
}

func WaitingLine(room, senders, receivers int) string {
	var d diary
	q := newQueue[string](room + 1)
	var wg, all sync.WaitGroup
	for i := range senders {
		wg.Go(func() {
			for k := range 5 {
				d.add("put", i, k, q.put(fmt.Sprint(i, k)))
			}
		})
	}
	for i := range receivers {
		all.Go(func() {
			for {
				x, ok := q.take()
				if d.add("take", i, x, ok); !ok {
					return
				}
			}
		})
	}
	wg.Wait()
	q.close()
	all.Wait()
	d.add(q.put("late"))
	return d.String()
}

// OnlyOnce has several that want what only one of them does.
func OnlyOnce(n, how int) string {
	var d diary
	var once sync.Once
	go_ := make(chan bool)
	value := sync.OnceValue(func() int { d.add("worked out"); <-go_; return 42 })
	both := sync.OnceValues(func() (string, error) { <-go_; return "text", errors.New("no") })
	bad := sync.OnceFunc(func() { <-go_; panic("bad") })
	for i := range n {
		go func() {
			defer func() {
				if e := recover(); e != nil {
					d.add(i, "panic", e)
				}
			}()
			switch how {
			case 0:
				once.Do(func() { d.add(i, "does it"); <-go_ })
				d.add(i, "goes on")
			case 1:
				d.add(i, value())
			case 2:
				s, err := both()
				d.add(i, s, err)
			case 3:
				bad()
			case 4:
				defer d.add(i, "ends")
				once.Do(func() { d.add(i, "leaves"); <-go_; runtime.Goexit() })
				d.add(i, "after that")
			case 5:
				once.Do(func() { <-go_; panic(i) })
				d.add(i, "after that")
			}
		}()
	}
	go_ <- true
	d.add("told")
	Settled()
	return d.String()
}

// Philosophers takes two locks each time, always the smaller one first.
func Philosophers(n, rounds int) string {
	var d diary
	forks := make([]sync.Mutex, n)
	var wg sync.WaitGroup
	bell := make(chan int)
	go func() {
		for i := range bell {
			d.add("the waiter comes to", i)
		}
	}()
	for i := range n {
		wg.Go(func() {
			a, b := &forks[min(i, (i+1)%n)], &forks[max(i, (i+1)%n)]
			for k := range rounds {
				a.Lock()
				others()
				b.Lock()
				d.add(i, "eats", k)
				bell <- i
				b.Unlock()
				a.Unlock()
			}
		})
	}
	wg.Wait()
	return d.String()
}

type request struct {
	key   string
	value int
	reply chan int
}

// Server has one goroutine that owns a map, and others that ask it.
func Server(clients int) string {
	var d diary
	reads, writes, quit := make(chan request), make(chan request), make(chan struct{})
	go func() {
		state := map[string]int{}
		for {
			select {
			case r := <-reads:
				r.reply <- state[r.key]
			case w := <-writes:
				state[w.key] += w.value
				w.reply <- state[w.key]
			case <-quit:
				d.add("the server ends", len(state))
				return
			}
		}
	}()
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() {
			key := string(rune('a' + i%2))
			reply := make(chan int)
			for k := range 3 {
				writes <- request{key, i + k, reply}
				d.add(i, "wrote", <-reply)
				reads <- request{key: key, reply: reply}
				d.add(i, "read", <-reply)
			}
		})
	}
	wg.Wait()
	close(quit)
	Settled()
	return d.String()
}

// Start closes a channel that all wait for.
func Start(n, how int) string {
	var d diary
	start := make(chan struct{})
	for i := range n {
		switch how {
		case 0:
			go func() { <-start; d.add(i, "runs") }()
		case 1:
			go func() {
				select {
				case <-start:
					d.add(i, "runs")
				case <-make(chan int):
				}
			}()
		case 2:
			go func() {
				for range start {
				}
				_, ok := <-start
				d.add(i, "runs", ok)
			}()
		}
	}
	Settled()
	d.add("start")
	close(start)
	Settled()
	return d.String()
}

// Barrier lets nobody go on before all have come.
func Barrier(n, rounds int) string {
	var d diary
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	here, round := 0, 0
	arrive := func() {
		mu.Lock()
		defer mu.Unlock()
		here++
		if here == n {
			here, round = 0, round+1
			cond.Broadcast()
			return
		}
		for mine := round; mine == round; {
			cond.Wait()
		}
	}
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			for k := range rounds {
				d.add(i, "comes", k)
				arrive()
				d.add(i, "goes", k)
			}
		})
	}
	wg.Wait()
	return d.String()
}

// Async starts something and gives a function that waits for it.
func Async[T any](f func() (T, error)) func() (T, error) {
	var x T
	var err error
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if e := recover(); e != nil {
				err = fmt.Errorf("failed: %v", e)
			}
		}()
		x, err = f()
	}()
	return func() (T, error) { <-done; return x, err }
}

func Awaited(n int) string {
	var d diary
	var list []func() (Pair, error)
	for i := range n {
		list = append(list, Async(func() (Pair, error) {
			d.add("works", i)
			switch i % 3 {
			case 1:
				return Pair{}, fmt.Errorf("no %d", i)
			case 2:
				panic(i)
			}
			return Pair{i, "x"}, nil
		}))
	}
	for i, wait := range slices.Backward(list) {
		x, err := wait()
		d.add(i, x, err)
	}
	return d.String()
}

// Canceled has workers that end when their context does.
func Canceled(workers, how int) string {
	var d diary
	root, stop := context.WithCancelCause(context.WithValue(context.Background(), Num(1), "root"))
	defer stop(nil)
	middle, stopMiddle := context.WithCancel(root)
	out := make(chan string)
	var wg sync.WaitGroup
	for i := range workers {
		ctx := root
		if i%2 == 1 {
			ctx = middle
		}
		wg.Go(func() {
			for k := 0; ; k++ {
				select {
				case <-ctx.Done():
					d.add(i, "ends", ctx.Err(), context.Cause(ctx), ctx.Value(Num(1)), ctx.Value(1))
					return
				case out <- fmt.Sprint(i, " ", k):
				}
			}
		})
	}
	after := context.AfterFunc(middle, func() { d.add("after the middle", root.Err()) })
	for range 5 {
		d.add(<-out)
	}
	switch how {
	case 0:
		stop(errors.New("enough"))
	case 1:
		stopMiddle()
		Settled()
		stop(nil)
	case 2:
		d.add(after(), after())
		stop(errors.New("other"))
		stop(errors.New("too late"))
	}
	wg.Wait()
	Settled()
	d.add(root, middle, root.Err() == middle.Err(), context.WithoutCancel(middle).Err())
	stopMiddle()
	return d.String()
}

// FirstError stops all others when one fails.
func FirstError(n, bad int) string {
	var d diary
	ctx, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	var wg sync.WaitGroup
	rooms := make(chan struct{}, 2)
	for i := range n {
		wg.Go(func() {
			if ctx.Err() != nil { // else Go might take a room although it's too late
				d.add(i, "didn't even try")
				return
			}
			select {
			case rooms <- struct{}{}:
				defer func() { <-rooms }()
			case <-ctx.Done():
				d.add(i, "never began")
				return
			}
			if ctx.Err() != nil {
				d.add(i, "came too late")
				return
			}
			d.add(i, "works")
			others()
			if i == bad {
				stop(fmt.Errorf("%d failed", i))
			}
		})
	}
	wg.Wait()
	d.add(context.Cause(ctx))
	return d.String()
}

type slowly struct {
	r io.Reader
	n int
}

func (s slowly) Read(b []byte) (int, error) {
	others()
	return s.r.Read(b[:min(len(b), s.n)])
}

// Piped has one that writes while another one reads.
func Piped(room, how int) string {
	var d diary
	r, w := io.Pipe()
	go func() {
		switch how {
		case 0:
			for i := range 4 {
				n, err := fmt.Fprintf(w, "line %d\n", i)
				d.add("wrote", n, err)
			}
			w.Close()
		case 1:
			e := json.NewEncoder(w)
			for i := range 3 {
				d.add("wrote", e.Encode(map[string]int{"a": i}))
			}
			w.CloseWithError(errors.New("broken"))
		case 2:
			n, err := io.Copy(w, strings.NewReader("some words that are longer than the room"))
			d.add("wrote", n, err)
			w.Close()
		}
	}()
	switch how {
	case 0:
		b := make([]byte, room+1)
		for {
			n, err := r.Read(b)
			d.add(string(b[:n]), err)
			if err != nil {
				break
			}
		}
	case 1:
		j := json.NewDecoder(slowly{r, room + 1})
		for {
			var m map[string]int
			err := j.Decode(&m)
			d.add(m, err)
			if err != nil {
				break
			}
		}
	case 2:
		b, err := io.ReadAll(io.LimitReader(slowly{r, room + 1}, 20))
		d.add(string(b), err, r.CloseWithError(errors.New("no more")))
	}
	Settled()
	return d.String()
}

func count(d *diary, name string, from, by int) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		defer d.add(name, "ends")
		for i := from; yield(name, i); i += by {
			others()
		}
	}
}

// Pulled goes through two sequences at the same time.
func Pulled(a, b, n int) string {
	var d diary
	nextA, stopA := iter.Pull2(count(&d, "a", a, 3))
	nextB, stopB := iter.Pull2(count(&d, "b", b, 2))
	defer stopB()
	nameA, x, okA := nextA()
	nameB, y, okB := nextB()
	for range n {
		if x <= y {
			d.add(nameA, x, okA)
			nameA, x, okA = nextA()
		} else {
			d.add(nameB, y, okB)
			nameB, y, okB = nextB()
		}
	}
	stopA()
	d.add(nextA())
	next, stop := iter.Pull(maps.Keys(map[int]bool{n: true}))
	d.add(next())
	d.add(next())
	stop()
	return d.String()
}

func sortTogether(l []int, d *diary) []int {
	if len(l) < 2 {
		return l
	}
	a, b := make(chan []int), make(chan []int)
	go func() { a <- sortTogether(l[:len(l)/2], d) }()
	go func() { b <- sortTogether(l[len(l)/2:], d) }()
	x, y := <-a, <-b
	out := make([]int, 0, len(l))
	for len(x) > 0 || len(y) > 0 {
		if len(y) == 0 || len(x) > 0 && x[0] <= y[0] {
			out, x = append(out, x[0]), x[1:]
		} else {
			out, y = append(out, y[0]), y[1:]
		}
	}
	d.add(out)
	return out
}

func SortTogether(seed int) string {
	var d diary
	roll := Dice(seed)
	l := make([]int, roll(12))
	for i := range l {
		l[i] = roll(50)
	}
	d.add(slices.IsSorted(sortTogether(l, &d)))
	return d.String()
}

// Falls has goroutines that panic, or end early.
func Falls(how int) string {
	var d diary
	c := make(chan any)
	var mu sync.Mutex
	go func() {
		defer func() { c <- recover() }()
		defer d.add("deferred", how)
		mu.Lock()
		defer mu.Unlock()
		switch how {
		case 0:
			panic("text")
		case 1:
			runtime.Goexit()
		case 2:
			twice := make(chan int)
			close(twice)
			close(twice)
		case 3:
			var none *Pair
			none.X = 1
		case 4:
			defer panic("second")
			panic("first")
		case 5:
			defer func() { d.add("inner", recover()) }()
			panic(errors.New("caught"))
		case 6:
			defer runtime.Goexit()
			panic("lost")
		case 7:
			var none chan int
			close(none)
		case 8:
			(&sync.WaitGroup{}).Done()
		case 9:
			defer func() { defer d.add("last"); recover(); runtime.Goexit() }()
			panic("lost, too")
		}
		d.add("the end")
	}()
	defer func() {
		if e := recover(); e != nil {
			d.add("outside", e)
		}
	}()
	x, ok := <-c
	d.add(x, ok)
	d.add(mu.TryLock())
	return d.String()
}

// Limited lets only some work at the same time.
func Limited(n, limit int) string {
	var d diary
	rooms := make(chan struct{}, limit)
	var now, most atomic.Int32
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		rooms <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-rooms }()
			if k := now.Add(1); k > most.Load() {
				most.Store(k)
			}
			d.add("begins", i)
			others()
			d.add("ends", i)
			now.Add(-1)
		}()
	}
	wg.Wait()
	d.add(most.Load() <= int32(limit), now.Load())
	return d.String()
}

// Shared has a map and numbers that all change.
func Shared(n int) string {
	var d diary
	var m sync.Map
	var hits atomic.Int64
	var swaps atomic.Value
	pool := sync.Pool{New: func() any { d.add("a new one"); return new(int) }}
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			for k := range 3 {
				_, loaded := m.LoadOrStore(k, i)
				hits.Add(int64(i + k))
				p := pool.Get().(*int)
				*p++
				d.add(i, k, loaded, *p > 0)
				others()
				pool.Put(p)
				swaps.Store(i)
			}
		})
	}
	wg.Wait()
	for k := range 3 {
		d.add(m.Load(k))
	}
	d.add(hits.Load(), swaps.Load())
	return strings.ReplaceAll(d.String(), "a new one\n", "") // Go keeps no promise about these
}

type bus struct {
	mu     sync.RWMutex
	people map[string][]chan string
}

func (b *bus) listen(topic string, room int) <-chan string {
	b.mu.Lock()
	defer b.mu.Unlock()
	c := make(chan string, room)
	b.people[topic] = append(b.people[topic], c)
	return c
}

func (b *bus) tell(topic, news string) (missed int) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, c := range b.people[topic] {
		select {
		case c <- news:
		default:
			missed++
		}
	}
	return missed
}

// News tells everybody what they want to hear, and doesn't wait for anybody.
func News(people, room int) string {
	var d diary
	b := bus{people: map[string][]chan string{}}
	var wg sync.WaitGroup
	for i := range people {
		c := b.listen([]string{"go", "js"}[i%2], room)
		wg.Go(func() {
			for news := range c {
				d.add(i, "hears", news)
			}
		})
	}
	for i := range 5 {
		d.add("missed", b.tell("go", fmt.Sprint("go ", i)), b.tell("js", fmt.Sprint("js ", i)))
		if i == 2 {
			others()
		}
	}
	for _, topic := range []string{"js", "go"} {
		for _, c := range b.people[topic] {
			close(c)
		}
	}
	wg.Wait()
	return d.String()
}

// BothClosed reads two channels until both are closed. A nil channel never comes.
func BothClosed(n, m int) string {
	var d diary
	a, b := generate(n), generate(m)
	sum := 0
	for a != nil || b != nil {
		select {
		case x, ok := <-a:
			if !ok {
				a = nil
				break
			}
			sum += x
		case x, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			sum += 10 * x
		}
	}
	d.add(sum)
	return d.String()
}

type robot struct {
	d    *diary
	name string
}

func (r robot) say(x any)        { r.d.add(r.name, "says", x) }
func (r *robot) rename(s string) { r.name = s }

// Started has every kind of call behind go.
func Started(how int) string {
	var d diary
	r := robot{&d, "Rob"}
	c := make(chan int, 3)
	m := map[int]int{1: 1}
	l := []int{1, 2, 3}
	var sayer interface{ say(any) } = r
	n := 5
	switch how {
	case 0:
		go r.say(1)
		r.name = "Bob"
	case 1:
		go sayer.say(n)
		n = 6
	case 2:
		go robot.say(r, "a")
		go (*robot).rename(&r, "Tim")
	case 3:
		go close(c)
	case 4:
		go delete(m, 1)
	case 5:
		go copy(l, l[1:])
	case 6:
		say := r.say
		r.name = "Bob"
		go say(l)
		l[0] = 9
	case 7:
		go func(a, b int) { d.add(a, b, n) }(n, n+1)
		n = 7
	case 8:
		go d.add(append(l, 4))
	case 9:
		go panicked(&d)
	case 10:
		go clear(m)
	case 11:
		go func() { go func() { go d.add("inside") }(); d.add("outside") }()
	case 12:
		go fmt.Fprintln(&d, "written", n)
	}
	d.add("goes on")
	Settled()
	d.add(r.name, len(m), l, n)
	select {
	case _, ok := <-c:
		d.add("closed", !ok)
	default:
	}
	return d.String()
}

func panicked(d *diary) {
	defer func() { d.add("caught", recover()) }()
	panic("oh")
}

// Directions hands channels on in every form.
func Directions(n int) string {
	var d diary
	both := make(chan int, 4)
	var in chan<- int = both
	var out <-chan int = both
	type pipe chan int
	named := pipe(both)
	chans := map[<-chan int]string{out: "out"}
	in <- n
	named <- n + 1
	d.add(<-out, <-named, chans[both], (<-chan int)(named) == out, any(in) == any(both), any(both) == any(both))
	d.add(fmt.Sprintf("%T %T %T %T", in, out, named, make(chan (<-chan int))))
	nested := make(chan chan int, 1)
	nested <- both
	c := <-nested
	c <- 7
	d.add(<-both, len(c), cap(c), c == both)
	array := [2]chan int{both, nil}
	copied := array
	d.add(copied == array, array[1] == nil, copied[0] == both)
	return d.String()
}

// The clock is only certain in what comes after what. A busy computer can be late for everything,
// and then several timers go off together.

// SleepOrder has some that sleep for different times.
func SleepOrder(n int) string {
	var d diary
	var wg sync.WaitGroup
	begin := time.Now()
	woken := make([]bool, n)
	for i := range n {
		wg.Go(func() {
			long := time.Duration(n-i) * time.Millisecond
			time.Sleep(long)
			woken[i] = time.Since(begin) >= long
		})
	}
	time.Sleep(-1)
	d.add(woken)
	wg.Wait()
	d.add(woken)
	return d.String()
}

// SleepTicks counts ticks until somebody says that it's enough.
func SleepTicks(n int) string {
	var d diary
	t := time.NewTicker(2 * time.Millisecond)
	defer t.Stop()
	done := make(chan bool)
	go func() {
		for range n {
			<-t.C
			d.add("tick", len(t.C), cap(t.C))
		}
		t.Reset(time.Millisecond)
		<-t.C
		close(done)
	}()
	<-done
	t.Stop()
	select {
	case <-t.C:
		d.add("after the end")
	default:
		d.add("nothing")
	}
	n = 0
	last := time.Now()
	for now := range time.Tick(time.Millisecond) {
		d.add(now.After(last))
		last = now
		if n++; n == 3 {
			break
		}
	}
	return d.String()
}

// SleepTimeout waits for something that comes in time or not.
func SleepTimeout(how int) string {
	var d diary
	answer, wait := make(chan string, 1), make(chan bool)
	go func() {
		if how%2 == 1 {
			<-wait
		}
		time.Sleep(time.Millisecond)
		answer <- "the answer"
	}()
	limit := time.Hour
	if how%2 == 1 {
		limit = 3 * time.Millisecond
	}
	var late <-chan time.Time
	var t *time.Timer
	if how < 2 {
		late = time.After(limit)
	} else {
		t = time.NewTimer(limit)
		late = t.C
	}
	select {
	case s := <-answer:
		d.add(s)
	case <-late:
		d.add("too late")
		close(wait)
	}
	if t != nil {
		d.add(t.Stop(), t.Stop(), t.Reset(time.Millisecond))
		<-t.C
		d.add(t.Reset(time.Hour), t.Stop(), t.Reset(0))
		<-t.C
	}
	return d.String()
}

// SleepLater has functions that run later, and some that are stopped before that.
func SleepLater(n int) string {
	var d diary
	ran := make([]int, n)
	done := make(chan int)
	var timers []*time.Timer
	for i := range n {
		long := time.Duration(i) * time.Millisecond
		if i%3 == 1 {
			long = time.Hour
		}
		timers = append(timers, time.AfterFunc(long, func() {
			ran[i]++
			done <- i
		}))
	}
	for i, t := range timers {
		if i%3 == 1 {
			d.add("stopped", i, t.Stop(), t.Stop())
		} else {
			<-done
		}
	}
	d.add(ran)
	for i, t := range timers {
		if i%3 < 2 {
			d.add(t.Stop(), t.Reset(time.Millisecond), <-done, t.Stop())
		}
	}
	d.add(ran)
	return d.String()
}

// SleepUntil has contexts with a time limit.
func SleepUntil(how int) string {
	var d diary
	begin, limit := time.Now(), 3*time.Millisecond
	if how == 1 {
		limit = time.Hour
	}
	short, stop := context.WithTimeoutCause(context.Background(), limit, errors.New("slow"))
	defer stop()
	long, stopLong := context.WithDeadline(short, begin.Add(2*time.Hour))
	defer stopLong()
	when, ok := long.Deadline()
	d.add(when.Sub(begin) <= 90*time.Minute, ok)
	switch how {
	case 0:
		<-long.Done()
	case 1:
		stopLong()
		d.add(short.Err())
		stop()
	case 2:
		for long.Err() == nil {
			time.Sleep(time.Millisecond)
		}
	case 3:
		c := make(chan int)
		context.AfterFunc(short, func() { c <- 1 })
		<-c
	case 4:
		select {
		case <-long.Done():
		case <-time.After(time.Hour):
		}
	}
	<-short.Done()
	d.add(short.Err(), context.Cause(short), time.Since(begin) >= 3*time.Millisecond || how == 1)
	d.add(long.Err(), context.Cause(long), errors.Is(long.Err(), context.DeadlineExceeded))
	past, stopPast := context.WithDeadline(short, begin)
	d.add(past.Err(), context.Cause(past))
	stopPast()
	return d.String()
}

// SleepCalm calls a function only when nobody has asked for a while, as a page does while
// somebody types.
func SleepCalm(n int) string {
	var d diary
	var mu sync.Mutex
	var t *time.Timer
	asked := make(chan int, 100)
	ask := func(x int) {
		mu.Lock()
		defer mu.Unlock()
		if t != nil {
			t.Stop()
		}
		t = time.AfterFunc(5*time.Millisecond, func() { asked <- x })
	}
	for i := range n + 1 {
		ask(i)
	}
	last := -1
	for last != n {
		x := <-asked
		if x <= last {
			d.add("not in order")
		}
		last = x
	}
	ask(100)
	d.add(last, <-asked, len(asked))
	return d.String()
}

// Crowd lets some goroutines do things by chance with the same channels and locks. What each of
// them does stands before they begin.
func Crowd(seed int) string {
	var d diary
	roll := Dice(seed)
	chans := make([]chan int, 1+roll(3))
	for i := range chans {
		if roll(12) > 0 {
			chans[i] = make(chan int, max(0, roll(5)-2))
		}
	}
	never, nowhere := make(chan int), make(chan int) // nobody sends to the first one, or takes from the other
	var mu sync.Mutex
	var rw sync.RWMutex
	var wg sync.WaitGroup
	var once sync.Once
	cond := sync.NewCond(&mu)
	var person func(name string, depth int) func()

	var step func(name string, depth int) func()
	step = func(name string, depth int) func() {
		c, x := chans[roll(len(chans))], roll(100)
		kind := roll(32)
		inner := func() {}
		if depth > 0 && kind > 11 {
			inner = step(name, depth-1)
		}
		switch kind {
		case 3:
			return func() { close(c); d.add(name, "closed") }
		case 4:
			return func() {
				select {
				case c <- x:
					d.add(name, "could send", x)
				default:
					d.add(name, "couldn't send")
				}
			}
		case 5:
			return func() {
				select {
				case x, ok := <-c:
					d.add(name, "had", x, ok)
				default:
					d.add(name, "had nothing")
				}
			}
		case 6, 7:
			return func() {
				select {
				case <-never:
				case y := <-c:
					d.add(name, "picked", y)
				case y := <-c:
					d.add(name, "picked", y)
				}
			}
		case 8, 9:
			return func() {
				select {
				case c <- x:
				case nowhere <- x:
				case c <- x:
				}
				d.add(name, "offered", x)
			}
		case 10:
			return func() {
				for y := range c {
					d.add(name, "took", y)
				}
			}
		case 11:
			return func() { d.add(name, len(c), cap(c)) }
		case 12, 13, 14:
			return func() {
				mu.Lock()
				defer mu.Unlock()
				d.add(name, "has the lock")
				inner()
			}
		case 15:
			return func() {
				if mu.TryLock() {
					d.add(name, "got the lock")
					inner()
					mu.Unlock()
				}
			}
		case 16, 17:
			return func() {
				rw.RLock()
				d.add(name, "reads")
				inner()
				rw.RUnlock()
			}
		case 18, 19:
			return func() {
				rw.Lock()
				d.add(name, "writes")
				inner()
				rw.Unlock()
			}
		case 20:
			return func() {
				if rw.TryRLock() {
					d.add(name, "could read")
					inner()
					rw.RUnlock()
				} else if rw.TryLock() {
					rw.Unlock()
				}
			}
		case 21:
			return func() {
				mu.Lock()
				cond.Wait()
				d.add(name, "was told")
				mu.Unlock()
				inner()
			}
		case 22:
			return func() { d.add(name, "tells one"); cond.Signal() }
		case 23:
			return func() { d.add(name, "tells all"); cond.Broadcast() }
		case 24:
			return func() { once.Do(func() { d.add(name, "does it once"); inner() }); d.add(name, "did it") }
		case 25, 26:
			if depth > 0 {
				other := person(name+"'", depth-1)
				return func() { go other(); d.add(name, "started one") }
			}
			return func() { d.add(name, "is alone") }
		case 27:
			return func() {
				wg.Go(func() {
					defer func() { d.add(name, "helper ends", recover()) }() // a panic would end the program
					d.add(name, "has a helper")
					inner()
				})
			}
		case 28:
			return func() { wg.Wait(); d.add(name, "waited") }
		case 29:
			last := step(name, 0)
			return func() {
				next, stop := iter.Pull(func(yield func(int) bool) {
					inner()
					if yield(x) {
						last()
						yield(x + 1)
					}
				})
				d.add(next())
				if x%3 > 0 {
					d.add(next())
				}
				stop()
				d.add(next())
			}
		case 30:
			return func() {
				defer inner()
				d.add(name, "falls")
				panic(x)
			}
		case 31:
			return func() {
				defer inner()
				d.add(name, "leaves")
				runtime.Goexit()
			}
		}
		if x%2 == 0 {
			return func() { c <- x; d.add(name, "sent", x) }
		}
		return func() { y, ok := <-c; d.add(name, "got", y, ok) }
	}
	person = func(name string, depth int) func() {
		var steps []func()
		for range 1 + roll(6) {
			steps = append(steps, step(name, depth))
		}
		return func() {
			defer func() { d.add(name, "ends", recover()) }()
			for _, step := range steps {
				step()
			}
		}
	}
	for i := range 2 + roll(4) {
		go person(string(rune('A'+i)), 2)()
	}
	Settled()
	return d.String()
}
