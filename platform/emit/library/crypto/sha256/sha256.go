//go:build goweb

package sha256

// asked reports whether the page can ask package crypto for a function by its number. If not, this
// package doesn't tell it about its own, so that a page only gets the ones that it uses.
func asked() bool
