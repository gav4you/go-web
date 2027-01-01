// Package bell is a small adapter of the website's own.
package bell

import "PLATFORM/web"

//goweb:adapter bell.js

// Ring rings the bell on an element.
func Ring(b *web.Browser, id string) { b.Do(web.Effect{Op: "ring", ID: id}) }
