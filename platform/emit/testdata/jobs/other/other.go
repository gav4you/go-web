// Package other has variables that a page changes, and that a job of it uses.
package other

var (
	Limit = 1
	List  = []string{"a"}
)

func Add(text string) { List = append(List, text) }
