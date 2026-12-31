package main

import (
	"embed"
	"fmt"
	"go/build"
	"go/importer"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/grid/values"
)

// packages are those that page code takes from the source of the installed Go. The first ones,
// as many as simple says, have functions for plain values.
var packages = []string{"strings", "bytes", "unicode", "unicode/utf8", "unicode/utf16", "math/bits", "path", "html", "net/url", "cmp", "slices", "maps", "sort", "container/heap", "container/list", "container/ring", "io", "sync", "sync/atomic", "strconv", "net/netip", "unique", "encoding/base64", "time"}

const simple = 9

// What page code can't have of them, see TestLibraryNames in package emit.
var without = regexp.MustCompile(`^(strings\.Builder\.Cap|strings\.Replacer\.WriteString|io\.Pipe.*|sync\.(NewCond|Cond\..*|WaitGroup\.Go)|atomic\.\w+Pointer|time\.(After|AfterFunc|NewTicker|NewTimer|Sleep|Tick|Ticker\..*|Timer\..*))$`)

// The files that ask what listPackages doesn't. The first two are for the page of package fmt,
// which also asks package strconv.
//
//go:embed print.go parse.go packages.go values/addresses.go values/atomic.go values/encodings.go values/packages.go values/parsing.go values/sorting.go values/times.go values/waves.go
var byHand embed.FS

// Where the values for a parameter come from. A function with several texts gets short ones
// after the first, only a few for the third, and is asked a second time with the lists in
// shorter.
var (
	picks = map[string]string{
		"string": "Xstring", "[]byte": "Binary", "rune": "Runes", "byte": "OneByte", "int": "Places", "[]string": "Elems", "[][]byte": "ManyBins", "[]rune": "Letters", "[]uint16": "Units",
		"uint": "Xuint", "uint8": "Xuint8", "uint16": "Xuint16", "uint32": "Xuint32", "uint64": "Xuint64",
		"func(rune) bool": "Checks", "func(rune) rune": "Changes",
		"*unicode.RangeTable": "Tables", "[]*unicode.RangeTable": "TableLists", "unicode.SpecialCase": "Cases",
	}
	shorter = map[string][3]string{"string": {"Words()", "Short()", "FewTexts"}, "[]byte": {"Parts", "Halves", "FewBins"}}
	// Functions that take a text apart get one more list for it.
	special = map[string]string{
		"path.Base": "Files()", "path.Clean": "Files()", "path.Dir": "Files()", "path.Ext": "Files()", "path.IsAbs": "Files()", "path.Split": "Files()", "html.UnescapeString": "Entities()",
		"url.PathUnescape": "Escapes()", "url.QueryUnescape": "Escapes()", "url.PathEscape": "Escapes()", "url.QueryEscape": "Escapes()", "url.ParseQuery": "Settings()",
	}
)

