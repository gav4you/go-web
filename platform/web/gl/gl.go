// Package gl draws pictures on the graphics card with WebGL 2.
//
// A picture is one fragment shader that runs for every pixel of an element, at
// the full resolution of the screen. Page code sends it numbers. No pixel passes
// through Go or JavaScript.
package gl

import "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"

//goweb:adapter gl.js

// Open puts a drawing surface into an element and prepares the shader, which is
// written in GLSL ES 3.00. It can use two uniforms: "size", a vec2 with the
// number of pixels, and "values", an array of float.
//
// The action called "surface" gets an event. OK says whether it worked, and Body
// why not. It gets another one if the browser takes the surface away later.
func Open(b *web.Browser, id, shader string) {
	b.Do(web.Effect{Op: "gl.open", ID: id, Text: shader})
}

// Draw draws the picture with new numbers. It is drawn again by itself when the
// element changes its size.
func Draw(b *web.Browser, id string, values []float64) {
	b.Do(web.Effect{Op: "gl.draw", ID: id, List: values})
}

// Close removes the surface and frees what it used.
func Close(b *web.Browser, id string) { b.Do(web.Effect{Op: "gl.close", ID: id}) }
