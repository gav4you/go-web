// Command replay is the Go side of the browser tests in qa.
//
//	replay build DIR      write the test page that checks the translation, in
//	                      three versions: auto, bundle and readable
//	replay check FILE...  run what a browser recorded again in Go and compare
//
// A recorded file is {"page": "lesson", "steps": [...]}, see package webtest.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/emit"
	conform "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform/page"
	home "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/home/page"
	lesson "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson/page"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web/webtest"
)

const conformPage = "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform/page"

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
	default:
		err = fmt.Errorf("unknown page %q", trace.Page)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	fmt.Printf("%s: %d steps are the same in Go\n", name, len(trace.Steps))
	return nil
}

// build writes the page that checks the translation.
func build(dir string) error {
	prog, err := emit.Load(".", conformPage)
	if err != nil {
		return err
	}
	for name, opts := range map[string]emit.Options{"auto": {}, "bundle": {Mode: emit.Bundle}, "readable": {Readable: true}} {
		out, err := prog.Page(conformPage, "Page", opts)
		if err != nil {
			return err
		}
		to := filepath.Join(dir, name)
		if err := os.MkdirAll(to, 0o755); err != nil {
			return err
		}
		modules := map[string][2]string{}
		for _, m := range out.Modules {
			file := "page.js"
			if m.Name != "" {
				file = m.Name + ".js"
				modules[m.Name] = [2]string{file, ""}
			}
			if err := os.WriteFile(filepath.Join(to, file), []byte(m.Code), 0o644); err != nil {
				return err
			}
		}
		config, err := json.Marshal(map[string]any{"key": "conform", "modules": modules, "trace": true})
		if err != nil {
			return err
		}
		page := strings.Replace(html, "CONFIG", string(config), 1)
		if err := os.WriteFile(filepath.Join(to, "index.html"), []byte(page), 0o644); err != nil {
			return err
		}
	}
	return nil
}

const html = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<title>Translation checks</title>
<p id="out"></p>
<p id="goweb-stopped" hidden>stopped</p>
<script type="application/json" id="goweb">CONFIG</script>
<script type="application/json" id="goweb-data">data</script>
<script type="module" src="page.js"></script>
</html>
`
