// The length of an array is known without the array, so this pointer can be nil.
package page

import "example.test/note"

type T struct{ List [2]int }

func body() {
	var p *T
	note.Int(len(p.List))
	for i := range p.List {
		note.Int(i)
	}
}
