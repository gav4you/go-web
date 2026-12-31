package values

// Blocks has the first and the last letters of blocks with 1,024 letters, and Beside has what can
// stand behind them. With the flag u, patterns in WebKit 2.50 to 2.52 take a letter of the block
// U+F800 and one of the block U+FC00 for a single letter, and also one half of a letter with
// such a neighbour.
var (
	Blocks = []string{"a", "é", "\u2028", "\ud7ff", "\uf7ff", "\uf800", "\uf8ff", "\uf900", "ﬀ", "\ufbff", "\ufc00", "，", "\ufffd", "\uffff", "\U00010000", "💂", "📂", "\U0010ffff"}
	Beside = append([]string{"", "\x80", "\xa9", "\xc3", "\xff", "\xe4\xb8", "\xf0\x9f\x98", "\xed\xa0\x80"}, Blocks...)
)
