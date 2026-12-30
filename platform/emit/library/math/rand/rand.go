//go:build goweb

package rand

func runtime_rand() uint64

// The functions that aren't methods get their numbers from the browser. Since Go 1.24, Seed
// changes nothing about that.
var numbers = &Rand{src: &runtimeSource{}, s64: &runtimeSource{}}

func globalRand() *Rand { return numbers }

func Seed(seed int64) {}
