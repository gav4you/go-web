// Package order knows the rules for an order. The page runs them in the browser
// while someone fills in the form, and the server runs them again, because
// anyone can send anything to a server. It is the same Go code in both places.
package order

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gav4you/go-web/platform/web"
)

// Fields lists the questions in the order of the page.
var Fields = []string{"name", "mail", "kind", "pages", "copies", "extras", "wish"}

const (
	longest     = 80 // characters in a name
	longestWish = 1000
	fewestPages = 16
	mostPages   = 200
	mostCopies  = 500
)

// Check returns what is wrong with an order, by field. Nothing is wrong if the
// map is empty.
func Check(f web.Form) map[string]string {
	wrong := map[string]string{}
	switch name := strings.TrimSpace(f.Get("name")); {
	case name == "":
		wrong["name"] = "Please tell us your name."
	case utf8.RuneCountInString(name) > longest:
		wrong["name"] = "Please use at most " + strconv.Itoa(longest) + " letters."
	}
	switch mail := strings.TrimSpace(f.Get("mail")); {
	case mail == "":
		wrong["mail"] = "We need an address to answer you."
	case !address(mail):
		wrong["mail"] = "This doesn't look like a mail address."
	}
	switch f.Get("kind") {
	case "recipes", "guide", "story", "other":
	default:
		wrong["kind"] = "Please pick one."
	}
	if n, ok := number(f.Get("pages")); !ok || n < fewestPages || n > mostPages || n%4 != 0 {
		wrong["pages"] = "A book has " + strconv.Itoa(fewestPages) + " to " + strconv.Itoa(mostPages) + " pages, in steps of 4."
	}
	if n, ok := number(f.Get("copies")); !ok || n < 1 || n > mostCopies {
		wrong["copies"] = "We print 1 to " + strconv.Itoa(mostCopies) + " copies."
	}
	for _, x := range f["extras"] {
		if _, known := extras[x]; !known {
			wrong["extras"] = "We don't have one of these."
		}
	}
	switch wish := strings.TrimSpace(f.Get("wish")); {
	case utf8.RuneCountInString(wish) > longestWish:
		wrong["wish"] = "Please use at most " + strconv.Itoa(longestWish) + " letters."
	case wish == "" && f.Get("kind") == "other":
		// No attribute of an HTML field can ask for this.
		wrong["wish"] = "Please tell us what kind of book it is."
	}
	return wrong
}

// address reports whether a text can be a mail address. Whether it is one, only
// a mail can tell.
func address(s string) bool {
	name, host := s, ""
	if at := strings.Index(s, "@"); at >= 0 {
		name, host = s[:at], s[at+1:]
	}
	return name != "" && !strings.Contains(host, "@") && !strings.Contains(s, " ") && strings.Index(host, ".") > 0 && !strings.HasSuffix(host, ".")
}

// number reads a number as people type it.
func number(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return n, err == nil
}

// extras has the price of each extra for one copy, in cents.
var extras = map[string]int{"cover": 650, "ribbon": 120, "box": 380}

// Price returns what an order costs in cents, or false while pages or copies
// are missing or wrong.
func Price(f web.Form) (int, bool) {
	wrong := Check(f)
	if wrong["pages"] != "" || wrong["copies"] != "" || wrong["extras"] != "" {
		return 0, false
	}
	pages, _ := number(f.Get("pages"))
	copies, _ := number(f.Get("copies"))
	one := 290 + pages*4
	for _, x := range f["extras"] {
		one += extras[x]
	}
	total := one * copies
	switch {
	case copies >= 100:
		total -= total / 4
	case copies >= 20:
		total -= total / 10
	}
	return 3500 + total, true
}

// Euros writes an amount in cents.
func Euros(cents int) string {
	rest := strconv.Itoa(cents % 100)
	if len(rest) < 2 {
		rest = "0" + rest
	}
	return "€" + strconv.Itoa(cents/100) + "." + rest
}
