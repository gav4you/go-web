//go:build race

package webtest

import "testing/synctest"

// meet tells Go's race detector that everything the page has done until now comes before what
// the test does next. There is a way to say this only inside of synctest.Test.
func meet() {
	defer func() { recover() }()
	synctest.Wait()
}
