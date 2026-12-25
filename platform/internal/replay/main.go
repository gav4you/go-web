// Command replay is the Go side of the browser tests in qa.
//
//	replay build DIR      write the test page that checks the translation, in
//	                      three versions: auto, bundle and readable, and the
//	                      small pages of package parts
//	replay check FILE...  run what a browser recorded again in Go and compare
//
// A recorded file is {"page": "lesson", "steps": [...]}, see package webtest.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/conform/later"
	conform "github.com/gav4you/go-web/platform/internal/conform/page"
	"github.com/gav4you/go-web/platform/internal/conform/parts"
	home "github.com/gav4you/go-web/platform/internal/home/page"
	lesson "github.com/gav4you/go-web/platform/internal/lesson/page"
	"github.com/gav4you/go-web/platform/pages"
	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

const (
	conformPage = "github.com/gav4you/go-web/platform/internal/conform/page"
	partsPages  = "github.com/gav4you/go-web/platform/internal/conform/parts"
	brokenPage  = "github.com/gav4you/go-web/platform/internal/conform/parts/broken"
	laterPage   = "github.com/gav4you/go-web/platform/internal/conform/later"
)

// small lists the pages of package parts by the names of their variables.
var small = map[string]web.Page[parts.State]{
	"Elements": parts.Elements, "Value": parts.Value, "Focus": parts.Focus, "Add": parts.Add, "Empty": parts.Empty,
	"Save": parts.Save, "Forget": parts.Forget, "Saved": parts.Saved, "PassedOn": parts.PassedOn,
	"Fetch": parts.Fetch, "Put": parts.Put, "Post": parts.Post, "PostForm": parts.PostForm,
	"After": parts.After, "Cancel": parts.Cancel, "Fire": parts.Fire, "Unknown": parts.Unknown,
	"Click": parts.Click, "Keys": parts.Keys, "AnyKey": parts.AnyKey, "Input": parts.Input, "Box": parts.Box,
	"Storage": parts.Storage, "Hidden": parts.Hidden, "Form": parts.Form,
	"Order": parts.Order, "Nested": parts.Nested, "Inner": parts.Inner, "Swapped": parts.Swapped, "Upper": parts.Upper, "Price": parts.Price, "Short": parts.Short, "Number": parts.Number,
	"Early": parts.Early, "Once": parts.Once, "Written": parts.Written, "Fields": parts.Fields, "Pressed": parts.Pressed, "Attr": parts.Attr, "Draw": parts.Draw, "Heading": parts.Heading, "Video": parts.Video, "Big": parts.Big,
	"Leave": parts.Leave, "Full": parts.Full, "Wrong": parts.Wrong, "Careful": parts.Careful, "Missing": parts.Missing,
	"Odd": parts.Odd, "Vote": parts.Vote, "Halted": parts.Halted, "Stuck": parts.Stuck,
}

