//go:build goweb

package png

// asked reports whether the page has an image.Decode. If not, this package doesn't tell package image
// about its functions, so that a page only gets the ones that it uses.
func asked() bool