// listPackages lists the functions of Go's own packages. What a plain function gets comes
// from the types of its parameters, so that this also asks what a later version of Go adds.
// The functions in package values do the rest, and each name has to be somewhere.
func listPackages() {
	imp := sources()
	hand := ""
	fs.WalkDir(byHand, ".", func(name string, d fs.DirEntry, err error) error {
		text, _ := byHand.ReadFile(name)                            // none for the directory
		hand += strings.ReplaceAll(string(text), "lists.", "list.") // that is package container/list
		return err
	})
	var missing []string
	for i, path := range packages {
		missing = append(missing, unasked(load(imp, path), hand, func(full string, o types.Object) bool {
			switch o := o.(type) {
			case *types.Var:
				return variable(full, o.Type())
			case *types.Func:
				if full == "url.URL.Clone" { // new in Go 1.27, and so not in package values
					add("url_Clone", []string{"text", "[]string{`http://a:b@c/%2F?d=1&d=2#e`, `/x`}"}, `u, _ := url.Parse(text)
v, q := u.Clone(), u.Query()
w := q.Clone()
u.Path, u.User = "/y", nil
q["d"] = append(q["d"], "3")
w.Set("d", "4")
s.Show(v.String(), (*url.URL)(nil).Clone() == nil, q.Encode(), w.Encode(), url.Values(nil).Clone() == nil)`)
					return true
				}
				return i < simple && o.Signature().Recv() == nil && plain(full, o.Signature())
			}
			return false
		})...)
	}
	complain(missing)

	for _, name := range []string{"Builders", "Readers", "Buffers", "Replacers", "Copies", "Floats", "Strings", "ListOf", "Rings", "Heaps"} {
		add(name, []string{"seed", "5000"}, name+"(s, Dice(seed))")
	}
	add("Sorts", []string{"seed", "30", "size", "[]int{0, 1, 2, 3, 5, 8, 11, 12, 13, 20, 49, 50, 51, 100, 300}"}, "Sorts(s, seed, size)")
	add("Sorts_long", []string{"seed", "20"}, "Sorts(s, seed, 3000)")
	add("Slowly", []string{"size", "[]int{5, 13, 60, 300}"}, "Slowly(s, size)")
	add("Links", []string{"seed", "20000"}, "Links(s, Dice(seed))")
	add("Queries", []string{"seed", "5000"}, "Queries(s, Dice(seed))")
	add("Hosts", []string{"seed", "10000"}, "Hosts(s, Dice(seed))")
	add("Atoms", []string{"seed", "5000"}, "Atoms(s, Dice(seed))")
	add("Reasons", []string{"which", "5"}, "Reasons(s, which)")
	add("Handles", []string{"one", "1"}, "Handles(s)\n_ = one")
	add("Encodings", []string{"seed", "20000"}, "Encodings(s, Dice(seed))")
	add("WithAlphabet", []string{"letters", "Alphabets", "padding", "Paddings"}, "WithAlphabet(s, letters, padding)")
	add("HandedOn", []string{"one", "1"}, "HandedOn(s)\ns.Show(fmt.Sprintf(Formatted()), fmt.Errorf(Formatted()))\n_ = one")
	add("path_shapes", []string{"shape", "Globs()", "name", "Matched"}, "got, err := path.Match(shape, name)\ns.Show(got, err, err == path.ErrBadPattern)")
	add("html_entities", []string{"after", "[]string{``, `;`, `=`, `a`, `é`}"}, "text := ``\nfor _, name := range strings.Fields(`"+entities()+"`) {\ntext += html.UnescapeString(`&`+name+after)\n}\ns.L(text)")
	add("Locks", []string{"which", "10"}, "Locks(s, which)")
	add("Synced", []string{"seed", "10000"}, "Synced(s, Dice(seed))")
	add("LocksPrinted", []string{"seed", "2000"}, "LocksPrinted(s, Dice(seed))")
	for _, t := range ordered() {
		add("Compares_"+t, []string{"x", "X" + t, "y", "X" + t}, "Compares(s, x, y)")
		add("Ordered_"+t, []string{"seed", "300"}, "Ordered(s, Dice(seed), X"+t+")")
	}
	var keys []kind
	for i, k := range kinds {
		from := fmt.Sprintf("[]%s{%s, %s, %[2]s}", k.name, k.value, k.other)
		same := "func(a, b " + k.name + ") bool { return a == b }"
		if k.incomparable || k.name == "[1]any" || k.name == "Boxed" {
			same = "func(a, b " + k.name + `) bool { return fmt.Sprintf("%T", a) == "x" }`
		} else {
			add(fmt.Sprintf("Alike_%02d", i), []string{"seed", "200"}, "Alike(s, Dice(seed), "+from+")")
			keys = append(keys, k)
		}
		add(fmt.Sprintf("Slices_%02d", i), []string{"seed", "1500"}, "Slices(s, Dice(seed), "+from+", "+same+")")
	}
	// Keys of a map can be bool, integers, texts and pointers.
	for i, k := range keys {
		switch {
		case strings.HasPrefix(k.name, "float"), k.name == "Deg", strings.ContainsAny(k.name, "[{"), slices.Contains([]string{"Pair", "None", "Few", "Boxed", "Outer", "Inner", "Shell"}, k.name):
			continue
		}
		v := keys[(i+5)%len(keys)]
		add(fmt.Sprintf("Maps_%02d", i), []string{"seed", "300"}, fmt.Sprintf("Maps(s, Dice(seed), []%s{%s, %s}, []%s{%s, %s})", k.name, k.value, k.other, v.name, v.value, v.other))
	}
}

