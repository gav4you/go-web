# Example: a landing page

A small website for a made-up printer of short books. It is a Go project of its own that uses the Go
Web Platform, and shows

* three examples on one page, with buttons to switch between them,
* a form with seven questions that shows mistakes and the price while someone fills it in,
* the same Go code for these checks in the browser and on the server,
* all of it without JavaScript, too: then the server switches the examples and checks the form,
* what happens when page code goes wrong: the browser tells the server, whose log names the line of Go.

```sh
go run .                        # http://127.0.0.1:8080/
go test ./...
go generate                     # after a change in landing/ or order/
```

| | |
| --- | --- |
| [`landing/landing.go`](landing/landing.go) | The page: which element runs which function, and the examples |
| [`landing/form/form.go`](landing/form/form.go) | The form in the browser. A package of its own, so it is downloaded with the first letter that someone types |
| [`order/order.go`](order/order.go) | The rules for an order, used in the browser and on the server |
| [`main.go`](main.go) | The server |
| [`page.html`](page.html), [`style.css`](style.css) | An ordinary Go template and an ordinary style sheet |
| [`static/`](static) | What `go generate` made of `landing` and `order` |

The `replace` line in [`go.mod`](go.mod) takes the platform from this repository. A project somewhere
else leaves it out and names a version, see [the guide](../../README.md#in-your-own-project).
