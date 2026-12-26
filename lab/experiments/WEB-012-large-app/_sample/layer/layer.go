// Package layer reaches the browser, as programs do that become WebAssembly.
package layer

import "syscall/js"

// Title sets the title of the page.
func Title(text string) { js.Global().Get("document").Set("title", text) }
