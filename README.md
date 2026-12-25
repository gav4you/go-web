# Go Web Platform

Websites whose page code is written in Go, delivered like any other website. The browser gets
ordinary HTML, CSS and JavaScript modules, and only the parts that a page needs. There is no
WebAssembly, and building a site takes Go and nothing else.

## Why

Go runs in browsers today as WebAssembly, and the whole program has to arrive before the first click
works. This is what a browser downloads to make the course page of the demo usable, from the same Go
code, compressed:

<!-- sizes -->
|  | Bytes |
| --- | --- |
| Go's own WebAssembly target, Go 1.27 | 1,254,796 |
| This platform | 6,829 |

The rest comes when it is used: 2,024 bytes of code with the first Play, and 3,215 when someone
opens the 3D model.
<!-- end -->

[`evidence/STATUS.md`](evidence/STATUS.md) shows how this was measured, in which browsers it was
tested, and what has not been tested yet.

## Try it

You need Go 1.26 or newer.

```sh
cd platform
go run ./cmd/goweb serve                                  # http://127.0.0.1:8080/ with a Go API
go run ./cmd/goweb export --base /repo/ --out ./out/repo  # plain files for any static host
go run ./cmd/goweb preview --out ./out/repo               # http://127.0.0.1:8081/repo/ from these files
go run ./cmd/goweb report                                 # what each page downloads, when and why
```

The demo is a small site with three made-up courses, one of them in Hebrew. You can search them, play
a film with captions, jump to a line of its text, turn a 3D model of the Moon, close the page and
go on later where you stopped. With `serve`, the place is also kept on the server.

## Page code

A page is a Go variable that connects elements to functions. This is most of the
[home page](platform/internal/home/page/page.go):

```go
var Page = web.Page[home.State]{
	Open:    Open,
	Loading: Loading,
	Actions: []web.Action[home.State]{
		{Name: "query", On: "input", ID: "query", Do: search.Type},
		{Name: "lang", On: "change", ID: "lang", Do: search.Choose},
		{Name: "catalog", Do: search.Arrived},
	},
}

func Open(s *home.State, b *web.Browser, start web.Start) {
	// ...
	b.Enable("query", true)
}
```

`Open` is in the same package and arrives with the page. `search` is another package, so its code
arrives with the first letter that someone types. Nobody has to write that down: the platform works
out what can wait, and lets it wait only if the page starts the same way and gets smaller.

A function gets the state of the page and the event, and asks the browser for what should happen.
Because it is ordinary Go, `go test` can run the whole page without a browser.

Page code is a part of Go, not all of it. What can't be translated exactly is refused with its file
and line. [`platform/emit/README.md`](platform/emit/README.md) has the list, the few places where a
browser differs from Go, and all the JavaScript that is written by hand.

## Folders

| | |
| --- | --- |
| [`platform/web`](platform/web) | What page code uses: events, requests to the browser, video, 3D |
| [`platform/emit`](platform/emit) | The translator from Go to JavaScript modules |
| [`platform/cmd/goweb`](platform/cmd/goweb) | The command that builds and serves the demo |
| [`platform/internal`](platform/internal) | The demo itself: courses, pages, API, export and rollback |
| [`qa`](qa) | Browser tests. Only these need Node |
| [`evidence`](evidence) | Results, recordings and open questions |

## State

This is the first version, built after the plan in
[`research/implementation/CLAUDE-public.md`](https://github.com/gav4you/Golang-Development-Project/blob/main/research/implementation/CLAUDE-public.md). The `goweb`
command builds the demo. For pages of your own, a Go program can call the package `emit`, as
[`internal/client`](platform/internal/client/client.go) does. There is no release yet, and names can
still change.

The project is under the [Mozilla Public License 2.0](LICENSE). It is part of the
[Golang Development Project](https://github.com/gav4you/Golang-Development-Project), which has a copy of
this repository in `projects/go-web`. Changes belong here: the copy is replaced each time.
