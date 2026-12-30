//go:build goweb

// Package godebug has the settings of the environment variable GODEBUG. A browser has none.
package godebug

type Setting struct{ name string }

func New(name string) *Setting { return &Setting{name} }

func (s *Setting) Name() string { return s.name }

func (s *Setting) Value() string { return "" }

func (s *Setting) IncNonDefault() {}
