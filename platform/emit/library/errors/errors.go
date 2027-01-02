//go:build goweb

// Package errors is what page code gets for package errors of the standard library.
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

// find returns the first error in the tree of err that fits, or nil. Most calls of As and
// AsType become one of find, see finding in ../../interfaces.go. The others get As and
// AsType from here, which do the same.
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

func As(err error, to any) bool {
	if err == nil {
		return false
	}
	if to == nil {
		panic("errors: target cannot be nil")
	}
	switch target(to) {
	case 0:
		panic("errors: target must be a non-nil pointer")
	case 1:
		panic("errors: *target must be interface or implement error")
	}
	return as(err, to)
}

// target says what x is for As: 2 for a pointer to an error or an interface, 1 for one to
// something else, and 0 for all others.
func target(x any) int

// reach sets what the pointer in x leads to, if err fits there.
func reach(x any, err error) bool

func as(err error, to any) bool {
	for err != nil {
		if reach(to, err) {
			return true
		}
		if x, ok := err.(interface{ As(any) bool }); ok && x.As(to) {
			return true
		}
		switch x := err.(type) {
		case interface{ Unwrap() error }:
			err = x.Unwrap()
		case interface{ Unwrap() []error }:
			for _, err := range x.Unwrap() {
				if as(err, to) {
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

func AsType[E error](err error) (E, bool) {
	var to *E // for methods As, and there is one for all of them
	return asType(err, &to)
}

func asType[E error](err error, to **E) (_ E, _ bool) {
	for err != nil {
		if e, ok := err.(E); ok {
			return e, true
		}
		if x, ok := err.(interface{ As(any) bool }); ok {
			if *to == nil {
				*to = new(E)
			}
			if x.As(*to) {
				return **to, true
			}
		}
		switch x := err.(type) {
		case interface{ Unwrap() error }:
			err = x.Unwrap()
		case interface{ Unwrap() []error }:
			for _, err := range x.Unwrap() {
				if e, ok := asType(err, to); ok {
					return e, true
				}
			}
			return
		default:
			return
		}
	}
	return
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
