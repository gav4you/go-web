package main

// listParse lists what package strconv reads: numbers and quoted texts. Neighbours is here because
// quoted texts are where page code looks at every letter by itself.
func listParse() {
	add("ParseInt", []string{"text", "Wholes", "base", "[]int{0, 2, 3, 7, 8, 10, 16, 35, 36, 1, 37, -1, 1 << 40}", "size", "[]int{0, 1, 2, 7, 8, 16, 31, 32, 33, 63, 64, 65, -1, 1 << 40}"}, "ReadInt(s, text, base, size)")
	add("ParseInt_10", []string{"text", "Wholes"}, "s.All(strconv.ParseInt(text, 10, 64))\ns.All(strconv.ParseInt(text, 10, 0))\ns.All(strconv.Atoi(text))")
	add("ParseInt_any", []string{"seed", "20000"}, "AnyInt(s, Dice(seed))")
	add("ParseFloat", []string{"text", "Decimals"}, "ReadFloat(s, text)")
	add("ParseFloat_size", []string{"text", "Decimals", "size", "[]int{0, 16, 128, -1}"}, "f, err := strconv.ParseFloat(text, size)\ns.F(f)\ns.All(err)")
	add("ParseFloat_halfway", []string{"seed", "3000"}, "Halfway(s, Dice(seed))")
	add("ParseFloat_any", []string{"seed", "20000"}, "AnyFloat(s, Dice(seed))")
	add("ParseComplex", []string{"text", "Twofolds"}, "ReadComplex(s, text)")
	add("ParseComplex_any", []string{"seed", "20000"}, "AnyComplex(s, Dice(seed))")
	add("ParseBool", []string{"text", `[]string{"1", "t", "T", "true", "TRUE", "True", "0", "f", "F", "false", "FALSE", "False", "", "tRUE", "yes", "2", " 1", "é"}`}, "s.All(strconv.ParseBool(text))")
	add("Unquote", []string{"text", "Quoted"}, "Quotation(s, text)")
	add("Unquote_any", []string{"seed", "20000"}, "AnyQuotation(s, Dice(seed))")
	add("Neighbours", []string{"letter", "Blocks", "next", "Beside"}, "marshal.Neighbours(s, letter, next)")
}
