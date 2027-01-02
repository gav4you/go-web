//go:build goweb

package runtime

// Gosched lets all others go on first, and Goexit ends the goroutine. See ../../turns.go.
func Gosched()
func Goexit()

// NumGoroutine counts those of the page.
func NumGoroutine() int

// A page has one processor for its goroutines, as Go's own WebAssembly does.
func GOMAXPROCS(n int) int { return 1 }
func NumCPU() int          { return 1 }

// The browser collects what nobody needs any more, whenever it likes. In Go, others go on while GC
// does that.
func GC() {
	if waits() {
		Gosched()
	}
}
func KeepAlive(x any) {}

// waits reports whether the page has goroutines.
func waits() bool
