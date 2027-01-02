//go:build goweb

// Package unicode has the functions that page code does with the tables for
// strings.ToUpper and strconv.Quote, which are a lot shorter than those of this package.
package unicode

func lower(r rune) rune
func upper(r rune) rune
func title(r rune) rune

func ToLower(r rune) rune { return lower(r) }
func ToUpper(r rune) rune { return upper(r) }
func ToTitle(r rune) rune { return title(r) }

func To(_case int, r rune) rune {
	switch _case {
	case UpperCase:
		return upper(r)
	case LowerCase:
		return lower(r)
	case TitleCase:
		return title(r)
	}
	return ReplacementChar
}

func IsPrint(r rune) bool
func IsGraphic(r rune) bool { return IsPrint(r) || broad(r) }

func broad(r rune) bool
