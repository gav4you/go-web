// Package b says when it starts.
package b

import (
	"github.com/gav4you/go-web/platform/internal/conform/begin/said"
)

// Name has its value when the package has started.
var Name string

func init() { Name = said.Add("b") }
