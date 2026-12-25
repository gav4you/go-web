//go:build js && wasm

// Command compare is the code of the course page, built with Go's own
// WebAssembly target. It exists to answer one question: how much would a browser
// have to download the usual way? The platform doesn't use it.
//
//	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o page.wasm ./internal/compare
//
// The browser would also need Go's wasm_exec.js to start it, and JavaScript like
// web.js to carry out what the functions ask for. Those come on top.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson/page"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

func main() {
	var state lesson.State
	var browser web.Browser
	requests := func() any {
		list, err := json.Marshal(browser.Take())
		if err != nil {
			return err.Error()
		}
		return string(list)
	}
	js.Global().Set("goOpen", js.FuncOf(func(_ js.Value, args []js.Value) any {
		page.Page.Open(&state, &browser, web.Start{Data: args[0].String(), Saved: args[1].String(), Visit: args[2].String()})
		return requests()
	}))
	js.Global().Set("goLoading", js.FuncOf(func(_ js.Value, args []js.Value) any {
		page.Page.Loading(&state, &browser, web.Load{Feature: args[0].String(), Failed: args[1].Bool(), Reason: args[2].String()})
		return requests()
	}))
	js.Global().Set("goFire", js.FuncOf(func(_ js.Value, args []js.Value) any {
		var e web.Event
		if err := json.Unmarshal([]byte(args[0].String()), &e); err != nil {
			return err.Error()
		}
		for _, a := range page.Page.Actions {
			if a.Name == e.Name {
				a.Do(&state, &browser, e)
			}
		}
		return requests()
	}))
	select {}
}
