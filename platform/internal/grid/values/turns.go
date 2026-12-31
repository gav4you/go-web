package values

import "fmt"

// Talk has channels behind a pointer.
type Talk struct {
	C chan int
	L []chan int
}

// Chans returns five channels with room for five values. The first one has none yet, the
// second one has a 1, the third one a 1 and a 2, and so on.
func Chans() []chan int {
	var list []chan int
	for i := range 5 {
		list = append(list, make(chan int, 5))
		for k := range i {
			list[i] <- k + 1
		}
	}
	return list
}

// Ended returns a closed channel that still has n values.
func Ended(n int) chan int {
	c := make(chan int, n)
	for i := range n {
		c <- i + 1
	}
	close(c)
	return c
}

// Filled returns a closed channel that still has these values.
func Filled(list ...int) chan int {
	c := make(chan int, len(list))
	for _, x := range list {
		c <- x
	}
	close(c)
	return c
}

// Left takes out what is still in some channels, and says what that was.
func Left(chans []chan int) string {
	text := ""
	for _, c := range chans {
		for more := true; more; {
			select {
			case x, ok := <-c:
				if more = ok; ok {
					text += fmt.Sprint(x, " ")
				} else {
					text += "closed"
				}
			default:
				more = false
			}
		}
		text += "|"
	}
	return text
}
