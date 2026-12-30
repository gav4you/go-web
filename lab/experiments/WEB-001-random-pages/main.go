// Command WEB-001-random-pages writes random pages, and compares what they do with Go and with Go Web.
//
//	go run .                         the smallest page of every mistake that was found, and 500 random ones
//	go run . -seed 1000 -pages 200   other random ones
//	go run . -goweb DIR              with the Go Web in this directory, and not the one of this repository
//	go run . -apart                  random ones in which nothing points to most of the structs
//	go run . -page FILE              only the page in this file
//	go run . -forms                  every form of a value next to a call that changes it, and nothing random
//	go run . -copies                 every way to copy a struct or an array, and then to change one of the two
//	go run . -embedded               all pairs of things that can happen to a struct that embeds something
//	go run . -lists                  the same for a list, whose elements other lists may share
//	go run . -maps                   the same for a map
//	go run . -loops                  the same for a loop and what happens in its rounds
//	go run . -json                   thousands of texts in JSON, right ones and wrong ones, read into all kinds of fields
//	go run . -values                 all calculations with numbers at the edges of every type, and with texts
//	go run . -site DIR               writes the pages into this directory, too, as a website for browsers
//
// With -shrink, a page that fails gets as small as possible. With -mistakes 10, it puts every tenth small
// mistake into Go Web, one at a time, and says which of them the random pages notice. With -mistakes 10 -json, it asks
// 500 of the pages with JSON instead, and only about the JavaScript that Go Web adds to pages.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type options struct {
	goweb, page, site string
	seed              uint64
	pages, nth        int
	shrink, apart     bool
	sets              []set
}

