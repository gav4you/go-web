package client

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/course"
)

// Report writes what each kind of page downloads, when and why.
func (s *Site) Report(w io.Writer, parts bool) error {
	home, err := s.HomePage()
	if err != nil {
		return err
	}
	lesson, err := s.CoursePage(s.Courses[0], course.Progress{})
	if err != nil {
		return err
	}
	for _, p := range []struct {
		name, code string
		html       *asset.File
		out        *emit.Output
	}{{"Home page", "home", home, s.Home}, {"Course page", "lesson", lesson, s.Lesson}} {
		fmt.Fprintf(w, "%s\n\n", p.name)
		t := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintf(t, "  when\tfile\tbytes\tcompressed\n")
		total, zipped := 0, 0
		row := func(when string, f *asset.File) {
			fmt.Fprintf(t, "  %s\t%s\t%d\t%d\n", when, f.Path, len(f.Data), f.Compressed())
			if when == "opening" {
				total += len(f.Data)
				zipped += f.Compressed()
			}
		}
		row("opening", p.html)
		for _, name := range s.Names() {
			f := s.Files[name]
			switch {
			case strings.HasPrefix(name, "assets/style-"), strings.HasPrefix(name, "assets/icon-"):
				row("opening", f)
			case strings.HasPrefix(name, "assets/"+p.code+"-") && strings.HasSuffix(name, ".js"):
				when := "opening"
				if strings.Contains(f.Trigger, "first") {
					when = f.Trigger
				}
				row(when, f)
			}
		}
		fmt.Fprintf(t, "  opening, without pictures\t\t%d\t%d\n", total, zipped)
		t.Flush()
		fmt.Fprintln(w)
		for _, m := range p.out.Modules {
			name := m.Name
			if name == "" {
				name = "opening module"
			}
			fmt.Fprintf(w, "  %s: %s\n", name, m.Why)
			if !parts {
				continue
			}
			t := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
			for _, x := range m.Parts {
				fmt.Fprintf(t, "    %d\t%s\t%s\t%s\n", x.Bytes, x.Kind, x.Name, strings.Join(x.Why, ", "))
			}
			t.Flush()
		}
		fmt.Fprintln(w)
	}
	return nil
}
