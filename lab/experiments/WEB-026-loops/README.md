# WEB-026 Does every round of a loop do what it does in Go?

| | |
|---|---|
| **Question** | In Go, each round of a loop has variables of its own, a list or an array that a loop goes through may change on the way, and `continue` and `break` can mean an outer loop. Does Go Web get all of that right, also when two things happen in the same round? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -loops` on Linux |
| **Date** | 29 and 30 December 2026 |

Random pages are full of loops, but most of them are plain. In [WEB-014](../WEB-014-copies-of-structs),
[WEB-016](../WEB-016-embedded-structs) and [WEB-018](../WEB-018-value-next-to-a-call), the mistakes showed up where two
things that are right alone came together. No such table had loops yet.

## Prediction

Written on 29 December 2026 at 19:43 UTC, before the first run. It is about `a7727b1`, the newest Go Web, with the repairs
of WEB-016:

- **At least one new kind of mistake shows up:** 30 of 100.
- **If there is one, a function keeps a variable of a round,** and something changes it later: 60 of 100.
- **Go Web refuses fewer than 5 of 100 lines:** 85 of 100.
- **Go never disagrees with itself:** 95 of 100.
- **The case that has to fail does:** `50db315` gets more than ten pages wrong: 60 of 100. I don't know a mistake with
  loops in it, only that 25 other kinds were repaired later.

## Test

`go run ../WEB-001-random-pages -loops` puts together the tables in [loops](../WEB-001-random-pages/loops):

- **29 loops:** with a counter up or down, with two variables, through a number, a list, an array, a text or a map,
  without a condition, one in the other, in a `switch`, and in a function.
- **73 things that can happen in a round,** such as `i++`, `continue out`, `l = append(l, i)`, or a function that keeps
  `i` and changes it when somebody calls it after the loop.

One page has one loop and one thing that happens. In the same round, something else happens before it or after it: all
other things, one after another, each in a function of its own. What Go doesn't compile is left out. That gives 1,586
pages with 177,108 pairs.

A map has only one element here, because Go goes through a larger one in a different order each time.

**The case that has to fail** is an old version, `50db315`.

## Result

**No mistake showed up.** On 30 December 2026, with [6d62660](https://github.com/gav4you/go-web/commit/6d62660), which
has the repairs that this is about, and those of the other experiments:

| | Pages |
|---|---:|
| The same as in Go | 1,586 |
| **Another answer, a crash, or a stop where Go goes on** | **0** |
| All | **1,586** |

They were compared to their end, 2,090,914 results in all. Go Web refused fewer than 1 of 1,000 lines.

**The first table had a gap.** It had 28 loops and 64 things that can happen, and all of its 1,491 pages were right, too.
But nobody noticed when a small mistake went into the code that decides whether a loop may add something to its own map,
see [WEB-028](../WEB-028-maps/README.md#result). Every loop called a function, and then Go Web always takes the careful
way. The last loop and nine more things to do in it came after that.

**The old version failed,** as it had to, but only once. Of every twentieth page of the first table, 75 in all,
`50db315` got one wrong, because it never ended:

```go
for i, v := range m {
	delete(m, i)
	m[3] = 5 // 3 is the key that was deleted
	...
}
```

A `Map` in JavaScript gives the loop such a key again, for ever. In Go this loop ends.

**What went wrong on the way:** The old version first refused all 75 pages, because it didn't know `l[len(l)-1]--` yet,
and the test didn't know that reason. So nothing was compared. For a second run I allowed the reason, and such lines were
taken out before the comparison, like others in [WEB-001](../WEB-001-random-pages).

### What the prediction was worth

- **No new kind of mistake showed up.** I had given 30 of 100 to at least one.
- **Go Web refused fewer than 1 of 1,000 lines.** I had given 85 of 100 to fewer than 5 of 100.
- **Go never disagreed with itself.** I had given 95 of 100 for that.
- **The old version got one of 75 pages wrong.** I had given 60 of 100 to more than ten in the whole table, and every
  twentieth page can't tell. It was no mistake with a variable, but one with a map.

## What this doesn't show

- **Three things in one round.**
- **Maps with several elements that change during the loop.** Go leaves open whether it still comes to a new one.
- **What Go Web refuses:** `goto`, `defer`, and loops through a function or into a variable that is there already.
