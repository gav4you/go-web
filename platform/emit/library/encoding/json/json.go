//go:build goweb

// Package json has the parts of encoding/json that are Go code in a page, too: Number, and
// the errors with the words of Go 1.27. What reads and writes a value depends on its type, and
// ../../../json.go translates that.
package json

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
)

func Marshal(v any) ([]byte, error) { return marshal(v, nil, nil) }

func Unmarshal(data []byte, v any) error { return unmarshalBytes(data, v) }

func unmarshalBytes(data []byte, v any) error

type Number string

func (n Number) String() string { return string(n) }

func (n Number) Float64() (float64, error) { return strconv.ParseFloat(string(n), 64) }

func (n Number) Int64() (int64, error) { return strconv.ParseInt(string(n), 10, 64) }

// RawMessage is the type in Go 1.26. Go 1.27 has it in package jsontext.
type RawMessage []byte

func (m RawMessage) MarshalJSON() ([]byte, error) {
	if m == nil {
		return []byte("null"), nil
	}
	return m, nil
}

func (m *RawMessage) UnmarshalJSON(data []byte) error {
	if m == nil {
		return errors.New("json.RawMessage: UnmarshalJSON on nil pointer")
	}
	*m = append((*m)[:0], data...)
	return nil
}

// A SyntaxError makes its words only when somebody wants to see them.
type SyntaxError struct {
	Offset int64
	why    int
	near   string
	part   string
}

func (e *SyntaxError) Error() string { return words(e.why, e.near, e.part) }

func words(why int, near, part string) string

func syntaxError(why, offset int, near, part string) error {
	return &SyntaxError{Offset: int64(offset), why: why, near: near, part: part}
}

type UnmarshalTypeError struct {
	Value  string
	Offset int64
	Struct string
	Field  string
	Err    error
	typ    string
}

func (e *UnmarshalTypeError) Error() string {
	into := "Go value"
	if e.Struct != "" || e.Field != "" {
		into = e.Struct + "." + e.Field
		if !numbered(e.Field) {
			into = "Go struct field " + into
		}
	}
	text := "json: cannot unmarshal " + e.Value + " into " + into + " of type " + given(e.typ)
	if e.Err != nil {
		text += ": " + e.Err.Error()
	}
	return text
}

func (e *UnmarshalTypeError) Unwrap() error { return e.Err }

// given returns the name of a type. Somebody who makes an error by hand leaves the type out,
// and Go stops then.
func given(typ string) string {
	if typ == "" {
		var none error
		return none.Error()
	}
	return typ
}

// numbered reports whether a path ends with the number of an element.
func numbered(path string) bool

func typeError(value, typ string, offset int, root, field string, err error) error {
	return &UnmarshalTypeError{Value: value, Offset: int64(offset), Struct: root, Field: field, Err: err, typ: typ}
}

func noSyntax() error  { return strconv.ErrSyntax }
func noString() error  { return errors.New("JSON value must be string type") }
func noPointer() error { return errors.New("cannot set embedded pointer to unexported struct type") }

type InvalidUnmarshalError struct{ what string }

func (e *InvalidUnmarshalError) Error() string {
	if e.what == "" {
		return "json: Unmarshal(nil)"
	}
	return "json: Unmarshal(" + e.what + ")"
}

func invalidError(what string) error { return &InvalidUnmarshalError{what} }

type UnsupportedTypeError struct{ typ string }

func (e *UnsupportedTypeError) Error() string { return "json: unsupported type: " + given(e.typ) }

func typeless(typ string) error { return &UnsupportedTypeError{typ} }

type UnsupportedValueError struct{ Str string }

func (e *UnsupportedValueError) Error() string { return "json: unsupported value: " + e.Str }

func valueError(str string) error { return &UnsupportedValueError{str} }

// namelessError is for a key that gives no text. path leads to the object that it is in.
func namelessError(path string, offset int) error {
	if path != "" {
		path = " within " + strconv.Quote(path)
	}
	return valueError("jsontext: object member name must be a string" + path + " after offset " + strconv.Itoa(offset))
}

// gone is what package reflect says about a value that isn't there: when a method has taken an
// element out of a map that is being written, and for a nil pointer in an interface with
// methods for JSON that isn't Marshaler, encoding.TextMarshaler or encoding.TextAppender.
func gone(method string) { panic(&ValueError{method}) }

// ValueError stands for the type in package reflect.
type ValueError struct{ Method string }

func (e *ValueError) Error() string { return "reflect: call of " + e.Method + " on zero Value" }

type InvalidUTF8Error struct{ S string }

func (e *InvalidUTF8Error) Error() string {
	return "json: invalid UTF-8 in string: " + strconv.Quote(e.S)
}

type MarshalerError struct {
	Err        error
	typ        string
	sourceFunc string
}

func (e *MarshalerError) Error() string {
	return "json: error calling " + e.sourceFunc + " for type " + given(e.typ) + ": " + e.Err.Error()
}

func (e *MarshalerError) Unwrap() error { return e.Err }

func marshalError(err error, typ, method string) error {
	if refuses() {
		err = supported(err, method)
	}
	return &MarshalerError{Err: err, typ: typ, sourceFunc: method}
}

// refuses reports whether an error of a method can be errors.ErrUnsupported.
func refuses() bool

// supported replaces that error, which a method for JSON must not return.
func supported(err error, method string) error {
	if errors.Is(err, errors.ErrUnsupported) {
		return errors.New(method + " method may not return errors.ErrUnsupported")
	}
	return err
}

func numberError(text string) error {
	return marshalError(fmt.Errorf("cannot parse %q as JSON number: %w", text, strconv.ErrSyntax), "*json.Number", "MarshalJSONTo")
}

// decoded reads the bytes that a text has in base64, and puts them where the old ones are if
// there is enough room.
func decoded(old []byte, text string) ([]byte, error) {
	b, err := base64.StdEncoding.AppendDecode(old[:0], []byte(text))
	if b == nil {
		b = []byte{}
	}
	return b, err
}
