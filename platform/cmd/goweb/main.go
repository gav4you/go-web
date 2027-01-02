// Command goweb translates page code written in Go into JavaScript modules.
//
//	goweb build --out static ./landing   write the code of the pages in these packages
//	goweb where --out static error.txt   find the lines of Go in what a browser says about a mistake
//
// A Go server gives them out with package pages. In a project of your own, add
// the command to its go.mod with "go get -tool", and call it from a comment:
//
//	//go:generate go tool goweb build --out static ./landing
//
// The other commands are about the course site that comes with the platform. Run
// them in the platform's own directory.
//
//	goweb export --base /repo/ --out ./out/repo   write the site as plain files
//	goweb serve --addr 127.0.0.1:8080             serve it with the Go API
//	goweb preview --out ./out/repo                serve an export, files only
//	goweb rollback --out ./out/repo               put the previous export back
//	goweb report                                  show what each page downloads
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/api"
	"github.com/gav4you/go-web/platform/internal/build"
	"github.com/gav4you/go-web/platform/internal/client"
	"github.com/gav4you/go-web/platform/internal/export"
	"github.com/gav4you/go-web/platform/pages"
)

const usage = `goweb translates page code written in Go into JavaScript modules.

  goweb build --out static ./landing            write the code of the pages in these packages
  goweb where --out static error.txt            find the lines of Go in what a browser says about a mistake

The course site that comes with it:

  goweb export --base /repo/ --out ./out/repo   write the site as plain files
  goweb serve --addr 127.0.0.1:8080             serve it with the Go API
  goweb preview --out ./out/repo                serve an export, files only
  goweb rollback --out ./out/repo               put the previous export back
  goweb report                                  show what each page downloads

Run "goweb <command> -h" for the options of a command.
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "goweb:", err)
		}
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return flag.ErrHelp
	}
	flags := flag.NewFlagSet("goweb "+args[0], flag.ContinueOnError)
	opts := client.Options{}
	code := func() {
		flags.BoolVar(&opts.Readable, "readable", false, "keep names and line breaks in the page code")
		flags.Func("delivery", "auto (default) or bundle, to put all page code into the opening download", func(s string) error {
			switch s {
			case "auto":
				opts.Mode = emit.Auto
			case "bundle":
				opts.Mode = emit.Bundle
			default:
				return errors.New("choose auto or bundle")
			}
			return nil
		})
	}
	site := func() {
		flags.StringVar(&opts.Base, "base", "/", "path that the site lives under")
		flags.IntVar(&opts.Courses, "courses", 3, "number of courses")
		flags.BoolVar(&opts.Trace, "trace", false, "report every step of the page code, for tests")
		code()
	}
	parse := func() error {
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if most := map[string]int{"build": flags.NArg(), "where": 1}[args[0]]; flags.NArg() > most {
			return fmt.Errorf("unexpected argument %q", flags.Arg(most))
		}
		return nil
	}
	switch args[0] {
	case "build":
		dir := flags.String("out", "", "directory to write to")
		check := flags.Bool("check", false, "write nothing, and fail if the directory doesn't fit the page code")
		keep := flags.Int("keep", 30, "for how many days to keep the files of the last commit after new ones took their place, because open pages may still ask for them")
		code()
		if err := parse(); err != nil {
			return err
		}
		if *dir == "" {
			return errors.New("say where to write to, with --out")
		}
		all, err := build.Pages(".", emit.Options{Mode: opts.Mode, Readable: opts.Readable}, flags.Args()...)
		if err != nil {
			return err
		}
		if *check {
			return build.Check(*dir, all)
		}
		list, err := build.Write(*dir, all, *keep)
		if err != nil {
			return err
		}
		for _, p := range all {
			for _, m := range p.Code.Modules {
				name, when := p.Name, "when the page opens"
				if m.Name != "" {
					name, when = p.Name+"-"+strings.TrimPrefix(m.Name, emit.JobName), "with the first "+strings.Join(m.Events, " or ")
				}
				fmt.Fprintf(out, "%-20s %6d bytes, %5d compressed, %s\n", name, len(m.Code), emit.Compressed(m.Code), when)
			}
		}
		if n := len(list.Earlier); n > 0 {
			fmt.Fprintf(out, "kept for pages that are still open: %d of earlier versions\n", n)
		}
		for _, place := range build.Secrets(all) {
			fmt.Fprintf(os.Stderr, "warning: every visitor can read the password or the private key in %s, because page code uses it\n", place)
		}
		return nil
	case "where":
		dir := flags.String("out", "", "directory that goweb build wrote to")
		flags.Usage = func() {
			fmt.Fprint(flags.Output(), "Usage: goweb where --out static [file]\n\nIt reads the file, or what is typed or pasted until Ctrl+D (Windows: Ctrl+Z and Enter).\n")
			flags.PrintDefaults()
		}
		if err := parse(); err != nil {
			return err
		}
		set, err := pages.Read(os.DirFS(*dir), "/")
		if err != nil {
			return err
		}
		from := os.Stdin
		if name := flags.Arg(0); name != "" {
			if from, err = os.Open(name); err != nil {
				return err
			}
			defer from.Close()
		}
		text, err := io.ReadAll(from)
		if err != nil {
			return err
		}
		_, err = io.WriteString(out, set.Where(string(text)))
		return err
	case "export":
		dir := flags.String("out", "", "directory to write to")
		site()
		if err := parse(); err != nil {
			return err
		}
		s, err := demo(opts)
		if err != nil {
			return err
		}
		m, err := export.Site(s, *dir)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "release %s: %d files in %s, %d kept from earlier releases\nmanifest: %s\n", m.Release, len(m.Files), *dir, kept(m), export.ManifestFile(filepath.Clean(*dir)))
		return nil
	case "rollback":
		dir := flags.String("out", "", "directory of the export")
		if err := parse(); err != nil {
			return err
		}
		m, err := export.Rollback(*dir)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "release %s is back, %d files kept from other releases\n", m.Release, kept(m))
		return nil
	case "serve":
		addr := flags.String("addr", "127.0.0.1:8080", "address to listen on")
		site()
		if err := parse(); err != nil {
			return err
		}
		opts.Native = true
		s, err := demo(opts)
		if err != nil {
			return err
		}
		return listen(*addr, s.Options.Base, api.Handler(s, new(api.Store)), out)
	case "preview":
		dir := flags.String("out", "", "directory of the export")
		addr := flags.String("addr", "127.0.0.1:8081", "address to listen on")
		if err := parse(); err != nil {
			return err
		}
		m, err := export.ReadManifest(filepath.Clean(*dir))
		if err != nil {
			return err
		}
		return listen(*addr, m.Base, export.Files(*dir, m.Base), out)
	case "report":
		site()
		native := flags.Bool("native", false, "pages for the native server")
		long := flags.Bool("parts", false, "list every part of every module, and why it is there")
		if err := parse(); err != nil {
			return err
		}
		opts.Native = *native
		s, err := demo(opts)
		if err != nil {
			return err
		}
		return s.Report(out, *long)
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	}
	return fmt.Errorf("unknown command %q; run goweb help", args[0])
}

func kept(m *export.Manifest) int {
	n := 0
	for _, r := range m.Earlier {
		n += len(r.Files)
	}
	return n
}

// demo makes the course site.
func demo(opts client.Options) (*client.Site, error) {
	prog, err := emit.Load(".", client.Sources...)
	if err != nil {
		return nil, err
	}
	return client.New(prog, opts)
}

// listen serves until the program is interrupted.
func listen(addr, base string, h http.Handler, out io.Writer) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if host, _, err := net.SplitHostPort(l.Addr().String()); err == nil {
		if ip := net.ParseIP(host); ip != nil && !ip.IsLoopback() {
			fmt.Fprintln(out, "warning: other computers can reach this server, and it knows no accounts")
		}
	}
	fmt.Fprintf(out, "open http://%s%s\n", strings.Replace(l.Addr().String(), "[::]", "localhost", 1), base)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s := api.Server("", h)
	failed := make(chan error, 1)
	go func() { failed <- s.Serve(l) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.Shutdown(end)
}
