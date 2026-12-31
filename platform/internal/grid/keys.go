package main

import (
	"strconv"
	"strings"
)

// keyKinds are the types of keys for maps, with the lists in package values, and what is known about
// the printed map: 2 is all of it, 1 only that its order can be another one each time. Page code
// can't print a unique.Handle.
var keyKinds = []struct {
	name, of string
	shown    int
}{
	{"bool", "KeyBools", 2}, {"int8", "KeyInt8s", 2}, {"int", "KeyInts", 2}, {"uint64", "KeyUints", 2},
	{"string", "KeyTexts", 2}, {"float64", "KeyFloats", 2}, {"float32", "KeyHalves", 2}, {"Deg", "KeyDegs", 2},
	{"complex128", "KeyWaves", 2}, {"complex64", "KeyRipples", 2}, {"Damped", "KeyDampeds", 2}, {"[1]Wave", "KeyPonds", 2},
	{"Pair", "KeyPairs", 2}, {"Cell", "KeyCells", 2}, {"Cube", "KeyCubes", 2}, {"Hidden", "KeyHiddens", 2},
	{"[2]string", "KeyTwos", 2}, {"[2]float64", "KeyReals", 2}, {"[0]int", "KeyEmpties", 2}, {"None", "KeyNones", 2},
	{"Weighed", "KeyWeights", 2}, {"*Pair", "KeyLeads", 1}, {"Inner", "KeyInners", 1}, {"Outer", "KeyOuters", 2},
	{"any", "Any", 1}, {"any", "Some", 1}, {"Shape", "Shapes", 1}, {"error", "KeyFaults", 1},
	{"[1]any", "KeyOnes", 1}, {"Boxed", "KeyBoxes", 1}, {"Mixture", "KeyMixes", 1}, {"Nested", "KeyNests", 1},
	{"any", "KeyNumbers", 2}, {"any", "KeyWords", 2}, {"any", "KeyParts", 2}, {"any", "KeyTruths", 2},
	{"any", "KeyThings", 2}, {"any", "KeySeas", 2}, {"[2]any", "KeyTuples", 2}, {"Shape", "KeyRights", 2},
	{"unique.Handle[string]", "KeyHandles", 0}, {"unique.Handle[any]", "KeyMarks", 0},
}

// fixedKeys are three keys of each type that can stand in a literal as they are.
var fixedKeys = []struct {
	name, of string
	keys     [3]string
}{
	{"int", "int", [3]string{"5", "0", "-1"}},
	{"byte", "byte", [3]string{"'a'", "0", "255"}},
	{"string", "string", [3]string{`"a"`, `""`, `"a" + "b"`}},
	{"Tag", "Tag", [3]string{`"a"`, `""`, `"\xff"`}},
	{"float64", "float64", [3]string{"0", "1.5", "5"}},
	{"Deg", "Deg", [3]string{"0", "-1.5", "1 << 60"}},
	{"complex128", "complex128", [3]string{"0", "5i", "1.5 - 5i"}},
	{"waves", "any", [3]string{"5i", "complex64(5i)", "[1]Wave{5}"}},
	{"Pair", "Pair", [3]string{"{}", `{X: 5}`, `Pair{5, "a"}`}},
	{"Weighed", "Weighed", [3]string{"{}", "{F: 0.5}", "{0, 5}"}},
	{"array", "[2]int", [3]string{"{}", "{1: 5}", "{5, 5}"}},
	{"deep", "[1]Outer", [3]string{"{}", "{{Pair: Pair{X: 5}}}", "{0: {Z: 5}}"}},
	{"any", "any", [3]string{"5", `"a"`, "nil"}},
	{"numbers", "any", [3]string{"int8(5)", "5.0", "Num(5)"}},
	{"structs", "any", [3]string{"Pair{}", "[2]int{5}", `Boxed{In: 5}`}},
	{"anys", "[2]any", [3]string{"{}", "{5}", "{1: nil, 0: 6}"}},
	{"Boxed", "Boxed", [3]string{"{}", "{In: nil, Two: [2]any{5}}", "{In: 5}"}},
	{"Mixture", "Mixture", [3]string{"{}", `{S: "a"}`, `{A: 5}`}},
	{"error", "error", [3]string{"nil", `Tag("a")`, "Long(5)"}},
	{"Shape", "Shape", [3]string{"Num(5)", "nil", "Num(0)"}},
	{"pointer", "*Pair", [3]string{"nil", "KeyLeads[1]", "KeyLeads[2]"}},
	{"bool", "[2]bool", [3]string{"{}", "{true}", "{true, true}"}},
}

