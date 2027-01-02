//go:build goweb

// Package runtime has the errors of Go's runtime, which recover gives.
package runtime

type Error interface {
	error
	RuntimeError()
}

type errorString string

func (e errorString) RuntimeError() {}
func (e errorString) Error() string { return "runtime error: " + string(e) }

type plainError string

func (e plainError) RuntimeError() {}
func (e plainError) Error() string { return string(e) }

// The types below have the text where those of Go have what it is made of.

// An unhashableTypeError is about a key that a program looks for in a map without entries. Of
// one with entries, Go has an errorString.
type unhashableTypeError struct{ text string }

func (unhashableTypeError) RuntimeError() {}

func (e unhashableTypeError) Error() string { return e.text }

// A boundsError is about an index or a slice that is out of range.
type boundsError struct{ text string }

func (e boundsError) RuntimeError() {}
func (e boundsError) Error() string { return "runtime error: " + e.text }

type TypeAssertionError struct{ text string }

func (*TypeAssertionError) RuntimeError()   {}
func (e *TypeAssertionError) Error() string { return e.text }

type PanicNilError struct {
	_ [0]*PanicNilError
}

func (*PanicNilError) Error() string { return nilText() }
func (*PanicNilError) RuntimeError() {}

// nilText returns the text of the installed Go. It is another one since Go 1.27.
func nilText() string

// caught returns what recover gives for a panic of which page code only has a text: that of
// an error of the runtime, of one without "runtime error: " in front, of the page's own
// call of panic, or of a boundsError.
func caught(text string, kind int) any {
	switch {
	case kind == 2:
		return text
	case kind == 3:
		return boundsError{text}
	case text == "panic called with nil argument":
		return new(PanicNilError)
	case kind == 0:
		return errorString(text)
	case text[0] == 'h': // "hash of unhashable type: …"
		return unhashableTypeError{text}
	case text[0] != 'i': // "assignment to entry in nil map" and "value method …"
		return plainError(text)
	}
	return &TypeAssertionError{text}
}