func main() {
	var o options
	flag.StringVar(&o.goweb, "goweb", "../../..", "the directory with Go Web's folder platform")
	flag.Uint64Var(&o.seed, "seed", 1, "the number of the first random page")
	flag.IntVar(&o.pages, "pages", 500, "how many random pages")
	flag.BoolVar(&o.apart, "apart", false, "nothing in the random pages points to most of their structs")
	flag.StringVar(&o.page, "page", "", "only the page in this file, such as testdata/copy-pointer.go")
	for _, s := range sets {
		flag.BoolFunc(s.name, s.usage+", and nothing random", func(string) error {
			o.sets = append(o.sets, s)
			return nil
		})
	}
	flag.StringVar(&o.site, "site", "", "write the pages into this directory, as a website that says in any browser if they do the same there")
	flag.BoolVar(&o.shrink, "shrink", false, "make the pages that fail smaller")
	flag.IntVar(&o.nth, "mistakes", 0, "put every nth small mistake into Go Web, and say which ones the pages notice")
	flag.Parse()
	ok, err := run(o)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

func run(o options) (bool, error) {
	c, err := newChecker()
	if err != nil {
		return false, err
	}
	c.split = o.apart
	dir, err := os.MkdirTemp("", "WEB-001")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	// Thousands of pages would fill Go's own cache with gigabytes.
	os.Setenv("GOCACHE", filepath.Join(dir, "cache"))
	if o.nth > 0 {
		pages := c.samples(o.seed, o.pages)
		if len(o.sets) > 0 {
			if pages, err = spread(c, o.sets, o.pages); err != nil {
				return false, err
			}
		}
		return true, mistakes(c, dir, o.goweb, o.seed, pages, o.nth, len(o.sets) > 0)
	}
	p, err := newPlatform(c, filepath.Join(dir, "new"), o.goweb)
	if err != nil {
		return false, err
	}
	if o.page != "" {
		one, err := readSample(o.page)
		if err != nil {
			return false, err
		}
		_, ok, err := try(c, p, 1, func(int) []sample { return []sample{one} }, nil, o.shrink)
		return ok, err
	}

	samples, err := readSamples("testdata")
	if err != nil {
		return false, err
	}
	if o.site != "" {
		p.site = &website{dir: o.site} // with a page of its own that has to differ
	} else if err := notices(c, filepath.Join(dir, "old"), samples); err != nil {
		return false, err
	}
	ok, err := o.compare(c, p, samples)
	if p.site != nil {
		err = errors.Join(err, p.site.done())
	}
	return ok, err
}

// compare compares all pages of the sets, or the small pages and random ones.
func (o options) compare(c *checker, p platform, samples []sample) (bool, error) {
	if len(o.sets) > 0 {
		all := true
		for _, s := range o.sets {
			ok, err := s.compare(c, p, o.shrink)
			if err != nil {
				return false, err
			}
			all = all && ok
		}
		return all, nil
	}
	first, ok, err := try(c, p, 1, func(int) []sample { return samples }, nil, o.shrink)
	if err != nil {
		return false, err
	}
	random, right, err := try(c, p, (o.pages+batch-1)/batch, func(i int) []sample {
		return c.samples(o.seed+uint64(i*batch), min(batch, o.pages-i*batch))
	}, c.without, o.shrink)
	fmt.Print(count([]string{fmt.Sprint(len(first), " small pages"), fmt.Sprint(len(random), " random ones")}, first, random))
	fmt.Print(takenOut(random))
	return ok && right, err
}

// takenOut says how much of some pages Go Web refused.
func takenOut(answers []answer) string {
	lines, cut := 0, 0
	for _, a := range answers {
		lines, cut = lines+a.lines, cut+a.cut
	}
	return fmt.Sprintf("Go Web refused %.1f%% of the lines of these %d pages, and they were taken out before the comparison.\n", 100*float64(cut)/float64(max(lines, 1)), len(answers))
}

// notices returns an error if an old version with some of the mistakes seems to be right, because then this
// program wouldn't notice a mistake.
func notices(c *checker, dir string, samples []sample) error {
	for _, name := range oldMistakes {
		if !slices.ContainsFunc(samples, func(s sample) bool { return s.name == name }) {
			return fmt.Errorf("testdata has no %s, which the old version gets wrong", name)
		}
	}
	if err := getOld(dir); err != nil {
		return err
	}
	p, err := newPlatform(c, dir, dir)
	if err != nil {
		return err
	}
	answers, err := p.compareAll(samples, nil)
	if err != nil {
		return err
	}
	for i, s := range samples {
		mistake := slices.Contains(oldMistakes, s.name)
		if v := answers[i].verdict; mistake != v.bad() {
			return fmt.Errorf("this should be able to tell a right version from a wrong one, but with the old one, %s gives: %s", s.name, v)
		}
	}
	return nil
}

// try compares batches of pages, and shows those where Go Web or Go is wrong. It returns all answers, and
// true if Go Web is never wrong.
func try(c *checker, p platform, batches int, make func(i int) []sample, repair func(string, ...int) string, small bool) ([]answer, bool, error) {
	var lock sync.Mutex
	var all []answer
	ok := true
	one := func(i int) error {
		some := make(i)
		answers, err := p.compareAll(some, repair)
		if err != nil {
			return fmt.Errorf("%s to %s: %w", some[0].name, some[len(some)-1].name, err)
		}
		for i, a := range answers {
			if p.site != nil {
				if err := p.site.add(some[i], a); err != nil {
					return err
				}
			}
			if why := a.hidden(p.ends); why != "" {
				lock.Lock()
				fmt.Printf("%s: nobody compares the rest of this page, because %s\n", some[i].name, why)
				ok = false
				lock.Unlock()
			}
			if fine := repair != nil || strings.Contains(some[i].code, "Go Web may refuse this"); a.verdict < itself && (fine || a.verdict != refused) {
				continue
			}
			text := fmt.Sprintf("%s: %s, %s\n", some[i].name, a.verdict, a.why)
			if small {
				text += pretty(c.shrink(p, a)) + "\n"
			}
			lock.Lock()
			fmt.Print(text)
			ok = ok && (a.verdict == itself || a.verdict == sooner || a.verdict == lost)
			lock.Unlock()
		}
		for i := range answers { // there can be many
			answers[i].code, answers[i].script, answers[i].real, answers[i].web = "", "", result{}, result{}
		}
		lock.Lock()
		all = append(all, answers...)
		lock.Unlock()
		return nil
	}
	var errs []error
	const round = 20
	for first := 0; first < batches; first += round {
		errs = append(errs, each(min(round, batches-first), 3, func(i int) error { return one(first + i) }), tidy())
	}
	return all, ok, errors.Join(errs...)
}

// tidy empties Go's cache when thousands of pages have filled it, because they would fill the disk, too.
func tidy() error {
	dir, size := os.Getenv("GOCACHE"), int64(0)
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			size += info.Size()
		}
		return err
	})
	if err != nil || size < 4<<30 {
		return err
	}
	return os.RemoveAll(dir)
}
