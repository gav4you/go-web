package main

import (
	"embed"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
)

// packages are those that page code takes from the source of the installed Go. The first six
// have functions for plain values.
var packages = []string{"strings", "bytes", "unicode", "unicode/utf8", "unicode/utf16", "math/bits", "cmp", "slices", "maps", "sort", "container/heap", "container/list", "container/ring", "io", "sync", "strconv"}

// What page code can't have of them, see TestLibraryNames in package emit.
var without = regexp.MustCompile(`^(strings\.Builder\.Cap|strings\.Replacer\.WriteString|io\.Pipe.*|strconv\..*Complex|sync\.(NewCond|Cond\..*|Map\..*|WaitGroup\.Go))$`)

// The files that ask what listPackages doesn't. The first two are for the page of package fmt,
// which also asks package strconv.
//
//go:embed print.go parse.go values/packages.go values/parsing.go values/sorting.go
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
)

// listPackages lists the functions of Go's own packages. What a plain function gets comes
// from the types of its parameters, so that this also asks what a later version of Go adds.
// The functions in package values do the rest, and each name has to be somewhere.
func listPackages() {
	imp := importer.ForCompiler(token.NewFileSet(), "source", nil)
	hand := ""
	fs.WalkDir(byHand, ".", func(name string, d fs.DirEntry, err error) error {
		text, _ := byHand.ReadFile(name)                            // none for the directory
		hand += strings.ReplaceAll(string(text), "lists.", "list.") // that is package container/list
		return err
	})
	var missing []string
	for i, path := range packages {
		p, err := imp.Import(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "grid:", err)
			os.Exit(1)
		}
		for _, name := range p.Scope().Names() {
			o := p.Scope().Lookup(name)
			full := p.Name() + "." + name
			if !o.Exported() || without.MatchString(full) {
				continue
			}
			mentioned := regexp.MustCompile(`\b` + regexp.QuoteMeta(full) + `\b`).MatchString(hand)
			switch o := o.(type) {
			case *types.Func:
				if (i > 5 || !plain(full, o.Signature())) && !mentioned {
					missing = append(missing, full)
				}
			case *types.Var:
				if !variable(full, o.Type()) && !mentioned {
					missing = append(missing, full)
				}
			case *types.TypeName:
				if types.IsInterface(o.Type()) {
					continue
				}
				for m := range types.NewMethodSet(types.NewPointer(o.Type())).Methods() {
					name := m.Obj().Name()
					if m.Obj().Exported() && !without.MatchString(full+"."+name) && !strings.Contains(hand, "."+name+"(") {
						missing = append(missing, full+"."+name)
					}
				}
			}
		}
	}
	if missing != nil {
		fmt.Fprintf(os.Stderr, "grid: nothing in package values asks %s\n", strings.Join(missing, ", "))
		os.Exit(1)
	}

	for _, name := range []string{"Builders", "Readers", "Buffers", "Replacers", "Copies", "Floats", "Strings", "ListOf", "Rings", "Heaps"} {
		add(name, []string{"seed", "5000"}, name+"(s, Dice(seed))")
	}
	add("Sorts", []string{"seed", "30", "size", "[]int{0, 1, 2, 3, 5, 8, 11, 12, 13, 20, 49, 50, 51, 100, 300}"}, "Sorts(s, seed, size)")
	add("Sorts_long", []string{"seed", "20"}, "Sorts(s, seed, 3000)")
	add("Slowly", []string{"size", "[]int{5, 13, 60, 300}"}, "Slowly(s, size)")
	add("Locks", []string{"which", "10"}, "Locks(s, which)")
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
