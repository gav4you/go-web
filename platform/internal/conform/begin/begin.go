// Package begin imports packages that say when they start. Go takes the first one by its name
// of those whose imports have started: a comes after z, which it needs.
package begin

import (
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform/begin/a"
	"github.com/gav4you/go-web/platform/internal/conform/begin/b"
	x "github.com/gav4you/go-web/platform/internal/conform/begin/b-x"
	"github.com/gav4you/go-web/platform/internal/conform/begin/d"
	"github.com/gav4you/go-web/platform/internal/conform/begin/said"
)

// Order lists them, and what they found when they did.
func Order() string { return strings.Join(said.List, " ") + a.Name + b.Name + x.Name + d.Name }
