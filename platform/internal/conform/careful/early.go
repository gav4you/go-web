package careful

import (
	"fmt"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/spare"
	"github.com/gav4you/go-web/platform/web"
)

// Go gives package variables their first values in an order that follows from the names in
// these values. It can't see what a method needs that fmt calls, so the methods below come
// to variables before their turn. What they find there is no accident: Go's compiler has
// some of the values ready from the beginning, and the others are zero until their turn.
type (
	toTable   struct{}
	toPointer struct{}
	toMethod  struct{}
	toList    struct{}
	toText    struct{}
	toCorner  struct{}
	toGrid    struct{}
	toShelf   struct{}
	toShift   struct{}
	fromShelf struct{}
)

var tooEarly = []string{
	fmt.Sprint(toTable{}), fmt.Sprint(toPointer{}), fmt.Sprint(toMethod{}), fmt.Sprint(toList{}),
	fmt.Sprint(toText{}), fmt.Sprint(toCorner{}), fmt.Sprint(toGrid{}), fmt.Sprint(toShelf{}),
	fmt.Sprint(toShift{}),
}

func (toTable) String() string { return fmt.Sprint(table == nil, table["a"]) }
func (toPointer) String() string {
	return fmt.Sprint(pointer != nil, inside != nil && *inside == 0, outside != nil && *outside > 0)
}
func (toMethod) String() string { return fmt.Sprint(method != nil, bound == nil) }

func (toList) String() string {
	numbers[0], words = 5, nil // Go doesn't give these a first value again
	return fmt.Sprint(len(numbers), len(words))
}

func (toText) String() string {
	letters += "early" // but this one
	return letters
}

func (toCorner) String() string {
	keptCorner, keptGrid = &corner, grid[:]
	keptCorner.x, grid[1] = 7, 8
	return fmt.Sprint(corner)
}

func (toGrid) String() string { return fmt.Sprint(grid, keptGrid) }

// Go calls doubled before it looks for the number that it adds to this, so the value of shift
// needs a statement before its own.
func (toShift) String() string {
	keptShift = &shift
	shift.y += 3
	return fmt.Sprint(shift)
}

// shelved is ready, and what it reads isn't.
func (toShelf) String() string { return fmt.Sprint(shelved(spot{})) }

func (s spot) onShelf() int { return len(shelf) }

// afterShelf comes after shelf, whose elements have a method that needs sizes.
func (fromShelf) String() string { return fmt.Sprint(shelf["a"].size()) }

func (s spot) size() int { return s.x*10 + sizes["big"] }

var (
	table      = map[string]int{"a": 1}
	pointer    = &corner
	inside     = &pointer.y // a field that a pointer leads to has its turn
	outside    = &spare.Sums.Second
	method     = (*spot).bump
	bound      = corner.bump
	numbers    = []int{1, 2}
	words      = []string{"a", "b"}
	letters    = string([]byte("abc"))
	corner     = doubled(spot{1, 2})
	grid       = [2]int(append(numbers[:1:1], 3))
	keptCorner *spot
	keptGrid   []int
	shelved    = spot.onShelf
	shelf      = map[string]interface{ size() int }{"a": spot{1, 2}}
	afterShelf = fmt.Sprint(fromShelf{})
	sizes      = map[string]int{"big": 5}
	shift      = spot{numbers[len(numbers)-1] + doubled(corner).x, doubled(corner).y}
	keptShift  *spot
)

func doubled(s spot) spot {
	s.x += s.y
	return s
}

// Early shows what was there too early, and what is there now.
func Early(s *conform.State, b *web.Browser, e web.Event) {
	s.Text(tooEarly...)
	s.Text(fmt.Sprint(table, *pointer, numbers, words, letters, corner, grid))
	corner.x++
	grid[0]++
	*inside += 10
	*outside++
	s.Int(method(pointer), bound(), keptCorner.x, pointer.y, keptGrid[0], keptGrid[1])
	s.Text(fmt.Sprint(keptCorner == &corner, pointer == &corner, corner, spare.Sums))
	s.Text(afterShelf, fmt.Sprint(shelved(corner), shelf["a"].size()))
	s.Text(fmt.Sprint(shift, *keptShift, keptShift == &shift))
}
