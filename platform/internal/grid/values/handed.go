package values

import (
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Functions with several results, which HandedOn gives to others as they are.
var (
	base       = func() (int64, int) { return 255, 16 }
	bytesFirst = func() ([]byte, int64, int) { return []byte("x"), 255, 2 }
	digits     = func() (string, int, int) { return "ff", 16, 64 }
	alike      = func() (error, error) { return Xerror[2], Xerror[2] }
	found      = func() (error, any) { return fmt.Errorf("a: %w", Tag("b")), new(Tag) }
	mixed      = func() (string, float64) { return "a", 2.5 }
	twoTexts   = func() (string, string) { return "a", "b" }
	twoLists   = func() ([]int, []int) { return []int{1, 2, 3}, []int{1, 2, 3} }
	among      = func() ([]int, int) { return []int{1, 2}, 2 }
	sorting    = func() ([]int, func(a, b int) int) { return []int{3, 1, 2}, func(a, b int) int { return b - a } }
	day        = func() (string, string) { return time.DateOnly, "2026-12-30" }
	twoNumbers = func() (float64, float64) { return 7.5, 2 }
	writes     = func() (io.Writer, string, int, bool) { return new(strings.Builder), "a%v%v", 1, true }
)

// Formatted is for functions such as fmt.Sprintf. The page calls these itself, because go vet
// wants to see a format where it is used.
func Formatted() (string, int) { return "%d!", 5 }

// HandedOn gives functions of the library all results of another one.
func HandedOn(s *State) {
	s.Show(fmt.Sprint(mixed()), fmt.Sprintln(mixed()))
	s.Show(fmt.Fprintf(writes()))
	s.Show(fmt.Fprint(writes()))
	s.Show(strconv.FormatInt(base()), strconv.AppendInt(bytesFirst()), errors.Is(alike()), errors.Join(alike()), errors.As(found()))
	s.Show(strconv.ParseInt(digits()))
	s.Show(strings.NewReplacer(twoTexts()).Replace("cab"), strings.Contains(twoTexts()), strings.HasPrefix(twoTexts()), strings.Compare(twoTexts()))
	s.Show(slices.Equal(twoLists()), slices.Contains(among()), slices.Index(among()))
	list, less := sorting()
	slices.SortFunc(list, less)
	slices.SortFunc(sorting())
	s.Show(list[0], math.Max(twoNumbers()), math.Mod(twoNumbers()))
	t, err := time.Parse(day())
	s.Show(t.String(), err)
}
