//go:build goweb

package fmt

import "errors"

func Errorf(format string, a ...any) error {
	p := &pp{w: -1, p: -1, wrapping: true}
	p.printf(format, a)
	switch len(p.wrapped) {
	case 0:
		return errors.New(p.buf)
	case 1:
		err, _ := a[p.wrapped[0]].(error)
		return wrap(err, p.buf)
	}
	list := p.wrapped
	if p.reordered {
		for i := range list {
			for j := i; j > 0 && list[j-1] > list[j]; j-- {
				list[j-1], list[j] = list[j], list[j-1]
			}
		}
	}
	var errs []error
	for i, n := range list {
		if i > 0 && list[i-1] == n {
			continue
		}
		if err, ok := a[n].(error); ok {
			errs = append(errs, err)
		}
	}
	return &wrapErrors{p.buf, errs}
}

type wrapError struct {
	msg string
	err error
}

func wrap(err error, msg string) error { return &wrapError{msg, err} }

func (e *wrapError) Error() string { return e.msg }
func (e *wrapError) Unwrap() error { return e.err }

type wrapErrors struct {
	msg  string
	errs []error
}

func (e *wrapErrors) Error() string   { return e.msg }
func (e *wrapErrors) Unwrap() []error { return e.errs }
