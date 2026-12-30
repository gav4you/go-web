package marshal

import "strings"

// All has the texts that every type reads, right and broken ones.
var All = append(append([]string{}, Few...),
	"3", "-7", "128", "-128", "-129", "255", "32767", "-32769", "65535", "65536", "2147483647", "-2147483649", "4294967295", "9007199254740991", "9007199254740993",
	"9223372036854775807", "-9223372036854775809", "18446744073709551616", "123456789012345678901234567890", "1.0", "1e+2", "1e-2", "1e20", "1e21", "1e-6", "1e-7", "1000000000000000000000",
	"3.4028235e38", "3.4028236e38", "1.7976931348623157e308", "1.8e308", "5e-324", "1e-400", "0.30000000000000004", "16777217", "0e5", "-0.0", "-1E-2", "100.000",
	`"é😀"`, `"\u00e9\ud83d\ude00"`, `"\ud83d"`, `"\ud83dx"`, `"\ud800\u0041"`, `"\ude00\ud83d"`, `"\u0000\u001f"`, "\"\x7f\u2028\"", "\"a\xffb\"", "\"\xc3\"", "\"\xed\xa0\x80\"", `"\"\\\/\b\f\n\r\t"`, `"<&>"`, `"\u003c"`,
	`"TRUE"`, `"True"`, `"0"`, `"-0"`, `"007"`, `"+5"`, `" 1"`, `"1 "`, `"1.5"`, `"1e2"`, `"-1.0"`, `"0x10"`, `"1_0"`, `"NaN"`, `"Infinity"`, `"-Inf"`, `"99999999999999999999"`, `"1e999"`, `"300"`, `"."`, `"-"`,
	`"\"\""`, `"\"a"`, `"\"a\"b"`, `" \"a\""`, `"\"\\ud800\""`, `"\"\\x\""`, `"[1]"`, `"nul"`, `" null"`, `"\u006eull"`, `"{}"`,
	`"AQI"`, `"AQI="`, `"AQ\nID"`, `"AQID===="`, `"_-__"`, `"+/+/"`, `"AR=="`, `"A"`, `"="`,
	`"2024-02-29T10:00:00Z"`, `"2024-02-30T10:00:00Z"`, `"2024-02-29T10:00:00.123456789+05:30"`, `"2024-02-29"`, `"2024-02-29T10:00:00,5Z"`, `"2024-02-29T1:00:00Z"`, `"0000-01-01T00:00:00Z"`, `"2024-02-29T10:00:00-23:59"`, `"2024-02-29T10:00:00+24:00"`,
	`[1,2,3]`, `[1,"x",3]`, `["a","b","c"]`, `["a",null]`, `[true,false,true]`, `[[],[1],[2,3]]`, `[{},{"X":1},{"Y":"b"}]`, `[1.5,2.5]`, `[-1,300]`, `[ 1 , 2 ]`, "\t[\n1\r]\n", `[null,null,null]`, `[[[[]]]]`,
	`{"X":1,"Y":2}`, `{"X":"a","Y":"b"}`, `{"x":1,"y":"b"}`, `{"a":1,"b":null}`, `{"a":"b"}`, `{"a":{"X":1}}`, `{"a":[1]}`, `{"a":1,"a":2}`, `{ "a" : 1 }`, `{"1":2,"-3":4}`, `{"A":1,"B":"b","C":true,"D":1.5}`, `{"A":"1","B":2,"C":null,"D":"x"}`, `{"":0}`, `{"a":{"b":{"c":[1,{"d":null}]}}}`,
	`{"Name":"a","Kids":[{"Name":"b"},{"Name":"c","Kids":[]}],"up":{"Name":"d"},"More":{"e":{"Name":"f"},"g":null}}`,
	// Broken texts.
	"", " ", "x", "nul", "nulls", "tru", "falsy", "True", "1 2", "-", "+1", "01", "-01", "1.", ".5", "1.x", "1e", "1e+", "1ex", "0x1", "1,", `"`, `"a`, `"\`, `"\x"`, `"\u12"`, `"\u12G4"`, "\"a\nb\"", "\"\t\"", `'a'`, `"a"b`,
	"[", "[1", "[1,", "[1,]", "[,1]", "[1 2]", "[1}", "]", "[]]", "{", `{"a"`, `{"a":`, `{"a":1`, `{"a":1,`, `{"a":1,}`, `{,}`, `{a:1}`, `{1:2}`, `{"a" 1}`, `{"a":}`, `{"a":1]`, `{"a":1 "b":2}`, "}", "{}}", `{"a\x":1}`, "é", "\xff", "\u00a0", "\ufeff1", "/", "null null", `{"a":[1,{"b":tru}]}`,
)

// Few has some that are different from each other for many types.
var Few = []string{
	"null", "true", "false", "0", "-0", "1", "-1", "127", "256", "32768", "2147483648", "4294967296", "9223372036854775808", "18446744073709551615", "-9223372036854775808",
	"1.5", "0.1", "1e0", "1E2", "1e999", `""`, `"a"`, `"x"`, `"1"`, `"-1"`, `"256"`, `"true"`, `"false"`, `"null"`, `"\"a\""`, `"\"null\""`, `"AQID"`, `"a\u00e9\n"`, `"\ud83d\ude00"`, `"\ud800x"`, `"2024-02-29T10:00:00+01:00"`,
	"[]", "[1]", "[1,2]", "[null]", `["a"]`, "[true]", "[[1]]", `[{"X":1}]`, "[1,2,3,4]", "{}", `{"a":1}`, `{"1":2}`, `{"X":5}`, `{"N":5}`, `{"a":{}}`, `{"a":null}`, `{"X":[1],"N":{}}`,
}

// Firsts fill a variable before it gets another text.
var Firsts = []string{
	"7", `"7"`, `"null"`, "true", "2.5", "[1,2,3]", `["a","b"]`, `[[1,2],[3]]`, `[{"X":1,"Y":2},{"X":3}]`, `{"a":1,"b":2}`, `{"1":{"X":4},"a":[1]}`, `{"X":1,"Y":2,"N":3}`, `"AQIDBA=="`, `{"A":1,"B":"b","C":true,"D":1.5}`,
	`{"Name":"a","Kids":[{"Name":"b"},{"Name":"c"}],"up":{"Name":"d"},"More":{"e":{"Name":"f"}}}`, `{"one":1,"Four":"f","five":"5","seven":"true","nine":"9","ten":{"a":1},"eleven":[1,2]}`, `{"X":1,"Z":[1,2],"other":{"x":3},"y":"y","Tag":"t","V":4,"W":5}`,
}

// Short are those that go into a variable that is filled already.
var Short = []string{
	"null", "false", "0", "8", "1e999", `""`, `"8"`, `"null"`, `"x"`, `"\"a\""`, `"BQ=="`, "[]", "[4]", "[4,5,6,7]", "[null,8]", `[{"X":9},{}]`, `[[5],[6,7,8]]`, `["c",1]`, "{}", `{"a":3}`, `{"b":null,"c":4}`, `{"1":{"Y":5}}`, `{"X":6}`, `{"Y":null,"N":"x"}`, `{"A":null,"D":2}`,
	`{"Kids":[{"Up":{}},{"Name":"z"},{}],"up":{"up":{"Name":"q"}},"More":{"e":{"Kids":[]},"h":{}}}`, `{"one":null,"nine":null,"ten":[1],"eleven":[],"table":{"a":5}}`, `{"X":2,"Z":[3],"other":{"W":4},"y":null,"V":null}`, "[1,", "{",
}

// Keys are names for all kinds of maps.
var Keys = []string{
	"", "a", "A", "é", "x", "1", "-1", "0", "-0", "7", "007", "+7", " 1", "1 ", "127", "128", "255", "256", "9223372036854775807", "9223372036854775808", "1.5", "1e2", "1e999", "0x10", "1_0", "NaN", "true", "false", "null", `\"q\"`, `\u0061`, `\ud800`, "\xff", "a/b~c", "ff", "FF", "2024-02-29T10:00:00Z", "[1,2]", "1h", "<&>",
}

// TaggedKeys and the others are names for the fields of structs, right ones and some that only
// look like them.
var (
	TaggedKeys = []string{"one", "ONE", "One", "Two", "-", "-,", "Three", "Four", "four", "five", "Five", "Six", "six", "seven", "eight", "nine", "ten", "eleven", "time", "SaMe", "same", "Same", "Every", "every_one", "everyone", "EVERY-ONE", "é<&>", "É<&>", "table", "Table", "hidden"}
	CasesKeys  = []string{"name", "NAME", "Name", "nAmE", "key", "KEY", "\u212aey", "\u212aEY", "key_word", "KEYWORD", "Key-Word", "", "nam", "name ", "\\u006eame", "\u017f"}
	EmbedsKeys = []string{"X", "x", "Y", "y", "Z", "W", "other", "Other", "Inner", "inner", "Tag", "tag", "V", "N", "L", "R", "Time", "Point", "Upper", "A", "F"}
)

// Values are for fields of every kind.
var Values = []string{"1", `"2"`, `"a"`, "null", "true", `{"X":1,"x":2}`, "[3]", "1.5"}

// Text puts a JSON text together. Now and then there is a mistake in it.
func Text(roll func(int) int) string {
	text := piece(roll, 4)
	if roll(3) == 0 {
		at := roll(len(text) + 1)
		rest := text[at:]
		if rest != "" && roll(2) == 0 {
			rest = rest[1:]
		}
		text = text[:at] + []string{"", "", "1", `"`, ",", ":", "[", "]", "{", "}", " ", "\\", "\n", "e", "-", ".", "\xff", "é", "null", "\\u", "N", "\x01"}[roll(22)] + rest
		if roll(8) == 0 {
			text = text[:roll(len(text)+1)]
		}
	}
	return text
}

func piece(roll func(int) int, deep int) string {
	blank := func() string {
		if roll(6) > 0 {
			return ""
		}
		return []string{" ", "\n", "\t", "\r\n", "   "}[roll(5)]
	}
	kind := roll(10)
	if deep == 0 {
		kind = roll(5)
	}
	switch kind {
	case 0:
		return []string{"null", "true", "false"}[roll(3)]
	case 1, 2:
		return number(roll)
	case 3, 4:
		return `"` + letters(roll) + `"`
	case 5, 6, 7:
		var list []string
		for range roll(4) {
			list = append(list, blank()+piece(roll, deep-1)+blank())
		}
		return "[" + strings.Join(list, ",") + blank() + "]"
	}
	var list []string
	for range roll(5) {
		name := []string{"X", "Y", "y", "a", "Name", "Kids", "up", "More", "A", "B", "1", "N", "other", "Z", ""}[roll(15)]
		if roll(8) == 0 {
			name = letters(roll)
		}
		list = append(list, blank()+`"`+name+`"`+blank()+":"+blank()+piece(roll, deep-1)+blank())
	}
	return "{" + strings.Join(list, ",") + "}"
}

func number(roll func(int) int) string {
	text := []string{"", "", "-"}[roll(3)] + []string{"0", "1", "7", "42", "255", "1234567", "9007199254740993", "18446744073709551615", "12345678901234567890123"}[roll(9)]
	if roll(3) == 0 {
		text += []string{".0", ".5", ".125", ".1", ".000001", ".99999999999999999"}[roll(6)]
	}
	if roll(5) == 0 {
		text += []string{"e0", "E5", "e+2", "e-3", "e20", "e-8", "e308", "e400", "e-400"}[roll(9)]
	}
	return text
}

func letters(roll func(int) int) string {
	text := ""
	for range roll(5) {
		text += []string{"a", "bc", " ", "é", "😀", `\n`, `\"`, `\\`, `\/`, `\u0041`, `\u00e9`, `\u2028`, `\ud83d\ude00`, `\ud83d`, `\uDE00`, "<", "&", ">", "\u2028", "\u2029", "\xff", "\xc3", "\x7f", "1", "null"}[roll(25)]
	}
	return text
}
