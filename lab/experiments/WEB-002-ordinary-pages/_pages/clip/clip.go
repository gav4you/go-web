// Package clip copies texts, which package web has nothing for. It brings an adapter of its own.
package clip

import "PLATFORM/web"

//goweb:adapter clip.js

// Copy puts a text into the clipboard.
func Copy(b *web.Browser, text string) { b.Do(web.Effect{Op: "copy", Text: text}) }
