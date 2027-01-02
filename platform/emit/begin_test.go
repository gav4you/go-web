package emit

import (
	"fmt"
	"math/rand/v2"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// Packages start in the order in which Go starts them, so they may share what they change.
// Go itself says which order that is, for a program with packages that import each other by
// chance, and some of which have nothing to start.
func TestBegins(t *testing.T) {
	for seed := range uint64(4) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			roll := rand.New(rand.NewPCG(seed, 1)).IntN
			var names []string
			for len(names) < 50 {
				name := string("abcz"[roll(4)]) + []string{"", "", "b", "-a", ".b", "_a", "+b"}[roll(7)]
				if len(names) > 0 && roll(3) == 0 {
					name = names[roll(len(names))] + "/" + name
				}
				if !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
			use := func(list []int) (imports, calls string) {
				for _, i := range list {
					imports += fmt.Sprintf("p%d %q\n", i, "site/"+names[i])
					calls += fmt.Sprintf("p%d.Use()\n", i)
				}
				return imports, "\nfunc Use() {\n" + calls + "}\n"
			}
			files := []string{"said/said.go", "package said\n\nfunc Add(name string) int {\n\tprintln(name)\n\treturn 1\n}\n"}
			for i, name := range names {
				var list []int
				for j := range i {
					if roll(i) < 3 {
						list = append(list, j)
					}
				}
				imports, calls := use(list)
				start := ""
				switch roll(5) {
				case 0:
					start = fmt.Sprintf("func init() { said.Add(%q) }", name)
				case 1, 2:
					start = fmt.Sprintf("var _ = said.Add(%q)", name)
				case 3: // Go has these values ready from the beginning
					start = "var List = []string{\"a\"}\n\nvar Size = size()\n\nfunc size() int { return 3 }"
				case 4:
					start = "var Table = map[string]int{\"a\": 1}"
				}
				if strings.Contains(start, "said") {
					imports += "\"site/said\"\n"
				}
				for _, path := range []string{"fmt", "strings", "time", "errors", "net/url", "sort", "io"} {
					if roll(12) == 0 {
						imports += "_ \"" + path + "\"\n"
					}
				}
				files = append(files, name+"/x.go", "package x\n\nimport (\n"+imports+")\n\n"+start+"\n"+calls)
			}
			imports, calls := use([]int{45, 46, 47, 48, 49, 30, 20, 10})
			dir := module(t, "1.26", append(files,
				"site.go", "package site\n\nimport (\n"+imports+"\n\""+WebPath+"\"\n)\n\ntype S struct{}\n\nvar Page = web.Page[S]{Open: Open}\n\nfunc Open(s *S, b *web.Browser, start web.Start) { Use() }\n"+calls,
				"cmd/main.go", "package main\n\nimport \"site\"\n\nfunc main() { site.Use() }\n")...)
			prog, err := Load(dir, ".")
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("go", "run", "./cmd")
			cmd.Dir = dir
			text, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, text)
			}
			want := strings.Fields(string(text))
			got := slices.SortedFunc(slices.Values(want), func(a, b string) int { return prog.begins["site/"+a] - prog.begins["site/"+b] })
			if len(want) < 5 || !slices.Equal(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

// The names of the packages that one imports are in what the compiler makes of it, too.
func TestBeginner(t *testing.T) {
	b := &beginner{symbol: symbol("time")}
	for data, want := range map[string]bool{"": false, "x runtime..inittask": false, "runtime..inittask time..inittask": true, "errors..inittasktime..inittaskruntime..inittask": true, "time": false} {
		if got := b.starts([]byte(data), []string{"errors", "runtime"}); got != want {
			t.Errorf("%q: got %v", data, got)
		}
	}
	if got := symbol("example.com/a.b/c.d.e"); got != "example.com/a.b/c%2ed%2ee..inittask" {
		t.Errorf("got %q", got)
	}
}
