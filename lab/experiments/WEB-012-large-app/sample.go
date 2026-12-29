package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// known is what has to come out for the program in _sample.
var known = map[string]string{
	"clock.Text":     "calls", // it can't be used because of the start-up code of its package
	"clock.Unit":     "calls",
	"main.main":      "calls",
	"layer.Title":    "own",
	"words.Count":    "yes, " + right,
	"words.Last":     "own",
	"words.List.Add": "yes, " + right,
	"words.Share":    "yes, " + right,
	"words.Greeting": "yes, " + limited,
	"words.Size":     "own",
	"words.Before":   "own",
	"words.Initial":  "calls",
}

// sample asks about the program in _sample, and compares the answers with what is known. Then a function in it
// changes for Go alone, which has to be found.
func sample(goweb string) error {
	for _, mistake := range []bool{false, true} {
		work, err := os.MkdirTemp("", "WEB-012")
		if err != nil {
			return err
		}
		defer os.RemoveAll(work)
		a, err := newApp(work, goweb, "_sample", []string{"./cmd/app"})
		if err != nil {
			return err
		}
		if err := a.ask(); err != nil {
			return err
		}
		var alter func() error
		if mistake {
			alter = func() error {
				file := filepath.Join(a.dir, "words", "words.go")
				text, err := os.ReadFile(file)
				if err != nil {
					return err
				}
				changed := strings.Replace(string(text), "len(w) > 1", "len(w) > 0", 1)
				if changed == string(text) {
					return errors.New("there is nothing to change in words.go")
				}
				return write(file, changed)
			}
		}
		text, bad, err := a.compare(alter)
		if err != nil {
			return err
		}
		if !mistake {
			fmt.Print(a.summary(), text, "\n")
		}
		for _, f := range a.functions {
			name := f.pkg.name + "." + f.name
			got, want := f.state(), known[name]
			if f.result != "" {
				got += ", " + f.result
			}
			if mistake && name == "words.Count" {
				want = "yes, " + wrong
				fmt.Printf("One letter of words.Count is changed for Go alone, and it is %s in %s\n", f.result, f.detail)
			}
			if got != want {
				return fmt.Errorf("%s has to be %q, and is %q. %s", name, want, got, f.detail)
			}
		}
		if len(a.functions) != len(known) || (bad > 0) != mistake {
			return fmt.Errorf("%d functions, and %d wrong", len(a.functions), bad)
		}
	}
	fmt.Println("All of it is as it has to be.")
	return nil
}
