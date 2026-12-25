// Package constructor is called like something that every JavaScript object has.
package constructor

import (
	"github.com/gav4you/go-web/platform/internal/conform/later/note"
	"github.com/gav4you/go-web/platform/web"
)

// Say says where it is.
func Say(s *note.State, b *web.Browser, e web.Event) { s.Add(b, name(e)) }

func name(e web.Event) string { return e.Name + ": constructor" }
