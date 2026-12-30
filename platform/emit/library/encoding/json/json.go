//go:build goweb

// Package json has the types of encoding/json in the standard library: Number, and the
// errors, without the fields that say more about them. The functions that return them are
// in ../../../json.go. Their words are not always those of Go.
package json

import "errors"

type Number string

func (n Number) String() string { return string(n) }

type SyntaxError struct{ msg string }

func (e *SyntaxError) Error() string { return e.msg }

type UnmarshalTypeError struct{ msg string }

func (e *UnmarshalTypeError) Error() string { return e.msg }
func (e *UnmarshalTypeError) Unwrap() error { return nil }

type InvalidUnmarshalError struct{ msg string }

func (e *InvalidUnmarshalError) Error() string { return e.msg }

type UnsupportedValueError struct{ Str string }

func (e *UnsupportedValueError) Error() string { return "json: unsupported value: " + e.Str }

func syntaxError(msg string) error  { return &SyntaxError{msg} }
func typeError(msg string) error    { return &UnmarshalTypeError{msg} }
func invalidError(msg string) error { return &InvalidUnmarshalError{msg} }
func valueError(str string) error   { return &UnsupportedValueError{str} }
func numberError(s string) error    { return errors.New(`json: invalid number literal "` + s + `"`) }
