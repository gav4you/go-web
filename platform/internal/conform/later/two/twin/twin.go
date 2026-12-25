// Package twin has the same name as another one of the page.
package twin

import (
	"github.com/gav4you/go-web/platform/internal/conform/later/note"
	"github.com/gav4you/go-web/platform/web"
)

// Say says where it is.
func Say(s *note.State, b *web.Browser, e web.Event) { s.Add(b, name(e)) }

func name(e web.Event) string { return e.Name + ": the second twin" }
