// Command app is a small program for browsers, built like a large one. What Go Web makes of each of its
// functions is written in sample.go.
package main

import (
	"example.test/sample/clock"
	"example.test/sample/layer"
	"example.test/sample/words"
)

func main() {
	layer.Title(words.Greeting(9*words.Count("one")) + clock.Text(75))
}
