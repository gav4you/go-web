//go:build goweb

package subtle

func WithDataIndependentTiming(f func()) { f() }
