package emit

import "testing"

// Go's packages change what a pointer leads to, too, and no statement of a page says so. The
// pointers here come from new, so nothing takes the address of a variable.
func TestStill(t *testing.T) {
	const decoder = "type decoder interface{ Decode(v any) error }\n\n"
	for _, c := range []struct {
		code string
		e, r bool // whether nobody changes an E, which is an error, or an R
	}{
		{"func f(e E, r R) (E, R) { return e, r }", true, true},
		{"func f(err error) (e E) { errors.As(err, &e); return e }", true, true}, // see simpleAs
		{"func f(err error) E { e := new(E); errors.As(err, e); return *e }", false, true},
		{"func f(err error, to any) bool { return errors.As(err, to) }", false, true},
		{"func f[T error](err error, to *T) bool { return errors.As(err, to) }\n\nvar ok = f(nil, new(E))", false, true},
		{"var as = errors.As", false, true},
		{"func f(text []byte) R { r := new(R); json.Unmarshal(text, r); return *r }", true, false},
		{"func f(d *json.Decoder) R { r := new(R); d.Decode(r); return *r }", true, false},
		{decoder + "func f(d decoder) R { r := new(R); d.Decode(r); return *r }", true, false},
		{decoder + "func f(d decoder) R { r, read := new(R), d.Decode; read(r); return *r }", true, false},
		{decoder + "func f(d decoder, to any) error { return d.Decode(to) }\n\nvar r = new(R)", true, false},
		{decoder + "type source struct{ decoder }\n\nfunc f(s source) R { r := new(R); s.Decode(r); return *r }", true, false},
		{"func f(d interface{ Decode(string) error }) error { return d.Decode(\"\") }\n\nvar r = new(R)", true, true},
	} {
		const types = "type E struct{ N int }\n\nfunc (e E) Error() string { return \"\" }\n\ntype R struct{ N, M int }\n\n"
		prog, err := Load(module(t, "1.26", "page.go", "package site\n\nimport (\n\t\"encoding/json\"\n\t\"errors\"\n)\n\nvar _, _ = json.Marshal, errors.New\n\n"+types+c.code+"\n"), ".")
		if err != nil {
			t.Fatal(c.code, err)
		}
		in := prog.find("site").types.Scope()
		if e, r := prog.still(in.Lookup("E").Type()), prog.still(in.Lookup("R").Type()); e != c.e || r != c.r {
			t.Errorf("%s\nE stays as it is: %v, R: %v", c.code, e, r)
		}
	}
}
