//go:build goweb

// Package fips140hash gives the inside of a hash function to those who ask whether FIPS 140-3
// approves it. In page code nobody does.
package fips140hash

import "hash"

func Unwrap(h hash.Hash) hash.Hash { return h }

func UnwrapNew[Hash hash.Hash](newHash func() Hash) func() hash.Hash {
	return func() hash.Hash { return newHash() }
}
