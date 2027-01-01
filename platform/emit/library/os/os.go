//go:build goweb

// Package os is what a page has of an operating system: the console, which stands for the
// standard output and for the error output, and an environment of its own that begins empty. That
// is also what Go's own programs get in a browser. The functions for files aren't here, so page
// code that calls one of them is refused.
package os

import (
	"errors"
	"io/fs"
)

// Args is what Go's own programs get in a browser.
var Args = []string{"js"}

var (
	ErrInvalid    = fs.ErrInvalid
	ErrPermission = fs.ErrPermission
	ErrExist      = fs.ErrExist
	ErrNotExist   = fs.ErrNotExist
	ErrClosed     = fs.ErrClosed
)

// A File is the console, because a page has no others.
type File struct {
	name   string
	fd     uintptr
	closed bool
}

var (
	Stdout = &File{name: "/dev/stdout", fd: 1}
	Stderr = &File{name: "/dev/stderr", fd: 2}
)

// use reports why nobody can do this with f any more.
func (f *File) use(op string) error {
	if f == nil {
		return ErrInvalid
	}
	if closes() {
		if f.closed {
			return &fs.PathError{Op: op, Path: f.name, Err: ErrClosed}
		}
	}
	return nil
}

// closes reports whether the page's code can close the console.
func closes() bool

// Write shows b in the console, which has whole lines.
func (f *File) Write(b []byte) (n int, err error) { return f.WriteString(string(b)) }

func (f *File) WriteString(s string) (n int, err error) {
	if err := f.use("write"); err != nil {
		return 0, err
	}
	out(s)
	return len(s), nil
}

func out(text string)

// printed is for fmt.Println and its relatives, if the page's code can close Stdout or make it
// something else.
func printed(s string) (n int, err error) { return Stdout.WriteString(s) }

func (f *File) Close() error {
	if err := f.use("close"); err != nil {
		return err
	}
	f.closed = true
	return nil
}

func (f *File) Sync() error { return f.use("sync") }

func (f *File) Name() string { return f.name }

func (f *File) Fd() uintptr {
	if f == nil || f.closed {
		return ^uintptr(0)
	}
	return f.fd
}

// Exit ends the page's code at once, without the deferred functions. A visitor sees the same as
// after a panic.
func Exit(code int) { exits(code) }

func exits(code int)

// A SyscallError is about the environment here.
type SyscallError struct {
	Syscall string
	Err     error
}

func (e *SyscallError) Error() string { return e.Syscall + ": " + e.Err.Error() }

func (e *SyscallError) Unwrap() error { return e.Err }

func (e *SyscallError) Timeout() bool {
	t, ok := e.Err.(timeout)
	return ok && t.Timeout()
}

func NewSyscallError(syscall string, err error) error {
	if err == nil {
		return nil
	}
	return &SyscallError{syscall, err}
}

type LinkError struct {
	Op  string
	Old string
	New string
	Err error
}

func (e *LinkError) Error() string { return e.Op + " " + e.Old + " " + e.New + ": " + e.Err.Error() }

func (e *LinkError) Unwrap() error { return e.Err }

type timeout interface{ Timeout() bool }

func IsExist(err error) bool { return underlying(err) == ErrExist }

func IsNotExist(err error) bool { return underlying(err) == ErrNotExist }

func IsPermission(err error) bool { return underlying(err) == ErrPermission }

func IsTimeout(err error) bool {
	t, ok := underlying(err).(timeout)
	return ok && t.Timeout()
}

func underlying(err error) error {
	switch err := err.(type) {
	case *fs.PathError:
		return err.Err
	case *LinkError:
		return err.Err
	case *SyscallError:
		return err.Err
	}
	return err
}

// environment has the variables that the page has set, in this order. Each change makes a new one,
// so that the translator sees whether a job would miss it, see alone in jobs.go of package emit.
var environment = map[string]string{}

var errInvalidArgument = errors.New("invalid argument")

func Getenv(key string) string { return environment[key] }

func LookupEnv(key string) (string, bool) {
	value, ok := environment[key]
	return value, ok
}

func Setenv(key, value string) error {
	for i := range len(key) {
		if key[i] == '=' {
			key = ""
			break
		}
	}
	if key == "" || zero(key) || zero(value) {
		return &SyscallError{"setenv", errInvalidArgument}
	}
	changed := others("")
	changed[key] = value
	environment = changed
	return nil
}

// others returns the environment without one of the variables.
func others(key string) map[string]string {
	list := map[string]string{}
	for k, value := range environment {
		if k != key {
			list[k] = value
		}
	}
	return list
}

func zero(s string) bool {
	for i := range len(s) {
		if s[i] == 0 {
			return true
		}
	}
	return false
}

func Unsetenv(key string) error {
	environment = others(key)
	return nil
}

func Clearenv() { environment = map[string]string{} }

func Environ() []string {
	list := make([]string, 0, len(environment))
	for key, value := range environment {
		list = append(list, key+"="+value)
	}
	return list
}

func ExpandEnv(s string) string { return Expand(s, Getenv) }

func IsPathSeparator(c uint8) bool { return c == '/' }

// The functions below are Go's own.

func Expand(s string, mapping func(string) string) string {
	var buf []byte
	// ${} is all ASCII, so bytes are fine for this operation.
	i := 0
	for j := 0; j < len(s); j++ {
		if s[j] == '$' && j+1 < len(s) {
			if buf == nil {
				buf = make([]byte, 0, 2*len(s))
			}
			buf = append(buf, s[i:j]...)
			name, w := getShellName(s[j+1:])
			if name == "" && w > 0 {
				// Encountered invalid syntax; eat the
				// characters.
			} else if name == "" {
				// Valid syntax, but $ was not followed by a
				// name. Leave the dollar character untouched.
				buf = append(buf, s[j])
			} else {
				buf = append(buf, mapping(name)...)
			}
			j += w
			i = j + 1
		}
	}
	if buf == nil {
		return s
	}
	return string(buf) + s[i:]
}

// isShellSpecialVar reports whether the character identifies a special
// shell variable such as $*.
func isShellSpecialVar(c uint8) bool {
	switch c {
	case '*', '#', '$', '@', '!', '?', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return true
	}
	return false
}

// isAlphaNum reports whether the byte is an ASCII letter, number, or underscore.
func isAlphaNum(c uint8) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// getShellName returns the name that begins the string and the number of bytes
// consumed to extract it. If the name is enclosed in {}, it's part of a ${}
// expansion and two more bytes are needed than the length of the name.
func getShellName(s string) (string, int) {
	switch {
	case s[0] == '{':
		if len(s) > 2 && isShellSpecialVar(s[1]) && s[2] == '}' {
			return s[1:2], 3
		}
		// Scan to closing brace
		for i := 1; i < len(s); i++ {
			if s[i] == '}' {
				if i == 1 {
					return "", 2 // Bad syntax; eat "${}"
				}
				return s[1:i], i + 1
			}
		}
		return "", 1 // Bad syntax; eat "${"
	case isShellSpecialVar(s[0]):
		return s[0:1], 1
	}
	// Scan alphanumerics.
	var i int
	for i = 0; i < len(s) && isAlphaNum(s[i]); i++ {
	}
	return s[:i], i
}
