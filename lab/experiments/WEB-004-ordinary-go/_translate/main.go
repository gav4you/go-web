// Command translate asks the Go Web Platform to turn pages into JavaScript. Its input is a request as
// JSON. It writes a line of JSON for each page as soon as that page is done, so that everybody knows
// how far it came if it crashes or takes too long.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"PLATFORM/emit"
)

// The same types are in translate.go.
type request struct {
	Dir    string // the module
	Driver string // takes the place of the platform's code for the browser
	Pages  []page
}

type page struct {
	Path string // the package
	Var  string // the variable
	File string // where the JavaScript goes, if somebody wants it
}

type reply struct{ Refused []string }

func main() {
	var ask request
	if err := json.NewDecoder(os.Stdin).Decode(&ask); err != nil {
		fail(err)
	}
	var paths []string
	for _, p := range ask.Pages {
		if len(paths) == 0 || paths[len(paths)-1] != p.Path {
			paths = append(paths, p.Path)
		}
	}
	prog, err := emit.Load(ask.Dir, paths...)
	if err != nil {
		if len(ask.Pages) == 1 {
			answer(err)
			return
		}
		fail(err)
	}
	for _, p := range ask.Pages {
		code, err := translate(prog, p, ask.Driver)
		if err == nil && p.File != "" {
			err = os.WriteFile(p.File, []byte(code), 0o644)
		}
		answer(err)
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

func answer(err error) {
	var r reply
	var list emit.Errors
	if errors.As(err, &list) {
		for _, e := range list {
			r.Refused = append(r.Refused, e.Msg)
		}
	} else if err != nil {
		r.Refused = []string{err.Error()}
	}
	json.NewEncoder(os.Stdout).Encode(r)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
