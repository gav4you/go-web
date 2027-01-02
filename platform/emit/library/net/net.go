//go:build goweb

// Package net has what needs no connection: addresses and errors.
package net

// isConnError asks for errors of an operating system.
func isConnError(err error) bool { return false }
