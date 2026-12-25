// Command WEB-001-random-pages writes random pages, and compares what they do with Go and with Go Web.
//
//	go run .                         the smallest page of every mistake that was found, and 500 random ones
//	go run . -seed 1000 -pages 200   other random ones
//	go run . -goweb DIR              with the Go Web in this directory, and not the one of this repository
//	go run . -page FILE              only the page in this file
//	go run . -forms                  every form of a value next to a call that changes it, and nothing random
//
// With -shrink, a page that fails gets as small as possible. With -mistakes 10, it puts every tenth small
// mistake into Go Web, one at a time, and says which of them the random pages notice.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

func main() {
	goweb := flag.String("goweb", "../../..", "the directory with Go Web's folder platform")
	seed := flag.Uint64("seed", 1, "the number of the first random page")
	pages := flag.Int("pages", 500, "how many random pages")
	page := flag.String("page", "", "only the page in this file, such as testdata/copy-pointer.go")
	small := flag.Bool("shrink", false, "make the pages that fail smaller")
	nth := flag.Int("mistakes", 0, "put every nth small mistake into Go Web, and say which ones the random pages notice")
	forms := flag.Bool("forms", false, "compare every form of a value next to a call that changes it")
	flag.Parse()
	ok, err := run(*goweb, *seed, *pages, *page, *small, *nth, *forms)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

func run(goweb string, seed uint64, pages int, page string, small bool, nth int, forms bool) (bool, error) {
	c, err := newChecker()
	if err != nil {
		return false, err
	}
	dir, err := os.MkdirTemp("", "WEB-001")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	// Thousands of pages would fill Go's own cache with gigabytes.
	os.Setenv("GOCACHE", filepath.Join(dir, "cache"))
	if nth > 0 {
		return true, mistakes(c, dir, goweb, seed, pages, nth)
	}
	p, err := newPlatform(c, filepath.Join(dir, "new"), goweb)
	if err != nil {
		return false, err
	}
	if page != "" {
		one, err := readSample(page)
		if err != nil {
			return false, err
		}
		_, ok, err := try(c, p, 1, func(int) []sample { return []sample{one} }, nil, small)
		return ok, err
	}

	samples, err := readSamples("testdata")
	if err != nil {
		return false, err
	}
	if err := notices(c, filepath.Join(dir, "old"), samples); err != nil {
		return false, err
	}
	if forms {
		return compareForms(c, p, small)
	}
	first, ok, err := try(c, p, 1, func(int) []sample { return samples }, nil, small)
	if err != nil {
		return false, err
	}
	random, right, err := try(c, p, (pages+batch-1)/batch, func(i int) []sample {
		return c.samples(seed+uint64(i*batch), min(batch, pages-i*batch))
	}, c.without, small)
	fmt.Print(count([]string{fmt.Sprint(len(first), " small pages"), fmt.Sprint(len(random), " random ones")}, first, random))
	lines, cut := 0, 0
	for _, a := range random {
		lines, cut = lines+a.lines, cut+a.cut
	}
	fmt.Printf("Go Web refused %.1f%% of the lines of the random pages, and they were taken out before the comparison.\n", 100*float64(cut)/float64(max(lines, 1)))
	return ok && right, err
}

// notices returns an error if an old version with some of the mistakes seems to be right, because then this
// program wouldn't notice a mistake.
func notices(c *checker, dir string, samples []sample) error {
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
	err := each(batches, 3, func(i int) error {
		some := make(i)
		answers, err := p.compareAll(some, repair)
		if err != nil {
			return fmt.Errorf("%s to %s: %w", some[0].name, some[len(some)-1].name, err)
		}
		for i, a := range answers {
			answers[i].code = "" // there can be many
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
		lock.Lock()
		all = append(all, answers...)
		lock.Unlock()
		return nil
	})
	return all, ok, err
}
