//go:build goweb

// Package io has the errors of io in the standard library, for page code that has
// readers of its own.
package io

import "errors"

var (
	EOF              = errors.New("EOF")
	ErrClosedPipe    = errors.New("io: read/write on closed pipe")
	ErrNoProgress    = errors.New("multiple Read calls return no data or error")
	ErrShortBuffer   = errors.New("short buffer")
	ErrShortWrite    = errors.New("short write")
	ErrUnexpectedEOF = errors.New("unexpected EOF")
)
