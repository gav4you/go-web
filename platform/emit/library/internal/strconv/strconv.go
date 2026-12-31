//go:build goweb

// Package strconv has the functions of the package strconv that everybody can use.
package strconv

import "strconv"

func Itoa(i int) string { return strconv.Itoa(i) }
