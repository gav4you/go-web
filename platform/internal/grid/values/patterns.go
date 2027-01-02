package values

import (
	"regexp"
	"strconv"
)

// Patterns are for package regexp: those of Go's own tests, usual ones, and such that need each
// part of a program or lead to a rare way through it.
var Patterns = []*regexp.Regexp{
	regexp.MustCompile(``), regexp.MustCompile(`a`), regexp.MustCompile(`ab`), regexp.MustCompile(`x`), regexp.MustCompile(`.`), regexp.MustCompile(`..`),
	regexp.MustCompile(`a+`), regexp.MustCompile(`a*`), regexp.MustCompile(`a?`), regexp.MustCompile(`a+?`), regexp.MustCompile(`a*?`), regexp.MustCompile(`a??b`),
	regexp.MustCompile(`.*`), regexp.MustCompile(`.*b`), regexp.MustCompile(`(.*).*`), regexp.MustCompile(`(.*?)b`), regexp.MustCompile(`^`), regexp.MustCompile(`$`),
	regexp.MustCompile(`^a`), regexp.MustCompile(`a$`), regexp.MustCompile(`^a*$`), regexp.MustCompile(`^$`), regexp.MustCompile(`\Aab|ba\z`), regexp.MustCompile(`^a|b$|^$`),
	regexp.MustCompile(`a|b`), regexp.MustCompile(`a|ab`), regexp.MustCompile(`ab|a`), regexp.MustCompile(`a||b`), regexp.MustCompile(`(a|ab)(b|ba)?`), regexp.MustCompile(`(a*)(a|b)`),
	regexp.MustCompile(`()`), regexp.MustCompile(`(a)`), regexp.MustCompile(`(.)(.)`), regexp.MustCompile(`((a|b)*(c))`), regexp.MustCompile(`(((a|b)*)(c))`), regexp.MustCompile(`(a)|(b)`),
	regexp.MustCompile(`(a|b)+`), regexp.MustCompile(`((a)|(b))+`), regexp.MustCompile(`((a)|b)*`), regexp.MustCompile(`a*(|(b))a*`), regexp.MustCompile(`(a)(b)?(a)?`), regexp.MustCompile(`(?:(a)|b)*?b`),
	regexp.MustCompile(`(a*)*`), regexp.MustCompile(`(a*)+`), regexp.MustCompile(`(a|b*)*`), regexp.MustCompile(`(|a)*`), regexp.MustCompile(`(|a)+`), regexp.MustCompile(`(a?)*?b`), regexp.MustCompile(`(a*|b)*`),
	regexp.MustCompile(`a{2}`), regexp.MustCompile(`a{2,3}`), regexp.MustCompile(`a{1,}?b`), regexp.MustCompile(`(ab){0,2}`), regexp.MustCompile(`(a){0}b`), regexp.MustCompile(`a{0}`), regexp.MustCompile(`(?:a{1,2}){2}`),
	regexp.MustCompile(`(?U)a+`), regexp.MustCompile(`(?U)a+?b`), regexp.MustCompile(`(?s).+`), regexp.MustCompile(`(?s)a.b`), regexp.MustCompile(`a.b`), regexp.MustCompile(`[^b]+`),
	regexp.MustCompile(`(?m)^`), regexp.MustCompile(`(?m)$`), regexp.MustCompile(`(?m)^$`), regexp.MustCompile(`(?m)^(.*)$`), regexp.MustCompile(`(?ms)^a.*b$`), regexp.MustCompile(`\n`),
	regexp.MustCompile(`\b`), regexp.MustCompile(`\B`), regexp.MustCompile(`\b.`), regexp.MustCompile(`\Ba`), regexp.MustCompile(`\b\w+\b`), regexp.MustCompile(`a\b|\bb`), regexp.MustCompile(`^\b|\B$`),
	regexp.MustCompile(`\d+`), regexp.MustCompile(`\D+`), regexp.MustCompile(`\s+`), regexp.MustCompile(`\S+`), regexp.MustCompile(`\w+`), regexp.MustCompile(`\W`), regexp.MustCompile(`[[:punct:]]+`), regexp.MustCompile(`[^[:alpha:]]`),
	regexp.MustCompile(`é`), regexp.MustCompile(`é*`), regexp.MustCompile(`[é😀]`), regexp.MustCompile(`😀+`), regexp.MustCompile(`[^😀]`), regexp.MustCompile(`[😀-😂]`), regexp.MustCompile(`日本語*`), regexp.MustCompile(`[日-語]+`),
	regexp.MustCompile(`\pL+`), regexp.MustCompile(`\PL`), regexp.MustCompile(`\p{Lu}`), regexp.MustCompile(`\p{Greek}`), regexp.MustCompile(`[\p{Han}\d]+`), regexp.MustCompile(`[^\x00-\x7F]+`),
	regexp.MustCompile(`\x{FFFD}`), regexp.MustCompile(`[\x{7F}-\x{BF}]`), regexp.MustCompile(`[\x{D800}-\x{FFFD}]`), regexp.MustCompile(`[\x{FFFF}-\x{10FFFF}]`),
	regexp.MustCompile(`(?i)a`), regexp.MustCompile(`(?i)k+`), regexp.MustCompile(`(?i)ſ`), regexp.MustCompile(`(?i)[^k]`), regexp.MustCompile(`(?i)[a-k]+`), regexp.MustCompile(`(?i)É`), regexp.MustCompile(`(?i)ab|b(?-i)a`), regexp.MustCompile(`(?i)σ`),
	regexp.MustCompile(`[^\x00-\x{10FFFF}]`), regexp.MustCompile(`a[^\x00-\x{10FFFF}]|b`), regexp.MustCompile(`(?P<one>a)(?P<two>b)?`), regexp.MustCompile(`(?P<1000000000>a)(b)`), regexp.MustCompile(`[b\x{FFFD}]`), regexp.MustCompile(`(?<e_1>.)(.)(?P<two>.)`), regexp.MustCompile(`a\Qb.\E`),
	regexp.MustCompilePOSIX(`a+|a+b`), regexp.MustCompilePOSIX(`(a|ab)(c|bcd|ba)?(b*)`), regexp.MustCompilePOSIX(`(a*)(a|aa)`), regexp.MustCompilePOSIX(`(a|b)*`), regexp.MustCompilePOSIX(`a*|b`), regexp.MustCompilePOSIX(`^`), regexp.MustCompilePOSIX(`(ab)|(a)(b)|b(a)|(b)a`),

	regexp.MustCompile(`^([^@\s]+)@([^@\s]+)\.([^@\s]+)$`), regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`), regexp.MustCompile(`(?P<year>\d{4})-(?P<month>\d{1,2})`), regexp.MustCompile(`^\s+|\s+$`), regexp.MustCompile(`\s{2,}`),
	regexp.MustCompile(`[^a-z0-9]+`), regexp.MustCompile(`(?i)\b(the|an?)\b`), regexp.MustCompile(`#([0-9a-fA-F]{2})([0-9a-fA-F]{2})([0-9a-fA-F]{2})\b`), regexp.MustCompile(`\*\*(.+?)\*\*`), regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+)\)`),
	regexp.MustCompile(`https?://[^\s<>"]+`), regexp.MustCompile(`(?m)^#+\s*(.+)$`), regexp.MustCompile(`([a-z0-9])([A-Z])`), regexp.MustCompile(`[-+]?\d+(\.\d+)?(e[-+]?\d+)?`), regexp.MustCompile(`"([^"\\]|\\.)*"`),
	regexp.MustCompile(`<(/?)(\w+)[^>]*>`), regexp.MustCompile(`\$\{(\w+)\}`), regexp.MustCompile(`\s*[,;]\s*`), regexp.MustCompile(`^(?:(\w+)=)?(.*)$`),
}

