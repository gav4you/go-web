//go:build goweb

// Package fips140only stands for the mode that only allows what FIPS 140-3 approves. Page code never
// has it.
package fips140only

import "hash"

func Enforced() bool                { return false }
func ApprovedHash(h hash.Hash) bool { return true }
