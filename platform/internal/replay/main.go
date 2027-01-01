// Command replay is the Go side of the browser tests in qa.
//
//	replay build DIR      write the test page that checks the translation, in
//	                      three versions: auto, bundle and readable, and the
//	                      small pages of packages parts, jobs, waits and later
//	replay check FILE...  run what a browser recorded again in Go and compare
//	replay lines          where Go's own program stops, for each of the cases
//	                      that have to stop a page
//
// A recorded file is {"page": "lesson", "zone": "Europe/Berlin", "steps": [...]}, see package webtest.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // for computers that have no data of time zones

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/build"
	checks "github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/jobs"
	"github.com/gav4you/go-web/platform/internal/conform/late"
	"github.com/gav4you/go-web/platform/internal/conform/later"
	"github.com/gav4you/go-web/platform/internal/conform/live"
	"github.com/gav4you/go-web/platform/internal/conform/logs"
	"github.com/gav4you/go-web/platform/internal/conform/logs/own"
	conform "github.com/gav4you/go-web/platform/internal/conform/page"
	"github.com/gav4you/go-web/platform/internal/conform/parts"
	"github.com/gav4you/go-web/platform/internal/conform/printed"
	"github.com/gav4you/go-web/platform/internal/conform/stops"
	"github.com/gav4you/go-web/platform/internal/conform/waits"
	"github.com/gav4you/go-web/platform/internal/conform/waits/kit"
	home "github.com/gav4you/go-web/platform/internal/home/page"
	lesson "github.com/gav4you/go-web/platform/internal/lesson/page"
	"github.com/gav4you/go-web/platform/pages"
	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

const (
	conformPage = "github.com/gav4you/go-web/platform/internal/conform/page"
	partsPages  = "github.com/gav4you/go-web/platform/internal/conform/parts"
	jobPages    = "github.com/gav4you/go-web/platform/internal/conform/jobs"
	waitPages   = "github.com/gav4you/go-web/platform/internal/conform/waits"
	brokenPage  = "github.com/gav4you/go-web/platform/internal/conform/parts/broken"
	laterPage   = "github.com/gav4you/go-web/platform/internal/conform/later"
	printedPage = "github.com/gav4you/go-web/platform/internal/conform/printed"
	livePage    = "github.com/gav4you/go-web/platform/internal/conform/live"
	logsPage    = "github.com/gav4you/go-web/platform/internal/conform/logs"
	ownPage     = "github.com/gav4you/go-web/platform/internal/conform/logs/own"
)