// Subjects are texts for them. The last ones have bytes that are no letter.
var Subjects = []string{
	"", "a", "b", "aa", "ab", "ba", "bb", "aaa", "aab", "aba", "abb", "baa", "bab", "bba", "bbb", "aaaa", "aaab", "aaba", "aabb", "abaa", "abab", "abba", "abbb", "baaa", "baab", "baba", "babb", "bbaa", "bbab", "bbba", "bbbb",
	"abc", "xaxbx", "aaaabaaaab", "a\nb", "\n", "\n\n", "ab\nab\n", " a  b ", "é", "aéb", "éé", "😀", "a😀b", "😀😁😂", "日本語", "日本語語a", "Σσς", "KkK", "Sſs", "ÉéE", "\ufffd", "a\ufffd\uffff", "\x00a", "ab.b",
	"john.doe@example.com", "a@b", "on 2026-12-31 or 1999-1-2", "  two  words ", "The cat and a hat", "#ff8800 #FF88001 #0f0", "**bold** and **more**", "[one](http://a.b/c?d=e) [two]()", "See https://example.com/x, \"http://y\"",
	"# Title\ntext\n## Part  \n", "someCamelCaseName2X", "-1.5e+10 7 +.5", `say "a \"b\" c" "`, "<b class=x>bold</b><br/>", "${name} $x ${1}", "a, b;c ,d,,", "key=value=1", "Straße 12, Köln",
	"@AZ[_`az{/09:", "a_b`c Z", "\U0000ffffa\U00010000b\U00010000\U0010ffff",
	"\xff", "a\xffb", "\xc3", "é\xc3a", "\xe2\x82", "\xf0\x9f\x98😀", "ab\n\xffab", "\xffk\xff", "\x80a\u0080\x7f\x81",
}

