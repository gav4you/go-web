//go:build goweb

// Package fips140 stands for the mode of Go's cryptography for FIPS 140-3, which page code never
// has.
package fips140

const Enabled = false

func RecordApproved()    {}
func RecordNonApproved() {}