// listTimes has a page of its own, because all these times and layouts take long.
func listTimes() {
	add("Moments", []string{"seed", "20000"}, "Moments(s, Dice(seed))")
	add("Written", []string{"seed", "20000"}, "Written(s, Dice(seed))")
	add("Spans", []string{"seed", "20000"}, "Spans(s, Dice(seed))")
	add("Clocks", []string{"one", "1"}, "Clocks(s)\n_ = one")
	// A page has no Format or Parse for layouts that stand in its code, only what they need.
	layouts, roll := slices.Concat(values.Layouts, values.LayoutParts), values.Dice(1)
	for range 400 {
		layouts = append(layouts, values.LayoutOf(roll))
	}
	for i := 0; i < len(layouts); i += 40 {
		body := "t := Moment(Dice(seed))"
		for _, layout := range layouts[i:min(i+40, len(layouts))] {
			body += "\ns.T(t.Format(" + strconv.Quote(layout) + "))"
		}
		add("Dates_"+strconv.Itoa(i/40), []string{"seed", "500"}, body)
		body = "roll := Dice(seed)\nzone := Moment(roll).Location()"
		for n, layout := range layouts[i:min(i+40, len(layouts))] {
			parse := "time.Parse(%[1]s, text)"
			if n%2 == 0 {
				parse = "time.ParseInLocation(%[1]s, text, zone)"
			}
			body += fmt.Sprintf("\nReadAgain(s, roll, %[1]s, func(text string) (time.Time, error) { return "+parse+" })", strconv.Quote(layout))
		}
		add("Reads_"+strconv.Itoa(i/40), []string{"seed", "100"}, body)
	}
}

// sources reads packages of Go from their source.
func sources() types.Importer {
	return importer.ForCompiler(token.NewFileSet(), "source", nil)
}

func load(imp types.Importer, path string) *types.Package {
	p, err := imp.Import(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "grid:", err)
		os.Exit(1)
	}
	return p
}

// unasked returns the functions, variables and methods of a package that the code in hand
// doesn't use. Those for which add adds functions to the page itself are not among them.
func unasked(p *types.Package, hand string, add func(full string, o types.Object) bool) []string {
	var missing []string
	for _, name := range p.Scope().Names() {
		o := p.Scope().Lookup(name)
		full := p.Name() + "." + name
		if !o.Exported() || without.MatchString(full) {
			continue
		}
		switch o.(type) {
		case *types.Func, *types.Var:
			if !add(full, o) && !regexp.MustCompile(`\b`+regexp.QuoteMeta(full)+`\b`).MatchString(hand) {
				missing = append(missing, full)
			}
		case *types.TypeName:
			if types.IsInterface(o.Type()) {
				continue
			}
			for m := range types.NewMethodSet(types.NewPointer(o.Type())).Methods() {
				name := full + "." + m.Obj().Name()
				if m.Obj().Exported() && !without.MatchString(name) && !add(name, m.Obj()) && !strings.Contains(hand, "."+m.Obj().Name()+"(") {
					missing = append(missing, name)
				}
			}
		}
	}
	return missing
}

// complain ends the program if there is something that no function of a page asks.
func complain(missing []string) {
	if missing != nil {
		fmt.Fprintf(os.Stderr, "grid: nothing in package values asks %s\n", strings.Join(missing, ", "))
		os.Exit(1)
	}
}

// entities returns the names of the characters that package html knows.
func entities() string {
	source, err := os.ReadFile(filepath.Join(build.Default.GOROOT, "src", "html", "entity.go"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "grid:", err)
		os.Exit(1)
	}
	var names []string
	for _, m := range regexp.MustCompile(`"(\w+)(;?)":`).FindAllStringSubmatch(string(source), -1) {
		names = append(names, m[1])
	}
	slices.Sort(names)
	return strings.Join(slices.Compact(names), " ")
}

// ordered lists the types that cmp.Ordered takes and that package values has a list for.
func ordered() []string {
	list := slices.Concat(floats, []string{"string", "Tag"})
	for _, t := range integers {
		list = append(list, t.name)
	}
	return list
}

