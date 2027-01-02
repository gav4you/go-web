//go:build goweb

package strings

// A Replacer has no WriteString, because Go writes in pieces that depend on how it looks for
// the strings.
type Replacer struct{ replace func(s string) string }

func NewReplacer(oldnew ...string) *Replacer {
	if len(oldnew)%2 == 1 {
		panic("strings.NewReplacer: odd argument count")
	}
	return &Replacer{replacer(oldnew)}
}

func (r *Replacer) Replace(s string) string {
	if r.replace == nil {
		return s
	}
	return r.replace(s)
}

func replacer(oldnew []string) func(s string) string
