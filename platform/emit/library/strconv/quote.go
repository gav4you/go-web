//go:build goweb

package strconv

import "unicode/utf8"

// quoted puts s between two quotation marks q, and writes with a backslash what is not
// shown as it is.
func quoted(s, q string, shown func(r rune) bool) string

func plainly(r rune) bool { return r >= ' ' && r < 0x7f }

func Quote(s string) string          { return quoted(s, `"`, IsPrint) }
func QuoteToASCII(s string) string   { return quoted(s, `"`, plainly) }
func QuoteToGraphic(s string) string { return quoted(s, `"`, IsGraphic) }

func QuoteRune(r rune) string          { return quoted(string(r), "'", IsPrint) }
func QuoteRuneToASCII(r rune) string   { return quoted(string(r), "'", plainly) }
func QuoteRuneToGraphic(r rune) string { return quoted(string(r), "'", IsGraphic) }

func AppendQuote(dst []byte, s string) []byte { return append(dst, Quote(s)...) }

func AppendQuoteToASCII(dst []byte, s string) []byte { return append(dst, QuoteToASCII(s)...) }

func AppendQuoteToGraphic(dst []byte, s string) []byte { return append(dst, QuoteToGraphic(s)...) }

func AppendQuoteRune(dst []byte, r rune) []byte { return append(dst, QuoteRune(r)...) }

func AppendQuoteRuneToASCII(dst []byte, r rune) []byte { return append(dst, QuoteRuneToASCII(r)...) }

func AppendQuoteRuneToGraphic(dst []byte, r rune) []byte {
	return append(dst, QuoteRuneToGraphic(r)...)
}

func CanBackquote(s string) bool {
	if loose() {
		if !utf8.ValidString(s) {
			return false
		}
	}
	for _, r := range s {
		if r < ' ' && r != '\t' || r == '`' || r == '\u007f' || r == '\ufeff' {
			return false
		}
	}
	return true
}

// loose reports whether a text can have bytes that are no letter, see ../../loose.go. A page
// only gets one side of an if with it.
func loose() bool

// IsPrint has the letters that native Go knows in a table, because a browser can know
// newer ones, or older ones only.
func IsPrint(r rune) bool

func IsGraphic(r rune) bool { return IsPrint(r) || broad(r) }

// broad reports whether r is one of the spaces that are not printable, but graphic.
func broad(r rune) bool
