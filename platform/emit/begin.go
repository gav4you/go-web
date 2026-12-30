package emit

import (
	"bytes"
	"cmp"
	"container/heap"
	"fmt"
	"os"
	"slices"
	"strings"
)

// begins returns the number that each package has in the order in which Go starts them. Go's
// linker always takes the first one by its name of those whose imports have started. It leaves
// out the packages that have nothing to start and import only such packages: their variables
// have their values from the beginning, so they have no number here. For the others the compiler
// adds a symbol to the compiled package, which go list has the name of.
func begins(list []*listed) (map[string]int, error) {
	all := map[string]*beginner{}
	var ready beginners
	for _, l := range list { // a package comes after those that it imports
		if l.Export == "" {
			continue // unsafe
		}
		b := &beginner{path: l.ImportPath, symbol: symbol(l.ImportPath)}
		if l.Name == "main" {
			b.symbol = symbol("main")
		}
		for _, path := range l.Imports {
			if all[path] != nil {
				b.waits++
			}
		}
		if b.waits == 0 {
			data, err := os.ReadFile(l.Export)
			if err != nil {
				return nil, fmt.Errorf("what Go made of %s is gone: %w", l.ImportPath, err)
			}
			if !b.starts(data, l.Imports) {
				continue
			}
			ready = append(ready, b)
		}
		all[b.path] = b
		for _, path := range l.Imports {
			if i := all[path]; i != nil {
				i.users = append(i.users, b)
			}
		}
	}
	heap.Init(&ready)
	order := map[string]int{}
	for len(ready) > 0 {
		b := heap.Pop(&ready).(*beginner)
		order[b.path] = len(order)
		for _, u := range b.users {
			if u.waits--; u.waits == 0 {
				heap.Push(&ready, u)
			}
		}
	}
	return order, nil
}

// beginner is a package that Go starts.
type beginner struct {
	path, symbol string
	waits        int // how many of its imports haven't started
	users        []*beginner
}

// starts reports whether the compiled package has the symbol. Those of its imports are there,
// too, and their names can end like its own, as runtime does for time.
func (b *beginner) starts(data []byte, imports []string) bool {
	for {
		i := bytes.Index(data, []byte(b.symbol))
		if i < 0 {
			return false
		}
		end := i + len(b.symbol)
		if !slices.ContainsFunc(imports, func(path string) bool {
			s := symbol(path)
			return len(s) > len(b.symbol) && strings.HasSuffix(s, b.symbol) && bytes.HasSuffix(data[:end], []byte(s))
		}) {
			return true
		}
		data = data[end:]
	}
}

// symbol names what the compiler adds. It writes a point in the last part of the path in another way.
func symbol(path string) string {
	last := strings.LastIndexByte(path, '/') + 1
	return path[:last] + strings.ReplaceAll(path[last:], ".", "%2e") + "..inittask"
}

// beginners is a heap in the order of their symbols.
type beginners []*beginner

func (l beginners) Len() int           { return len(l) }
func (l beginners) Less(i, j int) bool { return l[i].symbol < l[j].symbol }
func (l beginners) Swap(i, j int)      { l[i], l[j] = l[j], l[i] }
func (l *beginners) Push(x any)        { *l = append(*l, x.(*beginner)) }
func (l *beginners) Pop() any {
	b := (*l)[len(*l)-1]
	*l = (*l)[:len(*l)-1]
	return b
}

// inTurn puts packages into the order in which Go starts them. Each comes after its imports
// before, and stays there if Go has nothing to start for it.
func (prog *Program) inTurn(order []*pkg) {
	slices.SortStableFunc(order, func(p, q *pkg) int {
		i, starts := prog.begins[p.path]
		j, other := prog.begins[q.path]
		if starts != other {
			if starts {
				return 1
			}
			return -1
		}
		return cmp.Compare(i, j)
	})
}
