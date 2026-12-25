package temperature

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct{}

// parse reads a decimal number, because strconv.ParseFloat can't be used.
func parse(text string) (float64, bool) {
	text = strings.TrimSpace(text)
	negative := strings.HasPrefix(text, "-")
	if negative {
		text = text[1:]
	}
	n, scale, digits, point := 0.0, 1.0, 0, false
	for _, c := range text {
		switch {
		case c == '.' && !point:
			point = true
		case c >= '0' && c <= '9':
			n = n*10 + float64(c-'0')
			digits++
			if point {
				scale *= 10
			}
		default:
			return 0, false
		}
	}
	if digits == 0 {
		return 0, false
	}
	n /= scale
	if negative {
		n = -n
	}
	return n, true
}

// format shows one decimal, because strconv.FormatFloat and fmt can't be used.
func format(n float64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	tenths := int(n*10 + 0.5)
	text := sign + strconv.Itoa(tenths/10)
	if tenths%10 != 0 {
		text += "." + strconv.Itoa(tenths%10)
	}
	return text
}

func open(s *State, b *web.Browser, start web.Start) {}
func celsius(s *State, b *web.Browser, e web.Event) {
	if n, ok := parse(e.Value); ok {
		b.SetValue("f", format(n*9/5+32))
	}
}
func fahrenheit(s *State, b *web.Browser, e web.Event) {
	if n, ok := parse(e.Value); ok {
		b.SetValue("c", format((n-32)*5/9))
	}
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "celsius", On: "input", ID: "c", Do: celsius},
	{Name: "fahrenheit", On: "input", ID: "f", Do: fahrenheit},
}}
