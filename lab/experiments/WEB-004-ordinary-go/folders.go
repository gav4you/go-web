package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Some of Go's own tests are programs with several packages: test.go says "// rundir", and each package
// is in the folder test.dir. A package of one file has the file's name, and the others ask for it as "./name".

// severalPackages reads these tests. The packages besides prog come back by their place below programs.
func severalPackages() (tests []*test, packages map[string]string, err error) {
	root, err := command(".", nil, "go", "env", "GOROOT")
	if err != nil {
		return nil, nil, err
	}
	folder := filepath.Join(strings.TrimSpace(root), "test")
	packages = map[string]string{}
	err = filepath.WalkDir(folder, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".go" {
			return err
		}
		text, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		first, _, _ := strings.Cut(string(text), "\n")
		if kind, _, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(first, "// ")), " "); kind != "rundir" && kind != "buildrundir" {
			return nil
		}
		files, err := filepath.Glob(strings.TrimSuffix(file, ".go") + ".dir/*.go")
		if err != nil {
			return err
		}
		name, err := filepath.Rel(folder, file)
		if err != nil {
			return err
		}
		t := &test{name: filepath.ToSlash(name)}
		place := folderOf(len(tests))
		path := "example.test/programs/" + place + "/"
		folders := map[string]string{} // of each package, by its name
		for _, file := range files {
			text, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			// Instructions to the linker name packages in another way.
			code := strings.ReplaceAll(string(text), " test/", " "+path)
			set := token.NewFileSet()
			f, err := parser.ParseFile(set, file, code, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for _, s := range slices.Backward(f.Imports) {
				from, _ := strconv.Unquote(s.Path.Value)
				if to := strings.TrimPrefix(strings.TrimPrefix(from, "./"), "test/"); to != from {
					start, end := set.Position(s.Path.Pos()).Offset, set.Position(s.Path.End()).Offset
					code = code[:start] + strconv.Quote(path+to) + code[end:]
				}
			}
			base := filepath.Base(file)
			if f.Name.Name != "main" {
				if folders[f.Name.Name] == "" {
					folders[f.Name.Name] = strings.TrimSuffix(base, ".go")
				}
				packages[place+"/"+folders[f.Name.Name]+"/"+base] = code
				continue
			}
			prog, err := asPackage(file, []byte(code))
			if err != nil {
				return err
			}
			if slices.ContainsFunc(f.Decls, isMain) {
				t.code = prog
			} else {
				rest, _, _ := strings.Cut(prog, goWebRun)
				packages[place+"/prog/"+base] = rest
			}
		}
		if t.code != "" {
			tests = append(tests, t)
		}
		return nil
	})
	return tests, packages, err
}

func isMain(d ast.Decl) bool {
	f, ok := d.(*ast.FuncDecl)
	return ok && f.Recv == nil && f.Name.Name == "main"
}

func (r *result) folders(p *platform, part, dir string) error {
	tests, packages, err := severalPackages()
	if err != nil {
		return err
	}
	for file, text := range packages {
		if err := write(filepath.Join(dir, "programs", file), text); err != nil {
			return err
		}
	}
	err = p.compareIn(dir, "1.26", tests)
	fmt.Fprintf(&r.text, "\nGo's own tests with several packages: %d programs\n", len(tests))
	r.add(part, tests)
	for _, t := range tests {
		r.unusual(t)
	}
	return err
}