func main() {
	err := errors.New("run replay build DIR or replay check FILE...")
	if len(os.Args) == 3 && os.Args[1] == "build" {
		err = build(os.Args[2])
	} else if len(os.Args) > 2 && os.Args[1] == "check" {
		err = check(os.Args[2:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "replay:", err)
		os.Exit(1)
	}
}

// check replays each file in a process of its own, because package variables
// start fresh when a page opens.
func check(files []string) error {
	if len(files) == 1 {
		return checkOne(files[0])
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	failed := 0
	for _, name := range files {
		cmd := exec.Command(self, "check", name)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if cmd.Run() != nil {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d files differ", failed, len(files))
	}
	return nil
}

func checkOne(name string) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	var trace struct {
		Page  string
		Steps []json.RawMessage
	}
	if err := json.Unmarshal(data, &trace); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	switch trace.Page {
	case "conform":
		err = webtest.Replay(conform.Page, trace.Steps)
	case "lesson":
		err = webtest.Replay(lesson.Page, trace.Steps)
	case "home":
		err = webtest.Replay(home.Page, trace.Steps)
	case "Later":
		err = webtest.Replay(later.Page, trace.Steps)
	default:
		page, ok := small[trace.Page]
		if !ok {
			return fmt.Errorf("%s: unknown page %q", name, trace.Page)
		}
		err = webtest.Replay(page, trace.Steps)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	fmt.Printf("%s: %d steps are the same in Go\n", name, len(trace.Steps))
	return nil
}

// build writes the pages that check the translation.
func build(dir string) error {
	prog, err := emit.Load(".", conformPage, partsPages, brokenPage, laterPage)
	if err != nil {
		return err
	}
	for name, opts := range map[string]emit.Options{"auto": {}, "bundle": {Mode: emit.Bundle}, "readable": {Readable: true}} {
		out, err := prog.Page(conformPage, "Page", opts)
		if err != nil {
			return err
		}
		if err := write(filepath.Join(dir, name), out, nil, ""); err != nil {
			return err
		}
	}
	part := func(path, name, dir string, mode emit.Mode) error {
		out, err := prog.Page(path, name, emit.Options{Mode: mode})
		if err != nil {
			return err
		}
		return write(dir, out, "fetch", fields)
	}
	for name := range small {
		if err := part(partsPages, name, filepath.Join(dir, "parts", name), emit.Auto); err != nil {
			return err
		}
	}
	return errors.Join(
		part(brokenPage, "Page", filepath.Join(dir, "parts", "Broken"), emit.Auto),
		part(laterPage, "Page", filepath.Join(dir, "parts", "Later"), emit.Divided),
	)
}

// write writes a page with its modules.
func write(dir string, out *emit.Output, data any, content string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files := map[string]pages.File{}
	for i, m := range out.Modules {
		name := path.Base(cmp.Or(m.Name, "page")) + ".js"
		if m.Name == m.Path { // another package has the same name
			name = strconv.Itoa(i) + name
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(m.Code), 0o644); err != nil {
			return err
		}
		files[m.Name] = pages.File{Address: "./" + name, Code: []byte(m.Code)}
	}
	opening := files[""]
	delete(files, "")
	page := pages.New(opening, files, out.Forms...)
	page.Trace = true
	body, err := page.Body("conform", data)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.html"), fmt.Appendf(nil, html, page.Head(), content, body), 0o644)
}

const html = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Translation checks</title>
<link rel="icon" href="data:,">
%s%s
<p id="out" class="old"></p>
<p id="goweb-stopped" hidden>stopped</p>
%s
</html>
`

// fields is what the pages of package parts work with.
const fields = `
<p id="buttons"><button id="button" value="seven">A <b id="inner">button</b></button> <i id="none">none</i> <progress id="bar" value="3" max="7"></progress></p>
<ul id="list"><li id="old">old</li></ul>
<ol><li id="numbered" value="7"><button id="counted">counted</button></li></ol>
<input id="field" value="old">
<input id="box" type="checkbox" value="tick">
<form id="form" method="post" action="never">
<input name="text" id="text" value="a &amp; b">
<textarea name="long" id="long">one
two</textarea>
<input type="checkbox" name="one" id="one">
<input type="checkbox" name="many" value="a" checked>
<input type="checkbox" name="many" value="b" id="many-b">
<input type="checkbox" name="many" value="c" checked>
<input type="radio" name="pick" value="x" id="x">
<input type="radio" name="pick" value="y" checked>
<select name="single" id="single"><option id="s1">s1<option selected>s2</select>
<select name="several" multiple><option selected>m1<option>m2<option selected>m3</select>
<select name="nothing" multiple><option>n1</select>
<input type="number" name="number" value="12">
<input type="hidden" name="hidden" value="h">
<input name="twice" value="1"><input name="twice" value="2">
<input name="off" value="off" disabled>
<input value="without a name">
<input type="file" name="file">
<input name="__proto__" value="p">
<input type="hidden" name="id" value="i">
<button id="first" name="button" value="first">First</button>
<button id="second" name="button" value="second">Second</button>
<input type="hidden" name="button" value="after">
</form>
<button id="third" name="button" value="third" form="form">Third</button>
<h2 id="title">Title</h2>
<p><a id="link" href="#link">link</a> <input id="number" type="number"></p>
<iframe id="frame" title="frame" hidden></iframe>
<svg id="drawing" width="100" height="100" viewBox="0 0 100 100"><text id="label" y="50">label</text></svg>
<video id="video" width="100" height="50"></video>
<div id="region" tabindex="0"><p>region <input id="inside"> <textarea id="lines"></textarea></p>
<p><button id="press">press</button> <a id="there" href="#there">there</a>
<input type="radio" name="side" id="left" checked> <input type="radio" name="side" id="right"></p>
<form id="ask"><input id="asked"></form></div>
` + odd

// odd has fields that browsers don't show as the page says, in all possible ways.
const odd = `<div id="odd">
<input type="number" value="abc"> <input type="range"> <input type="range" min="0" max="10" step="4" value="50">
<input type="color"> <input type="color" value="red"> <input type="date" value="soon"> <input type="time" value="10:00:00.000">
<input type="datetime-local" value="2026-01-01 10:00:00"> <input type="email" value=" a@b.example "> <input type="nonsense" value="x">
<input value="two&#10;lines"> <input type="checkbox"> <input type="radio" name="odd" checked> <input type="radio" name="odd" checked>
<select><option>a<option>b</select> <select><option disabled>a<option>b</select> <select><optgroup disabled><option>a</optgroup><option>b</select>
<select><option selected>a<option selected>b<option>c</select> <select size="3"><option>a<option>b</select> <select></select>
<textarea>
&#13;
b</textarea></div>
`
