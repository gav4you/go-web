//go:build goweb

// Package stringslite has the functions of package strings under the same names, see there.
package stringslite

import "internal/bytealg"

func HasPrefix(s, prefix string) bool
func HasSuffix(s, suffix string) bool
func Index(s, substr string) int
func Cut(s, sep string) (before, after string, found bool)
func CutPrefix(s, prefix string) (after string, found bool)
func CutSuffix(s, suffix string) (before string, found bool)
func TrimPrefix(s, prefix string) string
func TrimSuffix(s, suffix string) string

func Clone(s string) string { return s }

func IndexByte(s string, c byte) int { return bytealg.IndexByteString(s, c) }
