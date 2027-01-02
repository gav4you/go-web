// Package said keeps what other packages say when they start.
package said

import "strconv"

// List has a text from each.
var List []string

// Add notes one more.
func Add(name string) string {
	List = append(List, strconv.Itoa(len(List))+name)
	return "."
}
