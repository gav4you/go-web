package page

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

type (
	coin  struct{ value, turns int }
	purse struct{ coin }
	loan  struct{ *coin }
	bag   struct {
		name string
		purse
	}
	chest struct {
		*bag
		loan
	}

	grams int
	spots [2]int
	paces []int
	ages  map[string]int
	twist func(int) int
	mixed struct {
		grams
		spots
		paces
		ages
		twist
	}
	heap struct{ *mixed }
)

// These change their own copy of the coin.
func (c coin) turn() int        { c.turns++; return 100*c.value + c.turns }
func (c coin) worth(n int) coin { c.value *= n; return c }
func (c coin) sum(n int, more ...int) int {
	for _, m := range more {
		c.value += m
	}
	more = append(more, n)
	return c.value*n + len(more)
}

// These change the coin itself.
func (c *coin) flip() int             { c.turns++; return 100*c.value + c.turns }
func (c *coin) add(list ...int) *coin { c.value += len(list); return c }
func (c *coin) lost() bool            { return c == nil }

func (g grams) twice() grams         { g *= 2; return g }
func (c spots) moved(n int) spots    { c[0] += n; return c }
func (l paces) first(n int) int      { l[0] += n; return l[0] }
func (a ages) older(name string) int { a[name]++; return a[name] }
func (t twist) again(n int) int      { return t(t(n)) }

// methods calls methods that are taken from their type. The first argument is
// what they belong to.
func methods(s *conform.State, b *web.Browser, e web.Event) {
	c := coin{1, 0}
	turn, flip := (*coin).turn, (*coin).flip
	s.Int(coin.turn(c), coin.turn(c), (*coin).turn(&c), turn(&c), turn(&c))
	s.Int(c.turns)
	s.Int((*coin).flip(&c), flip(&c))
	s.Int(c.turns)
	s.Int(coin.worth(c, 3).value, (*coin).worth(&c, 4).value, c.value)
	s.Int(coin.sum(c, 2), coin.sum(c, 2, 3, 4), (*coin).sum(&c, 2, paces{5, 6}...))
	s.Int((*coin).add(&c, 7, 8, 9).value)
	s.Int((*coin).add(&c).value)
	s.Bool((*coin).lost(nil), (*coin).lost(&c))

	// The method belongs to a struct inside of the one that the type has.
	p := purse{coin{10, 0}}
	s.Int(purse.turn(p), (*purse).turn(&p))
	s.Int(p.turns)
	s.Int((*purse).flip(&p))
	s.Int(p.turns)
	(*purse).add(&p, 1, 2)
	s.Int(p.value, purse.worth(p, 2).value, purse.sum(p, 1, 2, 3))
	s.Bool((*purse).lost(&p))
	l := loan{&c}
	s.Int(loan.turn(l), (*loan).turn(&l))
	s.Int(c.turns)
	s.Int(loan.flip(l), (*loan).flip(&l))
	s.Int(c.turns)
	loan.add(l, 1)
	(*loan).add(&l, 1, 1)
	s.Int(c.value)
	s.Bool(loan.lost(l), loan.lost(loan{}), (*loan).lost(new(loan)))
	g := bag{"bag", p}
	s.Int(bag.turn(g), (*bag).turn(&g), (*bag).flip(&g))
	s.Int(g.turns, p.turns)
	x := chest{&g, l}
	s.Int(chest.turn(x), (*chest).turn(&x), chest.flip(x), (*chest).flip(&x))
	s.Int(c.turns, g.turns)

	// Functions like these can be kept, and called later.
	kept := map[string]func(*bag) int{"turn": (*bag).turn, "flip": (*bag).flip}
	for range 2 {
		s.Int(kept["turn"](&g), kept["flip"](&g))
	}
	each := []func(chest, ...int) *coin{chest.add, func(x chest, list ...int) *coin { return x.loan.add(list...) }}
	for i, add := range each {
		s.Int(add(x, 1, i).value)
		s.Int(add(x).value)
	}
	both := func(f func(purse) int, p purse) int { return f(p) + f(p) }
	s.Int(both(purse.turn, p))
	s.Int(p.turns)
	next := bag.worth
	g.value++
	s.Int(next(g, 2).value)
	next = func(g bag, n int) coin { return g.purse.coin }
	s.Int(next(g, 2).value)
	pair := func() (purse, int) { return p, 5 }
	s.Int(purse.worth(pair()).value)

	// Other types than structs have methods, too.
	m := mixed{4, spots{1, 2}, paces{1, 2}, ages{"a": 1}, func(n int) int { return 3*n + 1 }}
	h := heap{&m}
	s.Int(int(grams.twice(3)), int(mixed.twice(m)), int((*mixed).twice(&m)), int(heap.twice(h)), int(m.grams))
	s.Int(spots.moved(m.spots, 1)[0], mixed.moved(m, 2)[0], (*mixed).moved(&m, 3)[0], heap.moved(h, 4)[0], m.spots[0])
	s.Int(paces.first(m.paces, 1), mixed.first(m, 2), (*mixed).first(&m, 3), heap.first(h, 4), m.paces[0])
	s.Int(ages.older(m.ages, "a"), mixed.older(m, "a"), (*mixed).older(&m, "b"), heap.older(h, "b"), len(m.ages))
	s.Int(twist.again(m.twist, 1), mixed.again(m, 2), (*mixed).again(&m, 3), heap.again(h, 4))
	moved := (*heap).moved
	s.Int(moved(&h, 5)[0], m.spots[0])
	m.spots[0] = 50
	s.Int(moved(&h, 5)[0], m.spots[0])
}
