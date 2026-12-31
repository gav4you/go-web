//go:build goweb

package runtime

// What code does with channels becomes a call of one of these, whatever the type of the
// channel is. See ../../channels.go.

func receive(c any) any
func received(c any) (any, bool)
func send(c, v any)

// choose waits for one of the cases of a select, and poll gives -1 if none can go on. Each
// letter of kinds is r for a case that receives from the next one of places, or s for one that
// sends the one behind it.
func choose(kinds string, places ...any) int
func poll(kinds string, places ...any) int

// What the case that was chosen has received.
func taken() any
func takenBoth() (any, bool)

func forever()