// fixedElements are elements for these keys, those of entries whose key is written as it is, and of
// the others. # is a number.
var fixedElements = []struct{ name, of, fixed, other string }{
	{"int", "int", "#", "#"}, {"string", "string", `"#"`, `"#"`}, {"float", "float64", "#.5", "#"},
	{"any", "any", "#", "#"}, {"text", "any", `"#"`, "#"}, {"nil", "any", "nil", "#"}, {"wasnil", "any", "#", "nil"},
	{"pair", "Pair", `{#, "a"}`, `{X: #}`}, {"boxed", "Boxed", "{In: #}", "{In: #}"}, {"empty", "Boxed", "{}", "{In: #}"},
	{"mixture", "Mixture", `{S: "#"}`, `{A: #}`}, {"without", "Mixture", `{nil, "#", true}`, `{A: #}`},
	{"array", "[2]int", "{1: #}", "{#}"}, {"anys", "[2]any", "{1: #}", "{#}"}, {"nils", "[2]any", "{}", "{#}"}, {"nilanys", "[2]any", "{1: nil}", "{#}"},
	{"list", "[]int", "{#}", "{#}"}, {"nolist", "[]int", "nil", "{#}"}, {"pointer", "*Pair", `{#, "a"}`, `{#, "b"}`}, {"nopointer", "*Pair", "nil", `{#, "b"}`},
	{"map", "map[int]int", "{#: 1}", "{#: 2}"}, {"error", "error", "Long(#)", `Tag("#")`}, {"noerror", "error", "nil", `Tag("#")`},
	{"shape", "Shape", "Num(#)", "Num(#)"}, {"lists", "[1][]any", "{}", "{{#}}"}, {"deep", "[1]Mixture", `{{S: "#"}}`, "{{A: #}}"},
}

// listFixed asks literals of maps in which a key stands twice, once as it is and once in a variable.
// Go puts the entries that are fixed in first, but not those in which something becomes an interface.
func listFixed() {
	for _, k := range fixedKeys {
		all := "[]" + k.of + "{" + strings.Join(k.keys[:], ", ") + "}"
		for _, e := range fixedElements {
			var entries []string
			for i, key := range k.keys {
				entries = append(entries, string(rune('x'+i))+": "+strings.ReplaceAll(e.other, "#", strconv.Itoa(2*i+1)),
					key+": "+strings.ReplaceAll(e.fixed, "#", strconv.Itoa(2*i+2)))
			}
			add("Fixed_"+k.name+"_"+e.name, []string{"x", all, "y", all, "z", all}, `
				m := map[`+k.of+`]`+e.of+`{`+strings.Join(entries, ", ")+`}
				s.I(len(m))
				for _, k := range `+all+` {
					s.T(fmt.Sprint(m[k]))
				}`)
		}
	}
}

// listKeys asks maps with keys of every type that Go can compare.
func listKeys() {
	listFixed()
	for _, k := range keyKinds {
		add("Steps_"+strings.TrimPrefix(k.of, "Key"), []string{"seed", "400"}, "Steps(s, "+k.of+", Dice(seed), "+strconv.Itoa(k.shown)+")")
		add("Finds_"+strings.TrimPrefix(k.of, "Key"), []string{"x", k.of, "y", k.of}, "Finds(s, x, y)")
		if k.shown > 0 {
			add("Shown_"+strings.TrimPrefix(k.of, "Key"), []string{"x", k.of}, "Shown(s, x)")
		}
	}
}
