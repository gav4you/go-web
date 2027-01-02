package emit

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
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
		for _, of := range []string{"bufio", "bytes", "crypto/md5", "crypto/sha256", "encoding/csv", "encoding/hex", "fmt", "hash/crc32", "hash/fnv", "image", "io", "log", "log/slog", "math/big", "net", "os", "path/filepath", "time", "uuid"} {
			if regexp.MustCompile(`\b` + path.Base(of) + `\.`).MatchString(strings.Join(c[:], "\n")) {
				imports += fmt.Sprintf("\t%q\n", of)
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
	const logs, slogs, reads, writes = `log.Println("x")`, `slog.Info("x")`, `input += os.Getenv("X") + os.Args[0]`, `fmt.Fprintln(os.Stderr, "x")`
	const own, ownLevel = "var own = slog.New(slog.NewTextHandler(os.Stderr, nil))", "var (\n\tlevel slog.LevelVar\n\town = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: &level}))\n)"
	cases := []struct{ page, job, code, message string }{
		{`log.Println("x")`, logs, "", ""},
		{`log.SetFlags(0)`, `fmt.Println("x")`, "", ""},
		{`b.SetText("x", os.Getenv("X"))`, logs + "\n\t" + reads, "func init() { log.SetFlags(0); log.SetPrefix(\"x: \"); os.Setenv(\"X\", \"1\"); os.Args = []string{\"a\"} }", ""},
		{`own.SetFlags(log.Lshortfile)`, logs, "var own = log.New(os.Stderr, \"own: \", 0)", ""},
		{`log.SetFlags(0)`, logs, "", "the standard logger of package log"},
		{`log.SetPrefix("x: ")`, logs, "", "the standard logger of package log"},
		{`log.SetOutput(io.Discard)`, logs, "", "the standard logger of package log"},
		{`log.Default().SetFlags(0)`, logs, "", "the standard logger of package log"},
		{`own.SetFlags(log.Lshortfile)`, `own.Println("x")`, "var own = log.New(os.Stderr, \"own: \", 0)", "the variable p$.own"},
		{`os.Setenv("X", "1")`, reads, "", "the environment in package os"},
		{`os.Unsetenv("X")`, reads, "", "the environment in package os"},
		{`os.Clearenv()`, reads, "", "the environment in package os"},
		{`os.Args = nil`, reads, "", "the variable os.Args"},
		{`os.Args[0] = "x"`, reads, "", "the variable os.Args"},
		{`os.Stderr.Close()`, writes, "", "the variable os.Stderr"},
		{`os.Stderr.Close()`, logs, "", "the standard logger of package log"},
		{`os.Stderr.Close()`, slogs, "", "the standard logger of package log"},
		{`log.Writer().(io.Closer).Close()`, logs, "", "the standard logger of package log"},
		{`log.SetFlags(0)`, `hook("x")`, "var hook func(s string)\n\nfunc init() { hook = func(s string) { log.Println(s) } }", "the standard logger of package log"},
		{`log.SetFlags(0)`, `hook("x")`, "var hook func(s string)\n\nvar own = log.New(os.Stderr, \"own: \", 0)\n\nfunc init() { own.Println(\"x\"); hook = func(s string) { log.Println(s) } }", "the standard logger of package log"},
		{`os.Stderr = os.Stdout`, writes, "", "the variable os.Stderr"},
		{`os.Stdout = nil`, `fmt.Println("x")`, "", "the variable os.Stdout"},
		{`fmt.Fprintf(&buf, "x")`, logs, "var buf bytes.Buffer", ""},
		{`slog.Info("x")`, slogs, "", ""},
		{`slog.Info("x")`, logs, "", ""},
		{`fmt.Fprintf(&buf, "x")`, slogs, "var buf bytes.Buffer", ""},
		{`own.Info("x")`, slogs, own, ""},
		{`own.Info("x")`, `own.Info("x")`, own, ""},
		{`own.Info("x")`, `own.Info("x")`, "var own = slog.New(slog.NewJSONHandler(os.Stderr, nil)).With(\"a\", 1).WithGroup(\"b\")", ""},
		{`slog.SetDefault(own)`, `fmt.Println("x")`, own, ""},
		{`slog.Info("x")`, slogs + "\n\t" + logs, own + "\n\nfunc init() { slog.SetDefault(own) }", ""},
		{`slog.Info("x")`, slogs, "func init() { slog.SetLogLoggerLevel(slog.LevelDebug) }", ""},
		{`slog.SetDefault(own)`, slogs, own, "the default logger of package slog"},
		{`slog.SetDefault(own)`, logs, own, "the standard logger of package log"},
		{`slog.SetLogLoggerLevel(slog.LevelWarn)`, slogs, "", "the level of the default logger of package slog"},
		{`log.SetFlags(0)`, slogs, "", "the standard logger of package log"},
		{`log.SetOutput(&buf)`, slogs, "var buf bytes.Buffer", "the standard logger of package log"},
		{`log.Default().SetOutput(&buf)`, slogs, "var buf bytes.Buffer", "the standard logger of package log"},
		{`level.Set(slog.LevelWarn)`, `own.Info("x")`, ownLevel, "the variable p$.own"},
		{`level.Set(slog.LevelWarn)`, slogs, ownLevel + "\n\nfunc init() { slog.SetDefault(own) }", "the default logger of package slog"},
		{`own.Info("x")`, `own.Info("x")`, "var buf bytes.Buffer\n\nvar own = slog.New(slog.NewTextHandler(&buf, nil))", "the variable p$.own"},
		{`own.Println("x")`, `own.Println("x")`, "var buf bytes.Buffer\n\nvar own = log.New(&buf, \"\", 0)", "the variable p$.own"},
		{`fmt.Fprintf(&buf, "x")`, slogs, "var buf bytes.Buffer\n\nfunc init() { slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil))) }", "the default logger of package slog"},
	}
	var codes [][3]string
	for _, c := range cases {
		codes = append(codes, [3]string{c.page, c.job, c.code})
	}
	prog := consoles(t, codes)
	for i, c := range cases {
		_, err := prog.Page(fmt.Sprintf("site/p%d", i), "Page", Options{})
		c.message = strings.Replace(c.message, "$", strconv.Itoa(i), 1)
		if err == nil && c.message != "" || err != nil && (c.message == "" || !strings.Contains(err.Error(), `the job "work" uses `+c.message+", and ")) {
			t.Errorf("%s, and in the job %s: got %v, want %q", c.page, c.job, err, c.message)
		}
	}
}

// Only a page that can ask for the lines of its calls gets them, only one that does more than writing to the
// standard logger looks where its Logger writes to, and only one that can take the console away from
// fmt.Println asks for it each time.
func TestConsoleParts(t *testing.T) {
	cases := []struct{ code, more, parts string }{
		{`log.Println("x")`, "", ""},
		{`log.SetFlags(log.LstdFlags | log.LUTC); log.Println("x")`, "", ""},
		{`log.SetFlags(log.Lshortfile); log.Println("x")`, "", "lines"},
		{`log.SetFlags(log.Llongfile); log.Println("x")`, "", "lines"},
		{`log.SetFlags(s.N); log.Println("x")`, "", "lines"},
		{`set := log.SetFlags; set(0); log.Println("x")`, "", "lines"},
		{`own.Println("x")`, "var own = log.New(os.Stdout, \"\", 0)", "logger"},
		{`own.Println("x")`, "var own = log.New(os.Stdout, \"\", log.Lshortfile)", "lines logger"},
		{`own.SetFlags(log.Lshortfile); own.Println("x")`, "var own = log.New(os.Stdout, \"\", 0)", "lines logger"},
		{`own.Println("x")`, "var own *log.Logger", "logger"},
		{`log.SetOutput(os.Stdout); log.Println("x")`, "", "logger"},
		{`os.Stderr.Close(); log.Println("x")`, "", "logger"},
		{`log.Println("x")`, "func init() { os.Stderr = nil }", ""}, // the logger keeps what it had
		{`fmt.Println("x")`, "", ""},
		{`os.Stdout.WriteString("y"); fmt.Println("x")`, "", ""},
		{`mine = nil; fmt.Println("x")`, "var mine *os.File", ""},
		{`os.Stdout = nil; fmt.Println("x")`, "", "asks"},
		{`p := &os.Stdout; *p = nil; fmt.Println("x")`, "", "asks"},
		{`for _, os.Stdout = range files { fmt.Println("x") }`, "var files []*os.File", "asks"},
		{`for os.Stdout = range files { fmt.Println("x") }`, "var files map[*os.File]bool", "asks"},
		{`os.Stdout.Close(); fmt.Println("x")`, "", "asks"},
		{`any.Close(); fmt.Println("x")`, "var any io.Closer = os.Stdout", "asks"},
		{`any.Close(); fmt.Println("x")`, "var any box\n\ntype box struct{}\n\nfunc (box) Close() error { return nil }", ""},
	}
	var codes [][3]string
	for _, c := range cases {
		codes = append(codes, [3]string{c.code, "", c.more})
	}
	prog := consoles(t, codes)
	for i, c := range cases {
		out, err := prog.Page(fmt.Sprintf("site/p%d", i), "Page", Options{Mode: Bundle, Readable: true})
		if err != nil {
			t.Fatal(err)
		}
		var parts []string
		for _, part := range []struct{ name, code string }{{"lines", "page.go\","}, {"logger", "log$said("}, {"asks", "os$printed("}} {
			if strings.Contains(out.Modules[0].Code, part.code) {
				parts = append(parts, part.name)
			}
		}
		if got := strings.Join(parts, " "); got != c.parts {
			t.Errorf("%s\n%s\nhas the parts %q, want %q", c.more, c.code, got, c.parts)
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
		{`log.SetFlags(0); log.Println("hello")`, 420},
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

// Go runs all of these, also if nobody uses the variable. A page leaves them out.
func TestUnused(t *testing.T) {
	codes := [][3]string{{}}
	values := []string{
		`slog.New(slog.NewTextHandler(os.Stderr, nil))`, `slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))`,
		`log.New(os.Stderr, "x: ", log.LstdFlags)`, `bufio.NewReader(os.Stdin)`, `crc32.MakeTable(crc32.Castagnoli)`, `crc32.New(crc32.IEEETable)`, `fnv.New32a()`, `sha256.New()`, `md5.New()`,
		`big.NewInt(12)`, `big.NewRat(1, 3)`, `big.NewFloat(0.5)`, `csv.NewWriter(os.Stdout)`, `hex.EncodeToString([]byte("x"))`, `image.NewUniform(image.Black)`, `image.Rect(0, 0, 640, 480)`,
		`net.ParseIP("127.0.0.1")`, `net.IPv4(127, 0, 0, 1)`, `filepath.Join("a", "b")`,
	}
	if slices.Contains(libraryPackages(), "uuid") {
		values = append(values, `uuid.New()`)
	}
	for _, value := range values {
		codes = append(codes, [3]string{"", "", "var unused = " + value})
	}
	// These could stop the program.
	stops := []string{`big.NewRat(1, int64(len(os.Args)))`, `big.NewFloat(float64(len(os.Args)))`, `slog.New(handler)` + "\n\nvar handler = slog.NewTextHandler(os.Stderr, nil)"}
	for _, value := range stops {
		codes = append(codes, [3]string{"", "", "var unused = " + value})
	}
	prog, empty := consoles(t, codes), 0
	for i, c := range codes {
		size := bundled(t, prog, i)
		if i == 0 {
			empty = size
		} else if same := size == empty; same == (i >= len(codes)-len(stops)) {
			t.Errorf("%s: the page has %d bytes, and an empty one %d", c[2], size, empty)
		}
	}
}

// The same goes for a package. Many imports only serve the functions that a page shares with its server.
func TestUnusedPackages(t *testing.T) {
	packages, files, paths := append(libraryPackages(), ""), []string(nil), []string(nil)
	slices.Sort(packages) // the page without an import comes first
	for i, path := range packages {
		name := fmt.Sprintf("p%d", i)
		if path != "" {
			path = fmt.Sprintf("import _ %q\n\n", path)
		}
		files = append(files, name+"/page.go", "package "+name+"\n\n"+path+"import \""+WebPath+"\"\n\ntype S struct{ N int }\n\n"+
			"var Page = web.Page[S]{Open: open}\n\nfunc open(s *S, b *web.Browser, start web.Start) {}\n")
		paths = append(paths, "./"+name)
	}
	prog, err := Load(module(t, "1.26", files...), paths...)
	if err != nil {
		t.Fatal(err)
	}
	empty := bundled(t, prog, 0)
	for i, path := range packages {
		if size := bundled(t, prog, i); size != empty {
			t.Errorf("a page that only imports %s has %d bytes, and an empty one %d", path, size, empty)
		}
	}
}

// bundled returns the bytes of page i in one file.
func bundled(t *testing.T, prog *Program, i int) int {
	t.Helper()
	out, err := prog.Page(fmt.Sprintf("site/p%d", i), "Page", Options{Mode: Bundle, Browser: "p=>p"})
	if err != nil {
		t.Fatal(err)
	}
	return len(out.Modules[0].Code)
}
