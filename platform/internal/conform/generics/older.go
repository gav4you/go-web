//go:build !go1.27

package generics

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Newer needs Go 1.27.
func Newer(s *conform.State, b *web.Browser, e web.Event) {}
