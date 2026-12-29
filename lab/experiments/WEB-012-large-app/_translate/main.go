// Command translate asks the Go Web Platform about many pages of one program. Its input is a request as JSON,
// and it writes a line of JSON for each page.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"PLATFORM/emit"
)

// The same types are in app.go.
type request struct {
	Dir      string // the module
	Packages []string
	Driver   string // takes the place of the platform's code for the browser
	Pages    []page
}

type page struct {
	Path string // the package
	Var  string // the variable
	File string // where the JavaScript goes, if somebody wants it
}

type refusal struct {
	File string
	Line int
	Why  string
}

type reply struct{ Refused []refusal }

func main() {
	var ask request
	if err := json.NewDecoder(os.Stdin).Decode(&ask); err != nil {
		fail(err)
	}
	prog, err := emit.Load(ask.Dir, ask.Packages...)
	if err != nil {
		fail(err)
	}
	out := json.NewEncoder(os.Stdout)
	for _, p := range ask.Pages {
		var r reply
		code, err := translate(prog, p, ask.Driver)
		if err == nil && p.File != "" {
			if err := os.WriteFile(p.File, []byte(code), 0o644); err != nil {
				fail(err)
			}
		}
		var list emit.Errors
		var one *emit.Error
		switch {
		case errors.As(err, &list):
			for _, e := range list {
				r.Refused = append(r.Refused, refusal{e.Pos.Filename, e.Pos.Line, e.Msg})
			}
		case errors.As(err, &one):
			r.Refused = []refusal{{one.Pos.Filename, one.Pos.Line, one.Msg}}
		case err != nil:
			r.Refused = []refusal{{Why: err.Error()}}
		}
		if err := out.Encode(r); err != nil {
			fail(err)
		}
	}
}

func translate(prog *emit.Program, p page, driver string) (code string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("the translator crashes: %v", r)
		}
	}()
	out, err := prog.Page(p.Path, p.Var, emit.Options{Browser: driver, Readable: true, Mode: emit.Bundle})
	if err != nil {
		return "", err
	}
	return out.Modules[0].Code, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
