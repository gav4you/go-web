// Command WEB-012-large-app shows how much of a large program Go Web accepts, function by function, what is in
// the way of the rest, and whether what it accepts gives the same results as Go. The program has to be one that
// already runs in browsers as Go's own WebAssembly.
//
//	go run . -app DIR ./cmd/app             ask about the program that ./cmd/app starts, in the module in DIR
//	go run . -app DIR -out FILE ./cmd/app   also write every refusal, with its file, line and function
//	go run . -app DIR -run ./cmd/app        also run what is accepted, with Go and with Node.js
//	go run . -goweb DIR …                   ask the platform in DIR, such as another copy of the repository
//	go run .                                do all of that with the small program in _sample
//
// Nothing is written into DIR.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	app := flag.String("app", "", "the module of the program. Without it, the one in _sample, whose result is known")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	out := flag.String("out", "", "write every refusal into this file")
	run := flag.Bool("run", false, "also run what is accepted")
	flag.Parse()
	var err error
	if *app == "" {
		err = sample(*goweb)
	} else if flag.NArg() == 0 {
		err = fmt.Errorf("name the package that starts the program, such as ./cmd/app")
	} else {
		err = ask(*goweb, *app, flag.Args(), *out, *run)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func ask(goweb, dir string, packages []string, out string, run bool) error {
	work, err := os.MkdirTemp("", "WEB-012")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	a, err := newApp(work, goweb, dir, packages)
	if err != nil {
		return err
	}
	if err := a.ask(); err != nil {
		return err
	}
	fmt.Print(a.summary())
	bad := 0
	if run {
		text, n, err := a.compare(nil)
		if err != nil {
			return err
		}
		fmt.Print(text)
		bad = n
	}
	if out != "" {
		if err := write(out, a.details()); err != nil {
			return err
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d functions give other results than Go. With -out, they are named", bad)
	}
	return nil
}
