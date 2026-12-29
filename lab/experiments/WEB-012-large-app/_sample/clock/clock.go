// Package clock has start-up code that page code can't use. So no page can use the package, although nothing is
// wrong with Text.
package clock

import (
	"strconv"
	"sync"
)

var names = sync.OnceValue(func() []string { return []string{"h", "min"} })

// Unit is the name of a unit.
func Unit(i int) string { return names()[i] }

// Text writes minutes as hours and minutes.
func Text(minutes int) string {
	return strconv.Itoa(minutes/60) + ":" + strconv.Itoa(minutes%60)
}
