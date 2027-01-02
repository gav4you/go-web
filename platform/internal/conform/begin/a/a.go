// Package a says when it starts.
package a

import (
	"github.com/gav4you/go-web/platform/internal/conform/begin/c/z"
	"github.com/gav4you/go-web/platform/internal/conform/begin/said"
)

// Name has its value when the package has started.
var Name = said.Add("a") + z.Name
