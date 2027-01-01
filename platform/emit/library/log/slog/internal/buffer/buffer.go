//go:build goweb

// Package buffer has no pool of lists here, because the browser clears away what nobody uses any more.
package buffer

func New() *Buffer { return new(Buffer) }

func (b *Buffer) Free() {}
