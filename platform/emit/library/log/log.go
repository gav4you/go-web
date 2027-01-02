//go:build goweb

// Package log is Go's own, but for a Logger and how it puts a line together. Go appends it to a
// list of bytes, and a browser is faster with texts. The translator knows most lines before, see
// console.go, and then only the functions at the end are in a page.
package log

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"
	"time"
)

// A Logger has no atomic fields here, because only one goroutine runs at a time.
type Logger struct {
	outMu   sync.Mutex
	out     io.Writer
	prefix  string
	flag    int32
	discard bool
}

var std = &Logger{out: console(), flag: LstdFlags}

func console() io.Writer {
	if simple() {
		return nil
	} else {
		return os.Stderr
	}
}

// simple reports whether the page only has the standard logger, and never lets it write to
// something else than the browser's console.
func simple() bool

func New(out io.Writer, prefix string, flag int) *Logger {
	return &Logger{out: out, prefix: prefix, flag: int32(flag), discard: nowhere(out)}
}

func (l *Logger) SetOutput(w io.Writer) {
	l.outMu.Lock()
	defer l.outMu.Unlock()
	l.out = w
	l.discard = nowhere(w)
}

func (l *Logger) Writer() io.Writer {
	l.outMu.Lock()
	defer l.outMu.Unlock()
	return l.out
}

func nowhere(w io.Writer) bool {
	if discards() {
		return w == io.Discard
	} else {
		return false
	}
}

// discards reports whether the page names io.Discard.
func discards() bool

func (l *Logger) Flags() int { return int(l.flag) }

func (l *Logger) SetFlags(flag int) { l.flag = int32(flag) }

func (l *Logger) Prefix() string { return l.prefix }

func (l *Logger) SetPrefix(prefix string) { l.prefix = prefix }

func (l *Logger) Print(v ...any) {
	says(l, true, func() string { return fmt.Sprint(v...) })
}

func (l *Logger) Printf(format string, v ...any) {
	says(l, true, func() string { return fmt.Sprintf(format, v...) })
}

func (l *Logger) Println(v ...any) {
	says(l, true, func() string { return fmt.Sprintln(v...) })
}

func (l *Logger) Fatal(v ...any) {
	l.Print(v...)
	os.Exit(1)
}

func (l *Logger) Fatalf(format string, v ...any) {
	l.Printf(format, v...)
	os.Exit(1)
}

func (l *Logger) Fatalln(v ...any) {
	l.Println(v...)
	os.Exit(1)
}

func (l *Logger) Panic(v ...any) {
	fails(l, func() string { return fmt.Sprint(v...) })
}

func (l *Logger) Panicf(format string, v ...any) {
	fails(l, func() string { return fmt.Sprintf(format, v...) })
}

func (l *Logger) Panicln(v ...any) {
	fails(l, func() string { return fmt.Sprintln(v...) })
}

func (l *Logger) Output(calldepth int, s string) error {
	return says(l, calldepth == 1, func() string { return s })
}

func Print(v ...any)                       { std.Print(v...) }
func Printf(format string, v ...any)       { std.Printf(format, v...) }
func Println(v ...any)                     { std.Println(v...) }
func Fatal(v ...any)                       { std.Fatal(v...) }
func Fatalf(format string, v ...any)       { std.Fatalf(format, v...) }
func Fatalln(v ...any)                     { std.Fatalln(v...) }
func Panic(v ...any)                       { std.Panic(v...) }
func Panicf(format string, v ...any)       { std.Panicf(format, v...) }
func Panicln(v ...any)                     { std.Panicln(v...) }
func Output(calldepth int, s string) error { return std.Output(calldepth, s) }

// says writes a line. direct is false if it belongs to another call than that of the function in
// this package. What text calls can log something itself, so the place is taken before.
func says(l *Logger, direct bool, text func() string) error {
	var file string
	var line int
	if lines() {
		file, line = caller(direct)
	}
	if e := begin(l, file, line); e != nil {
		return e.write(text())
	}
	return nil
}

// fails does it for the functions that panic then. These need the text also if nobody sees the line.
func fails(l *Logger, text func() string) {
	var file string
	var line int
	if lines() {
		file, line = caller(true)
	}
	panics(l, text(), file, line)
}

// lines reports whether the page's code can ask for the lines of calls.
func lines() bool

// caller gives the file and the line of the call of a function of this package that the page has made
// last, if the translator knew it, and forgets it.
func caller(direct bool) (file string, line int)

// An entry is a line whose text isn't there yet.
type entry struct {
	l     *Logger
	front string
}

// begin returns nil if nobody will see the line.
func begin(l *Logger, file string, line int) *entry {
	if l.discard {
		return nil
	}
	return &entry{l, l.front(file, line)}
}

func (e *entry) write(s string) error { return e.l.write(e.front + s) }

// write writes a line, whose end can still be missing.
func (l *Logger) write(s string) error {
	if simple() {
		out(ended(s))
		return nil
	} else {
		return l.send(ended(s))
	}
}

func out(text string)

func ended(s string) string

func (l *Logger) send(s string) error {
	l.outMu.Lock()
	defer l.outMu.Unlock()
	if f, ok := l.out.(*os.File); ok {
		_, err := f.WriteString(s)
		return err
	}
	_, err := l.out.Write([]byte(s))
	return err
}

// front returns what stands before the text.
func (l *Logger) front(file string, line int) string {
	flag := int(l.flag)
	s := ""
	if flag&(Ldate|Ltime|Lmicroseconds) != 0 {
		s = moment(flag)
	}
	if lines() {
		if flag&(Lshortfile|Llongfile) != 0 {
			if line == 0 {
				noLine()
			}
			if flag&Lshortfile != 0 {
				file = lastPart(file)
			}
			s += file + ":" + strconv.Itoa(line) + ": "
		}
	}
	if flag&Lmsgprefix != 0 {
		return s + l.prefix
	}
	return l.prefix + s
}

func noLine()

func lastPart(path string) string

// moment returns the date and the time.
func moment(flag int) string {
	if moves() {
		t := time.Now()
		if flag&LUTC != 0 {
			t = t.UTC()
		}
		s := ""
		if flag&Ldate != 0 {
			s = t.Format("2006/01/02 ")
		}
		if flag&Lmicroseconds != 0 {
			s += t.Format("15:04:05.000000 ")
		} else if flag&Ltime != 0 {
			s += t.Format("15:04:05 ")
		}
		return s
	} else {
		return stamp(flag)
	}
}

// moves reports whether the page gives time.Local another value.
func moves() bool

func stamp(flag int) string

// The translator calls these with a text that it has put together.

// line and front are for the console.
func line(s string, file string, line int) string { return std.front(file, line) + s }

func front(file string, line int) string { return std.front(file, line) }

func said(l *Logger, s string, file string, line int) {
	if !l.discard {
		l.write(l.front(file, line) + s)
	}
}

// goes is for a text that could log something itself, so that begin was called before.
func goes(e *entry, s string) { e.write(s) }

func panics(l *Logger, s string, file string, line int) {
	said(l, s, file, line)
	panic(s)
}
