package emit

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Many websites still have a library that changes the browser's own functions. With Prototype,
// a list has no entries, its reduce does something else, and Array.from and startsWith have no
// second argument. Date.parse gives no number with DateJS. So page code and its adapters don't
// use them. The browser check same-library runs beside such functions.
func TestOldLibraries(t *testing.T) {
	changed := regexp.MustCompile(`\.reduce(Right)?\(|\.entries\(\)|Array\.from\([^()]*(\([^()]*\))?[^()]*,|(starts|ends)With\(("[^"]*"|[^()",])*,|Date\.parse\(|new Event\(`)
	look := func(name, code string) {
		for _, found := range changed.FindAllString(code, -1) {
			t.Errorf("%s has %s", name, found)
		}
	}
	for name, code := range runtime {
		look(name, code)
		look(name+", with loose code", withLoose[name])
	}
	files, err := filepath.Glob("../*/*.js")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, file := range files {
		code, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		look(file, string(code))
	}
}
