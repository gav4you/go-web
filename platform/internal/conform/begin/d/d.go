// Package d says when it starts.
package d

import (
	_ "github.com/gav4you/go-web/platform/internal/conform/begin/a"
	"github.com/gav4you/go-web/platform/internal/conform/begin/said"
)

// Name has its value when the package has started.
var Name = said.Add("d")
