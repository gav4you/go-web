//go:build goweb

// Package strconv has the errors of strconv in the standard library. The functions
// that return them are in ../../runtime.go.
package strconv

import "errors"

var (
	ErrRange  = errors.New("value out of range")
	ErrSyntax = errors.New("invalid syntax")
)

type NumError struct {
	Func string
	Num  string
	Err  error
}

func (e *NumError) Error() string {
	return "strconv." + e.Func + ": parsing " + Quote(e.Num) + ": " + e.Err.Error()
}

func (e *NumError) Unwrap() error { return e.Err }

func syntaxError(fn, num string) error { return &NumError{fn, num, ErrSyntax} }
func rangeError(fn, num string) error  { return &NumError{fn, num, ErrRange} }

func Atoi(s string) (int, error)
func Itoa(i int) string
