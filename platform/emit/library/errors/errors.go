//go:build goweb

// Package errors is what page code gets for package errors of the standard library.
// As and AsType are made of find, see ../../interfaces.go.
package errors

type errorString struct{ s string }

func (e *errorString) Error() string { return e.s }

func New(text string) error { return &errorString{text} }

var ErrUnsupported = New("unsupported operation")

func Unwrap(err error) error {
	if x, ok := err.(interface{ Unwrap() error }); ok {
		return x.Unwrap()
	}
	return nil
}

func Is(err, target error) bool {
	if target == nil {
		return err == nil
	}
	return is(err, target, canCompare(target))
}

// canCompare reports whether two values that have the type of err can be compared.
func canCompare(err error) bool

func is(err, target error, compare bool) bool {
	for err != nil {
		if compare && err == target {
			return true
		}
		if x, ok := err.(interface{ Is(error) bool }); ok && x.Is(target) {
			return true
		}
		switch x := err.(type) {
		case interface{ Unwrap() error }:
			err = x.Unwrap()
		case interface{ Unwrap() []error }:
			for _, err := range x.Unwrap() {
				if is(err, target, compare) {
					return true
				}
			}
			return false
		default:
			return false
		}
	}
	return false
}

// find returns the first error in the tree of err that fits, or nil.
func find(err error, fits func(error) bool) error {
	for err != nil {
		if fits(err) {
			return err
		}
		switch x := err.(type) {
		case interface{ Unwrap() error }:
			err = x.Unwrap()
		case interface{ Unwrap() []error }:
			for _, err := range x.Unwrap() {
				if found := find(err, fits); found != nil {
					return found
				}
			}
			return nil
		default:
			return nil
		}
	}
	return nil
}

type joinError struct{ errs []error }

func Join(errs ...error) error {
	n := 0
	for _, err := range errs {
		if err != nil {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	e := &joinError{errs: make([]error, 0, n)}
	for _, err := range errs {
		if err != nil {
			e.errs = append(e.errs, err)
		}
	}
	return e
}

func (e *joinError) Error() string {
	text := ""
	for i, err := range e.errs {
		if i > 0 {
			text += "\n"
		}
		text += err.Error()
	}
	return text
}

func (e *joinError) Unwrap() []error { return e.errs }
