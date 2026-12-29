// Command between stands in for the go command while Go Web translates random pages.
//
// Go Web lists packages with -export, so Go would compile every page to WebAssembly, and that would take more
// than half of the time of a comparison. Go Web only needs that for the standard library, because it reads the
// types of all other packages from their source. So this compiles nothing else.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func main() {
	// This program is in the first folder of PATH, and the real go command comes after it.
	_, path, _ := strings.Cut(os.Getenv("PATH"), string(os.PathListSeparator))
	os.Setenv("PATH", path)
	args := os.Args[1:]
	i := slices.Index(args, "-export")
	if i < 0 || args[0] != "list" {
		os.Stdout.Write(run(args))
		return
	}
	list := read(run(slices.Delete(slices.Clone(args), i, i+1)))
	args = []string{"list", "-export", "-json=ImportPath,Export", "--"}
	for _, p := range list {
		if p["Standard"] == true {
			args = append(args, p["ImportPath"].(string))
		}
	}
	files := map[any]any{}
	if args[len(args)-1] != "--" { // without a name, go list would take the package of this folder
		for _, p := range read(run(args)) {
			files[p["ImportPath"]] = p["Export"]
		}
	}
	out := json.NewEncoder(os.Stdout)
	for _, p := range list {
		if file := files[p["ImportPath"]]; file != nil {
			p["Export"] = file
		}
		check(out.Encode(p))
	}
}

// run returns what the real go command prints. If that fails, this program ends in the same way.
func run(args []string) []byte {
	cmd := exec.Command("go", args...)
	cmd.Stderr = os.Stderr
	text, err := cmd.Output()
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		os.Exit(exit.ExitCode())
	}
	check(err)
	return text
}

// read reads what go list prints: one package after the other.
func read(text []byte) (list []map[string]any) {
	for in := json.NewDecoder(bytes.NewReader(text)); ; {
		var p map[string]any
		err := in.Decode(&p)
		if errors.Is(err, io.EOF) {
			return list
		}
		check(err)
		list = append(list, p)
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