// small lists the pages of package parts by the names of their variables.
var small = map[string]web.Page[parts.State]{
	"Elements": parts.Elements, "Value": parts.Value, "Focus": parts.Focus, "Add": parts.Add, "Empty": parts.Empty,
	"Save": parts.Save, "Torn": parts.Torn, "Forget": parts.Forget, "Saved": parts.Saved, "PassedOn": parts.PassedOn,
	"Fetch": parts.Fetch, "Put": parts.Put, "Post": parts.Post, "PostForm": parts.PostForm, "PostNothing": parts.PostNothing,
	"After": parts.After, "Cancel": parts.Cancel, "Fire": parts.Fire, "Asked": parts.Asked, "Handed": parts.Handed, "Unknown": parts.Unknown,
	"Click": parts.Click, "Keys": parts.Keys, "AnyKey": parts.AnyKey, "Input": parts.Input, "Box": parts.Box,
	"Storage": parts.Storage, "Hidden": parts.Hidden, "Form": parts.Form,
	"Order": parts.Order, "Nested": parts.Nested, "Inner": parts.Inner, "Swapped": parts.Swapped, "Upper": parts.Upper, "Price": parts.Price, "Short": parts.Short, "Number": parts.Number,
	"Early": parts.Early, "Once": parts.Once, "Written": parts.Written, "Fields": parts.Fields, "Pressed": parts.Pressed, "Attr": parts.Attr, "Draw": parts.Draw, "Heading": parts.Heading, "Video": parts.Video, "Big": parts.Big,
	"Leave": parts.Leave, "Full": parts.Full, "Wrong": parts.Wrong, "Careful": parts.Careful, "Missing": parts.Missing, "NoForm": parts.NoForm,
	"Odd": parts.Odd, "Vote": parts.Vote, "Halted": parts.Halted, "Stuck": parts.Stuck, "Again": parts.Again, "Other": parts.Other, "Usual": parts.Usual, "Missed": parts.Missed, "Astray": parts.Astray, "Unheard": parts.Unheard,
	"Sent": parts.Sent, "Replied": parts.Replied, "Upload": parts.Upload, "Carried": parts.Carried, "Chosen": parts.Chosen, "Cookies": parts.Cookies, "Opens": parts.Opens, "Elsewhere": parts.Elsewhere, "Last": parts.Last,
	"Pulled": parts.Pulled, "Touched": parts.Touched, "Held": parts.Held, "Within": parts.Within, "Link": parts.Link, "Together": parts.Together, "Wheel": parts.Wheel, "Dropped": parts.Dropped,
	"Pasted": parts.Pasted, "Opened": parts.Opened, "Rich": parts.Rich, "Scrolled": parts.Scrolled, "Sized": parts.Sized, "Resized": parts.Resized, "Matched": parts.Matched, "Measured": parts.Measured, "Placed": parts.Placed, "Asking": parts.Asking,
	"Address": parts.Address, "Moves": parts.Moves, "Search": parts.Search, "Anchors": parts.Anchors, "Closes": parts.Closes, "Menu": parts.Menu, "Visits": parts.Visits, "Shelf": parts.Shelf, "Chat": parts.Chat,
	"Filled": parts.Filled, "Removed": parts.Removed, "Ordered": parts.Ordered, "Seen": parts.Seen, "Either": parts.Either, "Both": parts.Both, "Endless": parts.Endless, "Copied": parts.Copied,
	"Streamed": parts.Streamed, "Patient": parts.Patient, "News": parts.News, "Always": parts.Always, "Zoned": parts.Zoned,
	"Editor": parts.Editor, "Dialogs": parts.Dialogs, "Device": parts.Device, "Socket": parts.Socket,
	"Drawn": parts.Drawn, "Fitted": parts.Fitted, "Board": parts.Board, "Filed": parts.Filed, "Moving": parts.Moving, "Misdrawn": parts.Misdrawn, "Strange": parts.Strange,
}

// beside lists the pages of package jobs.
var beside = map[string]web.Page[parts.State]{"Done": jobs.Done, "Several": jobs.Several, "Ended": jobs.Ended, "Fallen": jobs.Fallen, "Lost": jobs.Lost, "Lasting": jobs.Lasting, "Slowly": jobs.Slowly, "Exact": jobs.Exact}

// waiting lists the pages of package waits.
var waiting = map[string]web.Page[kit.State]{
	"Answered": waits.Answered, "Guarded": waits.Guarded, "Ticked": waits.Ticked, "Typed": waits.Typed, "Timed": waits.Timed,
	"Served": waits.Served, "Loaded": waits.Loaded, "Delayed": waits.Delayed, "Apart": waits.Apart, "Crowded": waits.Crowded,
	"Busy": waits.Busy, "Pooled": waits.Pooled, "Crashed": waits.Crashed,
}

// moving lists those of the small pages that need things to pull, scroll and open.
var moving = []string{"Pulled", "Touched", "Held", "Link", "Wheel", "Dropped", "Opened", "Rich", "Scrolled", "Sized", "Measured"}

// acting lists those that have an editor, a dialog and buttons for what the computer can do.
var acting = []string{"Editor", "Dialogs", "Device"}

// drawing lists those that need canvases. Fitted has others.
var drawing = []string{"Drawn", "Board", "Filed", "Misdrawn", "Strange"}

