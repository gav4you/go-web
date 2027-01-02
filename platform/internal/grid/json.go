package main

import (
	"fmt"
	"strconv"

	"github.com/gav4you/go-web/platform/internal/grid/marshal"
)

// Types that JSON is read into and written from, by the names that their functions get.
var jsonTypes = [][2]string{
	{"bool", "bool"}, {"Bool", "marshal.Bool"},
	{"int8", "int8"}, {"int16", "int16"}, {"int32", "int32"}, {"int64", "int64"}, {"int", "int"}, {"Num", "marshal.Num"},
	{"uint8", "uint8"}, {"uint16", "uint16"}, {"uint32", "uint32"}, {"uint64", "uint64"}, {"uint", "uint"}, {"uintptr", "uintptr"}, {"Word", "marshal.Word"}, {"Long", "marshal.Long"},
	{"float64", "float64"}, {"float32", "float32"}, {"Real", "marshal.Real"}, {"Deg", "marshal.Deg"},
	{"wave", "complex128"}, {"Wave", "marshal.Wave"}, {"waves", "[]complex64"}, {"byWave", "map[string]complex128"}, {"toWave", "*complex128"}, {"Waved", "marshal.Waved"},
	{"string", "string"}, {"Tag", "marshal.Tag"}, {"any", "any"}, {"Empty", "marshal.Empty"},
	{"ints", "[]int"}, {"strings", "[]string"}, {"anys", "[]any"}, {"rows", "[][]int"}, {"floats", "[]float32"}, {"Names", "marshal.Names"}, {"Nest", "marshal.Nest"},
	{"bytes", "[]byte"}, {"Bytes", "marshal.Bytes"}, {"ofByte", "[]marshal.Byte"}, {"uppers", "[]marshal.Upper"}, {"points", "[]marshal.Point"}, {"temps", "[]marshal.Temp"},
	{"three", "[3]int"}, {"two", "[2]string"}, {"twoBytes", "[2]byte"}, {"none", "[0]int"}, {"Row", "marshal.Row"}, {"inners", "[2]marshal.Inner"},
	{"table", "map[string]int"}, {"objects", "map[string]any"}, {"texts", "map[string]string"}, {"numbered", "map[int]int"}, {"byUpper", "map[marshal.Upper][]int"}, {"Table", "marshal.Table"}, {"Loop", "marshal.Loop"}, {"byName", "map[string]marshal.Inner"}, {"tables", "map[int8]map[string]*int"},
	{"toInt", "*int"}, {"toText", "**string"}, {"toAny", "*any"}, {"toList", "*[]int"}, {"toInner", "*marshal.Inner"}, {"toPoint", "*marshal.Point"}, {"toTemp", "*marshal.Temp"}, {"toBytes", "*[]byte"},
	{"nothing", "struct{}"}, {"Inner", "marshal.Inner"}, {"Plain", "marshal.Plain"}, {"Tagged", "marshal.Tagged"}, {"Cases", "marshal.Cases"}, {"Embeds", "marshal.Embeds"}, {"Pointed", "marshal.Pointed"}, {"Closed", "marshal.Closed"},
	{"Clash", "marshal.Clash"}, {"Outer", "marshal.Outer"}, {"Tree", "marshal.Tree"}, {"Funcs", "marshal.Funcs"}, {"Dated", "marshal.Dated"}, {"Placed", "marshal.Placed"}, {"Upped", "marshal.Upped"},
	{"Upper", "marshal.Upper"}, {"Hex", "marshal.Hex"}, {"Point", "marshal.Point"}, {"Temp", "marshal.Temp"}, {"Heat", "marshal.Heat"}, {"Spot", "marshal.Spot"}, {"Literal", "marshal.Literal"}, {"Fails", "marshal.Fails"}, {"Unsure", "marshal.Unsure"},
	{"Adds", "marshal.Adds"}, {"Zeroed", "marshal.Zeroed"}, {"Zeroing", "marshal.Zeroing"}, {"Several", "marshal.Several"}, {"Half", "marshal.Half"}, {"Wrong", "marshal.Wrong"}, {"Dressed", "marshal.Dressed"}, {"Ready", "marshal.Ready"}, {"Renamed", "marshal.Renamed"},
	{"raw", "json.RawMessage"}, {"number", "json.Number"}, {"numbers", "[]json.Number"}, {"raws", "map[string]json.RawMessage"}, {"time", "time.Time"}, {"toTime", "*time.Time"}, {"span", "time.Duration"}, {"month", "time.Month"},
	{"Reads", "marshal.Reads"}, {"Says", "marshal.Says"}, {"Writes", "marshal.Writes"}, {"Texts", "marshal.Texts"}, {"error", "error"}, {"func", "func()"},
}