// FewSubjects are for what goes through all of them in each case.
var FewSubjects = []string{"", "a", "ab", "abab", "aab\nb", "aéb😀", "KkK Sſs", "x-1 y_2", "日本語a", "\xffa\xc3", "\x00b\ufffd\xfec"}

// Templates are what can come in the place of a match.
var Templates = []string{
	"", "-", "$", "$$", "$0", "[$0]", "$1$2", "$2$1x", "${1}x", "$1x", "${2}$${1}", "$one$two", "${one}é$two-", "$e_1", "$e_1é", "${e_1}é", "$é_1", "$01", "${01}", "$10", "$999999999", "$1000000000", "$ 1", "${1", "${}", "$}", "${ 1}", "$-", "$1$", "$é", "$😀", "日$1本", "$1日", "$1-$1", "$_", "$year/$month",
}

// PatternTexts are patterns that page code only gets to know while it runs, and some of them are
// wrong.
var PatternTexts = []string{
	"", "a", "ab*", "(a)(b)?", "(a|b)*?b", "[^a]", "[b-z]+", ".", "(?s).", "^a|b$", "(?m)^.*$", `\b\w+\b`, `\Bb`, "(?i)k", "(?i)[k-s]+", "(?i)é", `\pL+`, `\P{Lu}`, `\p{Greek}|\p{Han}`, `\p{^L}`, `\p{Letter}`, `[[:alpha:]é]`, `[[:^alpha:]]`,
	`\Qa.b\E|a`, "(?P<n>a)(?<m>b)", "(?P<n>a)(?P<n>b)", "(?P<1000000000>a)", `[b\x{fffd}]`, `[^\x{fffd}]|\x{fffd}c`, `(?s)[\x00-\x{fffc}]`, "(?U)a+b*", "a{2,}", "(a{2}){1,2}?", "a{,2}", "a{0}", "()|a", "(?:)", "[a", "[]a]", "[^]a]", "x|", "|x", "||", "(|b)*", "日本*", "[😀-😂é]", `\x{1F600}`, `\x41`, `\101`, `\n`, `\-`, "é{2}",
	`\C`, `\Z`, `\z`, `\A`, `\8`, `\1`, "\\", "[z-a]", `[a-\d]`, "[[:word:]", "[[:nope:]]", `\p{Nope}`, `\pX`, "(", ")", "a)", "(a", "(?", "(?i", "(?z)a", "(?P<n", "(?P<>a)", "(?P<1-2>a)", "(?P=n)", "(?=a)", "(?<!a)b", "a**", "a+*", "a???", "*", "+a",
	"a|*", "a{1001}", "a{2,1}", "(a{100}){100}", "(?i)(?-i)A", "(?i:a)b", "(?i-s:a.)", "a\xff", "\xff", "[\xc3]", "é\xc3", "\\Q\xff", `[\p{Lu}\d]`, `(((((((((a)))))))))`, "a#b # c", "$a^", "$^", "^*", "$+", `\b*`, "(^a)*", "(a$)*?b?",
	`[\w-]`, `[-a]`, `[a-]`, `[a-b-c]`, `[\]a]`, `\/`, `\_`, `\é`,
}

// Free says for how many elements there is room behind l. So many of them can be appended without
// a copy, and two lists that begin with l have them in common.
func Free[T any](l []T) int {
	var x T
	for n := 0; ; n++ {
		a, b := append(l, x), append(l, x)
		if &a[len(l)] != &b[len(l)] {
			return n
		}
		l = a
	}
}

// These write what package regexp has found, without package fmt. A page that prints lists with that
// has code for loose bytes.
func ShowTexts(list []string) string {
	if list == nil {
		return "nil"
	}
	t := "["
	for _, x := range list {
		t += strconv.Quote(x) + " "
	}
	return t + "]"
}

func ShowPlaces(list []int) string {
	if list == nil {
		return "nil"
	}
	t := "["
	for _, x := range list {
		t += strconv.Itoa(x) + " "
	}
	return t + "]"
}

func ShowAll[T any](list []T, show func(T) string) string {
	if list == nil {
		return "nil"
	}
	t := "["
	for _, x := range list {
		t += show(x) + " "
	}
	return t + "]"
}
