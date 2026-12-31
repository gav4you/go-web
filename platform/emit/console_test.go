package emit

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"strings"
	"testing"
)

// consoles writes a module with a page for each piece of code, which stands in the page's Open, in its job, and
// outside of functions.
func consoles(t *testing.T, codes [][3]string) *Program {
	t.Helper()
	var files, paths []string
	for i, c := range codes {
		imports := ""
		for _, path := range []string{"bufio", "fmt", "io", "log", "os", "time"} {
			if strings.Contains(c[0]+c[1]+c[2], path+".") {
				imports += fmt.Sprintf("\t%q\n", path)
			}
		}
		name := fmt.Sprintf("p%d", i)
		files = append(files, name+"/page.go", "package "+name+"\n\nimport (\n"+imports+"\n\t\""+WebPath+"\"\n)\n\ntype S struct{ N int }\n\n"+
			"var Page = web.Page[S]{Open: open, Actions: []web.Action[S]{{Name: \"done\", Do: done}}, Jobs: []web.Job{{Name: \"work\", Do: work}}}\n\n"+
			"func open(s *S, b *web.Browser, start web.Start) {\n\t"+c[0]+"\n}\n\nfunc done(s *S, b *web.Browser, e web.Event) {}\n\n"+
			"func work(input string, tell func(string)) (string, error) {\n\t"+c[1]+"\n\treturn input, nil\n}\n\n"+c[2]+"\n")
		paths = append(paths, "./"+name)
	}
	prog, err := Load(module(t, "1.26", files...), paths...)
	if err != nil {
		t.Fatal(err)
	}
	return prog
}

// The logger, the environment and the console belong to the page and to the job, each one has its own. So
// what the page changes there has to be refused if the job would miss it.
func TestAloneConsole(t *testing.T) {
	const logs, reads, writes = `log.Println("x")`, `input += os.Getenv("X") + os.Args[0]`, `fmt.Fprintln(os.Stderr, "x")`
	cases := []struct{ page, job, code, message string }{
		{`log.Println("x")`, logs, "", ""},
		{`log.SetFlags(0)`, `fmt.Println("x")`, "", ""},
		{`b.SetText("x", os.Getenv("X"))`, logs + "\n\t" + reads, "func init() { log.SetFlags(0); log.SetPrefix(\"x: \"); os.Setenv(\"X\", \"1\"); os.Args = []string{\"a\"} }", ""},
		{`own.SetFlags(log.Lshortfile)`, logs, "var own = log.New(os.Stderr, \"own: \", 0)", ""},
		{`log.SetFlags(0)`, logs, "", "the standard logger of package log"},
		{`log.SetPrefix("x: ")`, logs, "", "the standard logger of package log"},
		{`log.SetOutput(io.Discard)`, logs, "", "the standard logger of package log"},
		{`log.Default().SetFlags(0)`, logs, "", "the standard logger of package log"},
		{`own.SetFlags(log.Lshortfile)`, `own.Println("x")`, "var own = log.New(os.Stderr, \"own: \", 0)", "the variable p8.own"},
		{`os.Setenv("X", "1")`, reads, "", "the environment in package os"},
		{`os.Unsetenv("X")`, reads, "", "the environment in package os"},
		{`os.Clearenv()`, reads, "", "the environment in package os"},
		{`os.Args = nil`, reads, "", "the variable os.Args"},
		{`os.Args[0] = "x"`, reads, "", "the variable os.Args"},
		{`os.Stderr.Close()`, writes, "", "the variable os.Stderr"},
		{`os.Stderr = os.Stdout`, writes, "", "the variable os.Stderr"},
		{`os.Stdout = nil`, `fmt.Println("x")`, "", "the variable os.Stdout"},
	}
	var codes [][3]string
	for _, c := range cases {
		codes = append(codes, [3]string{c.page, c.job, c.code})
	}
	prog := consoles(t, codes)
	for i, c := range cases {
		_, err := prog.Page(fmt.Sprintf("site/p%d", i), "Page", Options{})
		if err == nil && c.message != "" || err != nil && (c.message == "" || !strings.Contains(err.Error(), `the job "work" uses `+c.message+", and ")) {
			t.Errorf("%s, and in the job %s: got %v, want %q", c.page, c.job, err, c.message)
		}
	}
}

// What a line for the console costs. A page that only uses the functions of package log has no Logger, and one
// that never closes the console has no File.
func TestConsoleSizes(t *testing.T) {
	cases := []struct {
		code  string
		bytes int // more than without it, compressed
	}{
		{"", 0},
		{`fmt.Println("hello")`, 20},
		{`fmt.Fprintln(os.Stderr, "hello")`, 20},
		{`os.Exit(1)`, 60},
		{`if os.Getenv("X") == "a" { s.N = 5 }`, 80},
		{`log.Println("hello")`, 350},
		{`log.Printf("hello %d", s.N)`, 400},
		{`log.Fatal("hello")`, 400},
	}
	var codes [][3]string
	for _, c := range cases {
		codes = append(codes, [3]string{c.code, "", ""})
	}
	prog, empty := consoles(t, codes), 0
	for i, c := range cases {
		out, err := prog.Page(fmt.Sprintf("site/p%d", i), "Page", Options{Mode: Bundle, Browser: "p=>p"})
		if err != nil {
			t.Fatal(err)
		}
		var small bytes.Buffer
		z, _ := gzip.NewWriterLevel(&small, gzip.BestCompression)
		z.Write([]byte(out.Modules[0].Code))
		z.Close()
		if i == 0 {
			empty = small.Len()
		} else if more := small.Len() - empty; more > c.bytes {
			t.Errorf("%s makes a page %d bytes larger, and %d are fine", c.code, more, c.bytes)
		}
	}
}