// Those that can be the key of a map.
var jsonKeys = []string{
	"string", "Tag", "int", "int8", "int16", "int64", "Num", "uint8", "uint32", "uint64", "Word", "Long", "Upper", "Hex", "Unsure", "Literal", "bool", "Bool", "number", "month",
	"any", "Empty", "Point", "Temp", "Heat", "Spot", "Adds", "Fails", "two", "twoBytes", "Row", "nothing", "time", "span", "Reads", "Says", "Writes", "Texts", "error", "wave", "Wave",
}

// Those that a map can have more than once.
var (
	jsonTwins = []string{"float64", "float32", "Real", "Deg"}
	jsonAimed = []string{"int", "string", "Tag", "float64", "Deg", "bool", "any", "Empty", "Upper", "Hex", "Unsure", "Point", "Temp", "Heat", "Spot", "two", "bytes", "Bytes", "ints", "Table", "number", "time", "func", "Texts", "error", "wave"}
)

// Structs, and names for their fields.
var jsonNames = [][2]string{
	{"Plain", "EmbedsKeys"}, {"Tagged", "TaggedKeys"}, {"Cases", "CasesKeys"}, {"Embeds", "EmbedsKeys"}, {"Pointed", "EmbedsKeys"}, {"Closed", "EmbedsKeys"}, {"Clash", "EmbedsKeys"}, {"Outer", "EmbedsKeys"},
	{"Funcs", "EmbedsKeys"}, {"Dated", "EmbedsKeys"}, {"Placed", "EmbedsKeys"}, {"Upped", "EmbedsKeys"}, {"Zeroed", "EmbedsKeys"}, {"Half", "EmbedsKeys"}, {"Waved", "EmbedsKeys"}, {"Dressed", "EmbedsKeys"}, {"Ready", "EmbedsKeys"}, {"Renamed", "EmbedsKeys"},
}

// listJSON asks everything about JSON. Its types and texts are in package marshal.
func listJSON() {
	types := map[string]string{}
	for _, t := range jsonTypes {
		types[t[0]] = t[1]
		add("Read_"+t[0], []string{"x", "marshal.All"}, "marshal.Read[TYPE](s, x)", t[1])
		add("Place_"+t[0], []string{"x", "marshal.Few", "first", strconv.Itoa(len(marshal.FrameKeys))}, "marshal.Place[TYPE](s, x, first)", t[1])
		add("Again_"+t[0], []string{"x", "marshal.Short", "first", "marshal.Firsts"}, "marshal.Again[TYPE](s, first, x)", t[1])
	}
	for _, name := range jsonKeys {
		add("Keyed_"+name, []string{"x", "marshal.Keys", "y", "marshal.Keys"}, "marshal.Keyed[TYPE](s, x, y)", types[name])
	}
	for _, name := range jsonTwins {
		add("Twins_"+name, []string{"x", "marshal.Keys", "y", "marshal.Keys"}, "marshal.Twins[TYPE](s, x, y)", types[name])
	}
	for _, name := range jsonAimed {
		add("Aimed_"+name, []string{"x", "marshal.Keys", "y", `[]string{"", "7", "1.5", "null", "x"}`}, "marshal.Aimed[TYPE](s, x, y)", types[name])
	}
	for _, t := range jsonNames {
		add("Named_"+t[0], []string{"x", "marshal." + t[1], "y", "marshal." + t[1], "text", "marshal.Values"}, "marshal.Named[TYPE](s, x, y, text)", types[t[0]])
	}
	add("Spoiled", []string{"at", strconv.Itoa(len(marshal.Whole) + 1), "how", "3", "x", "marshal.Spoils"}, "marshal.Spoiled(s, marshal.Whole, at, how, x)")
	add("Deep", []string{"levels", "[]int{9998, 9999, 10000, 10001}", "kind", "3"}, "marshal.Deep(s, levels, kind)")
	add("Strange", []string{"get", "marshal.Unusual"}, "marshal.Strange(s, get)")
	add("Within", []string{"x", "marshal.Selves", "room", "4"}, "marshal.Within(s, x, room)")
	add("Cut", []string{"element", "marshal.Elements", "blanks", "24", "more", "[]int{9, 70, 700}", "tokens", "[]bool{false, true}"}, "marshal.Cut(s, element, blanks, more, tokens)")
	add("Nowhere", []string{"kind", "8", "times", "5"}, "marshal.Nowhere(s, kind, times)")
	for i, name := range []string{"Random", "Stream", "Lines", "Paths", "Mixed"} {
		add(name, []string{"seed", "10000"}, fmt.Sprintf("marshal.%s(s, Dice(%d+seed))", name, i*10000))
	}
}