// plain adds the calls of a function whose parameters say what to give it.
func plain(full string, sig *types.Signature) bool {
	if sig.TypeParams().Len() > 0 {
		return false
	}
	name := strings.ReplaceAll(full, ".", "_")
	unique := regexp.MustCompile(`\W`).ReplaceAllString(name, "_")
	var kinds, args []string
	texts := 0
	for v := range sig.Params().Variables() {
		k := types.TypeString(v.Type(), func(p *types.Package) string { return p.Name() })
		// The names of a function's parameters are a part of how its type is written.
		k = regexp.MustCompile(`func\(\w+ (\w+)\)`).ReplaceAllString(k, "func($1)")
		if picks[k] == "" {
			return false
		}
		if shorter[k][0] != "" {
			texts++
		}
		kinds = append(kinds, k)
		args = append(args, fmt.Sprintf("a%d", len(args)))
	}
	var body, after strings.Builder
	for i, k := range kinds {
		a := args[i]
		switch {
		case k == "func(rune) bool" || k == "func(rune) rune":
			// It takes a note of each letter that it is asked for.
			fmt.Fprintf(&body, "f%d := %s\n%[2]s = %s { s.I(int(r)); return f%[1]d(r) }\n", i, a, strings.Replace(k, "(rune)", "(r rune)", 1))
		case k == "[]byte" || k == "[]uint16" || k == "[]rune":
			fmt.Fprintf(&body, "%s = Own(%[1]s)\n", a)
			fmt.Fprintf(&after, "s.Show(%s[:cap(%[1]s)])\n", a)
		case k == "[][]byte":
			fmt.Fprintf(&body, "%s = slices.Clone(%[1]s)\nfor i := range %[1]s {\n%[1]s[i] = Own(%[1]s[i])\n}\n", a)
			fmt.Fprintf(&after, "s.Show(%s)\n", a)
		}
	}
	call := strings.Join(args, ", ")
	if sig.Variadic() {
		call += "..."
	}
	call = full + "(" + call + ")"
	var results []string
	for v := range sig.Results().Variables() {
		if _, ok := v.Type().(*types.Pointer); ok {
			return false // something to do more with
		}
		results = append(results, fmt.Sprintf("r%d", len(results)))
	}
	if results == nil {
		body.WriteString(call + "\n")
	} else {
		all := strings.Join(results, ", ")
		fmt.Fprintf(&body, "%s := %s\ns.Show(%[1]s)\n", all, call)
		if after.Len() > 0 {
			fmt.Fprintf(&body, "Write(%s)\n", all)
		}
	}
	code := body.String() + after.String()

	over := func(second bool) []string {
		var over []string
		seen := 0
		for i, k := range kinds {
			from := picks[k]
			if short := shorter[k]; short[0] != "" {
				seen++
				switch {
				case second || seen > 2:
					from = short[seen-1]
				case seen == 1 && k == "string":
					from = "Texts"
				case len(kinds) > 2 && k == "string":
					from = "Pieces"
				}
			}
			if strings.HasPrefix(full, "bits.") && k == "int" {
				from = "Shifts"
			}
			if i == 2 && regexp.MustCompile(`^bits\.(Add|Sub)`).MatchString(full) {
				from = "[]" + k + "{0, 1}" // Go doesn't say what comes out for others
			}
			over = append(over, args[i], from)
		}
		return over
	}
	if len(kinds) == 0 {
		return false
	}
	add(unique, over(false), code)
	if texts > 0 {
		add(unique+"_words", over(true), code)
	}
	if from := special[full]; from != "" {
		add(unique+"_special", append([]string{args[0], from}, over(false)[2:]...), code)
	}

	// All letters there are.
	if len(kinds) != 1 || len(results) != 1 {
		return true
	}
	switch block := []string{"block", "0x111"}; kinds[0] {
	case "rune":
		if results := types.TypeString(sig.Results().At(0).Type(), nil); results == "bool" || results == "rune" || results == "int" {
			add(unique+"_letters", block, "Each(s, block, "+full+")")
		}
	case "string":
		if types.TypeString(sig.Results().At(0).Type(), nil) == "string" {
			add(unique+"_letters", block, "s.L("+full+"(Block(block)))")
		}
	case "[]byte":
		if types.TypeString(sig.Results().At(0).Type(), nil) == "[]byte" {
			add(unique+"_letters", block, "s.L(string("+full+"([]byte(Block(block)))))")
		}
	}
	return true
}

// variable adds the tables of package unicode.
func variable(full string, t types.Type) bool {
	name := strings.ReplaceAll(full, ".", "_")
	switch types.TypeString(t, func(p *types.Package) string { return p.Name() }) {
	case "*unicode.RangeTable":
		add(name, []string{"one", "1"}, "s.L(Table1("+full+"))\n_ = one")
	case "map[string]*unicode.RangeTable":
		add(name, []string{"one", "1"}, "s.L(Named("+full+"))\n_ = one")
	case "[]*unicode.RangeTable":
		add(name, []string{"t", full}, "s.L(Table1(t))")
	case "[]unicode.CaseRange", "map[string]string":
		add(name, []string{"one", "1"}, "s.L(fmt.Sprint("+full+"))\n_ = one")
	default:
		return false
	}
	return true
}
