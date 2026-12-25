# Go Web Platform

Websites whose page code is written in Go, delivered like any other website: each page downloads
only what it needs, as ordinary HTML, CSS and JavaScript modules. No WebAssembly, Node or npm.

This folder follows the v0.1 build brief in
[`research/implementation/CLAUDE-public.md`](../research/implementation/CLAUDE-public.md).
It is a project of its own inside this repository.

## Try it

You need Go 1.26 or newer, and nothing else.

```sh
cd platform
go run ./cmd/goweb serve                                      # http://127.0.0.1:8080/, with a Go API
go run ./cmd/goweb export --base /repo/ --out ./out/repo      # plain files for any static host
go run ./cmd/goweb preview --out ./out/repo                   # http://127.0.0.1:8081/repo/, files only
go run ./cmd/goweb report                                     # what each page downloads, and when
```

Status: work in progress. The first lesson opens, plays and resumes in both forms.