// linked lists those that need all kinds of links, and room to scroll.
var linked = []string{"Moves", "Menu", "Visits", "Chat", "Anchors", "Links"}

func main() {
	err := errors.New("run replay build DIR, replay check FILE... or replay lines")
	switch args := os.Args[1:]; {
	case len(args) == 2 && args[0] == "build":
		err = write(args[1])
	case len(args) > 1 && args[0] == "check":
		err = check(args[1:])
	case len(args) == 1 && args[0] == "lines":
		err = lines()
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

// begins is the line before those that a page prints while its steps run. See lib.mjs in qa.
const begins = "replay begins"

func checkOne(name string) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	var trace struct {
		Page  string
		Zone  string // the time zone of the browser
		Steps []json.RawMessage
	}
	if err := json.Unmarshal(data, &trace); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if zone, err := time.LoadLocation(trace.Zone); err == nil {
		time.Local = zone
	}
	// What the page prints goes where println writes, so that the lines stay in order. Before
	// this line there is what the start-up code of all pages in this program has printed.
	out := os.Stdout
	os.Stdout = os.Stderr
	println(begins)
	runtime.GOMAXPROCS(1) // so goroutines go on in the same order as in a page
	switch trace.Page {
	case "conform":
		err = webtest.Replay(conform.Page, trace.Steps)
	case "lesson":
		err = webtest.Replay(lesson.Page, trace.Steps)
	case "home":
		err = webtest.Replay(home.Page, trace.Steps)
	case "Later":
		err = webtest.Replay(later.Page, trace.Steps)
	case "Links":
		err = webtest.Replay(later.Links, trace.Steps)
	case "Far":
		err = webtest.Replay(later.Far, trace.Steps)
	case "Printed":
		err = webtest.Replay(printed.Page, trace.Steps)
	case "Live":
		err = webtest.Replay(live.Page, trace.Steps)
	case "Logs":
		err = webtest.Replay(logs.Page, trace.Steps)
	case "Own":
		err = webtest.Replay(own.Page, trace.Steps)
	default:
		if page, ok := waiting[trace.Page]; ok {
			err = webtest.Replay(page, trace.Steps)
			break
		}
		page, ok := small[trace.Page]
		if !ok {
			page, ok = beside[trace.Page]
		}
		if !ok {
			return fmt.Errorf("%s: unknown page %q", name, trace.Page)
		}
		err = webtest.Replay(page, trace.Steps)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	fmt.Fprintf(out, "%s: %d steps are the same in Go\n", name, len(trace.Steps))
	return nil
}

// lines writes the calls that lead to each mistake, as the method Where of package
// pages does.
func lines() error {
	var out struct{ Stops, Late [][]string }
	for n := range stops.Panics {
		s := &checks.State{Count: n + 1}
		out.Stops = append(out.Stops, calls(func() { stops.Stop(s, new(web.Browser), web.Event{}) }))
	}
	out.Late = append(out.Late, calls(func() { late.Fail(new(checks.State), new(web.Browser), web.Event{}) }))
	return json.NewEncoder(os.Stdout).Encode(out)
}

// inner is what Go adds to the name of a function for one that stands in it.
var inner = regexp.MustCompile(`(\.func\d+|\.deferwrap\d+|-range\d+)(\.func\d+|\.\d+|-range\d+)*$`)

// calls runs f, which panics, and returns the calls in the packages of the test
// page that led there.
func calls(f func()) (list []string) {
	defer func() {
		if recover() == nil {
			return
		}
		pcs := make([]uintptr, 50)
		frames := runtime.CallersFrames(pcs[:runtime.Callers(0, pcs)])
		var before string
		for more := true; more; {
			var at runtime.Frame
			at, more = frames.Next()
			dir, name := path.Split(at.Function)
			// In Go, the body of a loop over a function finds out itself that the function goes
			// on too long. In page code, that is the piece of code that calls the body.
			late := before == "runtime.panicrangestate" && strings.Contains(name, "-range")
			before = at.Function
			if strings.Contains(dir, "/internal/conform/") && !late {
				pkg, _, _ := strings.Cut(name, ".")
				list = append(list, fmt.Sprintf("%s (%s%s/%s:%d)", inner.ReplaceAllString(name, ""), dir, pkg, path.Base(at.File), at.Line))
			}
		}
	}()
	f()
	return nil
}

// write writes the pages that check the translation.
func write(dir string) error {
	prog, err := emit.Load(".", conformPage, partsPages, jobPages, waitPages, brokenPage, laterPage, printedPage, logsPage, ownPage, livePage)
	if err != nil {
		return err
	}
	for name, opts := range map[string]emit.Options{"auto": {Trace: true}, "bundle": {Mode: emit.Bundle, Trace: true}, "readable": {Readable: true, Trace: true}} {
		out, err := prog.Page(conformPage, "Page", opts)
		if err != nil {
			return err
		}
		if err := writePage(dir, name, out, nil, "", ""); err != nil {
			return err
		}
	}
	for name, path := range map[string]string{"printed": printedPage, "logs": logsPage, "own": ownPage} {
		out, err := prog.Page(path, "Page", emit.Options{Mode: emit.Divided, Trace: true})
		if err != nil {
			return err
		}
		if err := writePage(dir, name, out, nil, `<p id="out"></p>`, ""); err != nil {
			return err
		}
	}
	part := func(path, name, to string, mode emit.Mode, nonce string) error {
		out, err := prog.Page(path, name, emit.Options{Mode: mode})
		if err != nil {
			return err
		}
		content := fields
		if name == "Usual" {
			content = usual
		} else if name == "Missed" {
			content = missed
		} else if name == "Astray" {
			content = astray
		} else if name == "Unheard" {
			content = unheard
		} else if path == livePage {
			content = wall
		} else if slices.Contains(acting, name) {
			content = acts + fields
		} else if slices.Contains(drawing, name) {
			content = boards + fields
			if name == "Drawn" {
				// The browser asks for this font before the page's code is there.
				content = `<b style="font-family: Block">x</b>` + content
			}
		} else if name == "Fitted" {
			content = fitted() + fields
		} else if slices.Contains(moving, name) {
			content = things + fields
		} else if slices.Contains(linked, name) {
			content = links + fields + room
		}
		return writePage(dir, "parts/"+to, out, "fetch", content, nonce)
	}
	for name := range small {
		if err := part(partsPages, name, name, emit.Auto, ""); err != nil {
			return err
		}
	}
	for name := range beside {
		if err := part(jobPages, name, name, emit.Auto, ""); err != nil {
			return err
		}
	}
	for name := range waiting {
		if err := part(waitPages, name, name, emit.Auto, ""); err != nil {
			return err
		}
	}
	return errors.Join(
		part(jobPages, "Lost", "Ruled", emit.Auto, "b25jZQ=="),
		part(brokenPage, "Page", "Broken", emit.Auto, ""),
		part(livePage, "Page", "Live", emit.Auto, ""),
		part(laterPage, "Page", "Later", emit.Divided, ""),
		part(laterPage, "Page", "Nonce", emit.Divided, "b25jZQ=="),
		part(laterPage, "Links", "Links", emit.Divided, ""),
		part(laterPage, "Far", "Far", emit.Divided, ""),
		part(laterPage, "Page", "Kept", emit.Divided, ""),
		part(laterPage, "Page", "KeptNonce", emit.Divided, "b25jZQ=="),
		part(laterPage, "Far", "KeptNew", emit.Divided, ""),
		part(jobPages, "Several", "KeptJob", emit.Auto, ""),
		offline(dir),
	)
}

// offline writes the file for Page.Offline.
func offline(dir string) error {
	w := httptest.NewRecorder()
	pages.Offline(w, httptest.NewRequest("GET", "/offline.js", nil))
	return os.WriteFile(filepath.Join(dir, "offline.js"), w.Body.Bytes(), 0o644)
}

// writePage writes a page for the address /name/, with the files that goweb build
// makes.
func writePage(dir, name string, out *emit.Output, data any, content, nonce string) error {
	dir = filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files, list := build.Files([]build.Page{{Name: "page", Code: out}})
	var err error
	if files[asset.ListName], err = json.Marshal(list); err != nil {
		return err
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	set, err := pages.Read(os.DirFS(dir), "/"+name+"/")
	if err != nil {
		return err
	}
	page, err := set.Page("page")
	if err != nil {
		return err
	}
	page.Report, page.Nonce, page.Trace = "/mistakes", nonce, true
	if strings.HasPrefix(name, "parts/Kept") {
		page.Offline = "/offline.js"
	}
	page.NoHints = !slices.Contains([]string{"parts/Usual", "parts/Missed", "parts/Astray", "parts/Unheard", "parts/Misdrawn", "parts/Search", "parts/Slowly"}, name) && os.Getenv("GOWEB_HINTS") == ""
	body, err := page.Body("conform", data)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.html"), fmt.Appendf(nil, html, page.Head(), content, body), 0o644)
}

// Without the style, some phones take two quick taps as a wish to zoom and forget
// the first one.
const html = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>html { touch-action: manipulation; }</style>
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
<input id="box" type="checkbox" value="tick"> <input id="chosen" type="file" multiple>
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

// boards has canvases, and pictures for them.
const boards = `
<style>
@font-face { font-family: Block; src: url(block.ttf); }
:root { --accent: #0a7; --face: bold 20px sans-serif; }
#styles { color: rgb(200, 0, 100); }
#wall { width: 600px; }
#board { width: 50%; border: 3px solid gray; padding: 5px 7px; touch-action: none; }
.small { width: 50px; }
</style>
<div><canvas id="shapes" width="300" height="200"></canvas> <canvas id="styles" width="300" height="150"></canvas>
<canvas id="words" width="300" height="200"></canvas> <canvas id="places" width="300" height="100"></canvas>
<canvas id="pictures" width="300" height="180"></canvas>
<canvas id="first" width="60" height="20"></canvas> <canvas id="second" width="60" height="20"></canvas> <canvas id="third" width="60" height="20"></canvas></div>
<img id="photo" src="photo.png" alt="" hidden> <img id="late" alt="" hidden>
<div id="wall"><canvas id="board" width="300" height="150">what it shows</canvas></div>
<canvas id="plain" width="200" height="80">what it shows</canvas>
`

// kinds are ways in which a canvas gets its size.
var kinds = []string{
	`<canvas width="200" height="100"></canvas>`,
	`<canvas width="200" height="100" style="width:320px;height:90px"></canvas>`,
	`<canvas width="300" height="150" style="width:100%"></canvas>`,
	`<canvas width="300" height="150" style="height:77px"></canvas>`,
	`<canvas width="640" height="200" style="max-width:100%"></canvas>`,
	`<canvas width="640" height="200" style="max-width:100%;height:auto"></canvas>`,
	`<canvas width="300" height="150" style="width:100%;height:120px"></canvas>`,
	`<canvas width="200" height="100" style="border:3px solid;padding:7px 5px"></canvas>`,
	`<canvas width="300" height="150" style="box-sizing:border-box;border:3px solid;padding:7px 5px;width:100%"></canvas>`,
	`<canvas width="200" height="100" style="box-sizing:border-box;border:3px solid;padding:7px 5px"></canvas>`,
	`<canvas width="200" height="100" style="box-sizing:border-box;border:3px solid;padding:7px 5px;width:50%;height:130px"></canvas>`,
	`<div style="display:flex;align-items:flex-start"><canvas width="200" height="100" style="flex:none"></canvas><p>text beside it that is long enough to need the room</p></div>`,
	`<div style="display:flex;height:80px"><canvas width="200" height="100"></canvas><p>text</p></div>`,
	`<div style="display:flex;align-items:flex-start"><canvas width="200" height="100" style="flex:1;min-width:0"></canvas><p>text</p></div>`,
	`<div style="display:grid;grid-template-columns:1fr 2fr"><canvas width="200" height="100" style="width:100%;height:100%"></canvas><p style="margin:0;height:130px">text</p></div>`,
	`<div style="position:relative;height:110px;width:70%"><canvas style="position:absolute;inset:0;top:0;left:0;width:100%;height:100%"></canvas></div>`,
	`<canvas width="250" height="60" style="display:block;margin:0 auto"></canvas>`,
	`<canvas></canvas>`,
	`<div class="later" hidden><canvas width="300" height="150" style="width:100%"></canvas></div>`,
	`<details class="later"><summary>more</summary><canvas width="210" height="90"></canvas></details>`,
	`<div style="height:300px"><canvas width="200" height="100" style="transform:scale(1.5) rotate(10deg);transform-origin:0 0"></canvas></div>`,
	`<span style="display:inline-block;border:1px solid"><canvas width="180" height="70"></canvas></span>`,
	`<table><tr><td><canvas width="180" height="70"></canvas><td>text</table>`,
	`<div style="float:left;width:45.3%"><canvas width="400" height="100" style="width:100%;display:block"></canvas></div><div style="clear:both"></div>`,
	`<canvas width="100" height="50" style="min-width:240px"></canvas>`,
	`<canvas width="1200" height="60" style="width:100%"></canvas>`,
	`<canvas width="300" height="150" style="width:60%;aspect-ratio:3"></canvas>`,
	`<canvas width="230" height="100" style="width:max-content"></canvas>`,
	`<div style="height:200px"><canvas width="300" height="150" style="height:40%"></canvas></div>`,
	`<div style="display:flex;flex-direction:column"><canvas width="200" height="60"></canvas></div>`,
	`<div style="display:flex;flex-direction:column;align-items:center"><canvas width="200" height="60" style="max-width:100%"></canvas></div>`,
	`<canvas width="200" height="60" style="display:block !important;width:auto"></canvas>`,
	`<canvas width="200" height="60" style="zoom:1.5"></canvas>`,
	`<canvas width="13" height="600" style="width:13px"></canvas>`,
}

// fitted has a canvas of each kind twice. Nobody draws into the second one, so it shows
// how large both should be.
func fitted() string {
	var s strings.Builder
	s.WriteString(`<div id="wall" style="width: 900px">`)
	for i, kind := range kinds {
		for _, id := range []string{"fit", "same"} {
			fmt.Fprintf(&s, "<div>%s</div>\n", strings.Replace(kind, "<canvas", fmt.Sprintf(`<canvas id="%s%d"`, id, i), 1))
		}
	}
	s.WriteString("</div>\n")
	return s.String()
}

// things can be pulled, scrolled and opened.
const things = `
<style>
#area { position: relative; width: 200px; height: 100px; border: 10px solid gray; touch-action: none; }
#area.small { width: 100px; }
#spot { position: absolute; left: 20px; top: 20px; width: 50px; height: 50px; background: gray; }
#pane { width: 120px; height: 60px; overflow: scroll; }
#tall { width: 400px; height: 500px; }
#done { width: 200px; background: silver; }
</style>
<div id="area"><b id="spot">spot</b></div>
<div id="pane"><div id="tall"></div></div>
<ul id="cards"><li id="one" draggable="true">One</li><li draggable="true">Two</li></ul>
<div id="done"><p id="last">Last</p> <input id="note"> <input id="attach" type="file"></div>
<p><a id="more" href="../Elements/">More</a> <a id="jump" href="#tall">Jump</a> <a id="mail" href="mailto:ann@shop.example">Mail</a>
<svg id="picture" width="50" height="20" viewBox="0 0 50 20"><a id="drawn" href="../Elements/"><text id="word" y="15">Drawn</text></a></svg></p>
<details id="details"><summary id="summary">More</summary>Text</details>
<dialog id="dialog"><form method="dialog"><button id="yes" value="yes">Yes</button></form></dialog>
<div id="popover" popover="manual">Popover</div>
<div id="rich" contenteditable>text</div>
`

// acts is for the pages of parts/editor.go.
const acts = `
<div id="editor" aria-label="Note" style="min-height: 2em"></div>
<p id="looks"><button id="bold" value="strong">strong</button> <button value="em">em</button> <button value="u">u</button> <button value="s">s</button> <button value="h2">h2</button> <button value="h3">h3</button> <button value="ul">ul</button> <button value="ol">ol</button> <button value="plain">plain</button> <button value="undo">undo</button> <button value="redo">redo</button> <button value="set">set</button></p>
<form id="leads"><input id="address" name="address"> <button id="lead">Link</button></form>
<pre id="text"></pre><p id="on"></p><pre id="plain"></pre><div id="shown"></div>
<p><button id="emoji">emoji</button> <button id="all">all</button> <button id="check">check</button></p>
<dialog id="dialog"><form method="dialog"><button id="yes" value="yes">Yes</button></form><button id="shut">Shut</button></dialog>
<div id="area">area</div>
<p id="does"><button value="locate">locate</button> <button value="follow">follow</button> <button value="unfollow">unfollow</button> <button value="ask">ask</button> <button value="notify">notify</button> <button value="share">share</button> <button value="paste">paste</button> <button value="print">print</button> <button value="full">full</button> <button value="small">small</button> <button value="awake">awake</button> <button value="asleep">asleep</button> <button value="save">save</button> <button value="tell">tell</button> <button value="deaf">deaf</button></p>
`

// wall is for the page of package live.
const wall = `
<style>#area { width: 300px; height: 60px; background: silver; } #list { position: relative; height: 300px; touch-action: none; } #list li { position: absolute; padding: 20px; background: gold; }</style>
<div id="area">Tap here</div>
<ul id="list"></ul>
<p id="note" hidden>No connection</p>
<button id="button">Leave</button>
`

// links has those that page code can answer, and those that belong to the browser.
const links = `
<nav id="links">
<a id="shoes" href="/shoes?size=L#top">Shoes</a> <a id="near" href="?size=M"><b id="word">Near</b></a> <a id="same" href="">Same</a>
<a id="self" href="/self" target="_self">Self</a> <a id="odd%" href="/%?%#%">Odd</a>
<a id="place" href="#list">Place</a> <a id="start" href="#">Start</a> <a id="tab" href="/shoes" target="_blank">Tab</a>
<a id="file" href="reply.json" download>File</a> <a id="mail" href="mailto:shop@shop.example">Mail</a>
<a id="away" href="https://other.example/shoes">Away</a> <a id="nowhere">Nowhere</a>
<span contenteditable><a id="written" href="/shoes">Written</a></span>
<map name="map"><area id="corner" href="/corner" shape="default"></map>
<svg width="50" height="20" viewBox="0 0 50 20"><a id="drawn" href="/shoes"><text id="letters" y="15">Drawn</text></a></svg>
</nav>
<a id="outside" href="/outside">Outside</a>
`

// room lets a page scroll, and its list, too.
const room = `<div id="room" style="height: 3000px"></div><p id="end">End</p>
<style>#list { height: 60px; overflow: auto; }</style>`

// usual is for the page that makes the usual mistakes.
const usual = `
<p><button id="double">A</button> <button id="double">B</button> <progress id="bar" max="7"></progress></p>
<form id="new"><input id="thing"> <button id="add">Add</button></form>
<form id="other"><input name="named"> <input class="nameless"> <input id="heard"> <input readonly> <button id="help">Help</button></form>
<p><input type="checkbox" id="tick"> <input type="number" id="many">
<select id="choice"><option>one<option>two</select> <textarea id="long"></textarea></p>
<form id="photos"><input type="file" name="photo" id="photo"> <button id="upload">Upload</button></form>
<p><input type="file" id="picture"></p>
<p id="styled" hidden>Not here</p>
<p id="flexible">Still here</p>
<dialog id="dialog" hidden>Not open</dialog>
<ul id="list"></ul>
<style>#styled { display: none; } #flexible { display: flex; }</style>
`

// astray is for the page that gives itself addresses which lead nobody back to it.
const astray = `
<p id="others"><a href="#menu">Menu</a> <a href="?page=2">Page 2</a> <a href="/parts/Usual/">Another page</a> <a href="mailto:shop@shop.example">Mail</a></p>
<p id="menu"><a id="next" hx-boost="true" href="next">Next</a> <a id="help" href="help.html">Help</a></p>
<p><input id="words"> <select id="kind">
<option value="">None</option> <option value="?kind=tea#50% off">Tea</option> <option value='?kind="tea"'>In quotation marks</option>
<option value="https://shop.example/tea">Another website</option> <option value="/parts/Elements">Another page</option>
<option value="/parts/nowhere/2?kind=tea">Nowhere</option> <option value="/parts/moved">Moved</option> <option value="/parts/newer">Newer</option> <option value="/parts/Astray">Here</option>
</select></p>
<p id="gone" hidden>Gone</p>
`

// unheard is for the page whose server makes mistakes.
const unheard = `
<p><input id="words"></p>
<ul id="list"></ul>
`

// missed is for the page that waits for events in the wrong places.
const missed = `
<p><a id="away" href="../Elements/">Away</a> <a href="../Elements/"><b id="word">word</b></a> <a id="top" href="#">Top</a>
<span hx-boost="true"><a id="boosted" href="../Elements/">Boosted</a></span> <a id="fill" href="#">Fill</a>
<a id="place" href="#list">Place</a> <a id="tab" href="../Elements/" target="_blank">Tab</a> <a id="file" href="reply.json" download>File</a> <a id="mail" href="mailto:shop@shop.example">Mail</a></p>
<div id="sheet"></div>
<ul id="rows"></ul>
<div id="board" tabindex="0" style="touch-action: none; overflow: auto">Board</div>
<p id="within"><input id="inside"></p>
<p id="both"><a href="#list">Link</a> <input type="checkbox"></p>
<ul id="cards"><li draggable="true">Card</li></ul>
<details id="more"><summary>More</summary>Text</details>
<dialog id="dialog">Dialog</dialog>
<p id="choices"><a href="#list">Link</a> <input type="checkbox"></p>
`

// odd has fields that browsers don't show as the page says, in all possible ways.
// Its lines are short, so that the page is not wider than the screen of a phone.
const odd = `<pre id="odd">
<input type="number" value="abc">
<input type="range">
<input type="range" min="0" max="10" step="4" value="50">
<input type="color"> <input type="color" value="red">
<input type="date" value="soon">
<input type="time" value="10:00:00.000">
<input type="datetime-local" value="2026-01-01 10:00:00">
<input type="email" value=" a@b.example ">
<input type="nonsense" value="x">
<input value="two&#10;lines">
<input type="checkbox"> <input type="radio" name="odd" checked> <input type="radio" name="odd" checked>
<select><option>a<option>b</select> <select><option disabled>a<option>b</select> <select><optgroup disabled><option>a</optgroup><option>b</select>
<select><option selected>a<option selected>b<option>c</select> <select size="3"><option>a<option>b</select> <select></select>
<textarea>
&#13;
b</textarea></pre>
`
