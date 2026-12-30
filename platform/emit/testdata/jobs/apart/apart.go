// Package apart has a job of its own. The start-up code of the page's package puts something
// in Table, and Job doesn't get to see that. It does see what is put into Names here.
package apart

var (
	Table = map[string]string{}
	Names = map[int]string{}
)

func init() { Names[1] = "one" }

func Job(input string, tell func(string)) (string, error) {
	tell(Names[1])
	return Table["a"], nil // refused: the job "apart" uses the variable apart.Table, and start-up code of a package that the job's own one doesn't import changes it
}
