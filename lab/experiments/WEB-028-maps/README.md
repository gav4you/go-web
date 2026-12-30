# WEB-028 Does a map do what it does in Go, whatever happens to it?

| | |
|---|---|
| **Question** | When two things happen to a map one after the other, or one of them in the middle of the other, does Go Web always show the same as Go? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -maps` on Linux |
| **Date** | 30 December 2026 |

Go Web uses JavaScript's own `Map`. That one is always there, where a map in Go can be `nil`. It gives nothing for a
missing key, where Go gives the zero value. It keeps an object, where Go keeps a copy of a struct. And it takes the
numbers `3` and `3n` for two keys, which matters because Go Web uses the second form for large integers. So Go Web has
to do something about each of these at every place that touches a map.

## Prediction

Written on 29 December 2026 at 20:15 UTC, before the first run. It is about `a7727b1`, the newest Go Web, with the
repairs of WEB-016 and WEB-020:

- **At least one new kind of mistake shows up:** 25 of 100.
- **If there is one,** something else happens in the middle of a loop over the map: 50 of 100. Large integers as keys
  come next, with 30.
- **Go Web refuses fewer than 5 of 100 lines:** 90 of 100.
- **Go never disagrees with itself:** 85 of 100. If it does, something in the table depends on the order, and that's my
  mistake.
- **The case that has to fail does:** at least 80 of 100 of the planted mistakes that a page comes to.

## Test

`go run ../WEB-001-random-pages -maps` puts together all rows of the tables in [maps](../WEB-001-random-pages/maps), in
the same way as [WEB-020](../WEB-020-lists-that-share) does with lists:

- **12 types:** keys that are texts, small and large integers, `true` and `false`, or a type of its own, and elements
  that are numbers, texts, structs, pointers, lists, arrays or other maps.
- **6 places** where such a map is: a variable, one of the package, an element of a list or of a map, a field, or an
  argument.
- **113 things that can happen to it.** 74 of them happen at once, such as `delete(m, k)` or `m[k]++`. The others
  come in two halves, such as `w := m`, and later `w[k] = x`. Three of these are loops over the map, and something else
  happens in one of their rounds.

One page has one type, one place and one thing that happens. Between its halves, something else happens to the same
map: all other things, one after another, each with types and variables of its own. At the end the page shows both maps.
What Go doesn't compile is left out. That gives 5,682 pages with 449,382 pairs.

Go goes through a map in another order each time, and Go Web in the order in which the keys came. So nothing on these
pages may depend on it.

**The case that has to fail:** I know no old version that gets a map wrong in one of these ways. So small mistakes go
into Go Web's code about maps, one at a time, in the same way as in [WEB-007](../WEB-007-what-random-pages-miss).

## Result

**No mistake showed up.** On 29 December 2026, with [6d62660](https://github.com/gav4you/go-web/commit/6d62660), which
has the repairs that this is about, and those of the other experiments:

| | Pages |
|---|---:|
| The same as in Go | 5,682 |
| **Another answer, a crash, or a stop where Go goes on** | **0** |
| All | **5,682** |

They were compared to their end. That's about 11 million results, estimated from 57 pages of all parts of the table. Go
Web refused fewer than 1 of 1,000 lines. The 1,002 pages about maps of structs and arrays ran again on 30 December, with
the seven new things that are explained below, and gave 2,055,114 results.

### The case that has to fail did, but not often enough at first

96 small mistakes fit into the code about maps, 83 of them in the translator and 13 in the JavaScript that it adds to
pages. A page comes to the places of 94. This is how many of these were noticed:

| Pages | Noticed |
|---|---:|
| 100 of this table | 53 |
| And 100 of the table about loops ([WEB-026](../WEB-026-loops)) | 61 |
| With one more loop there, and nine more things that can happen in it | 73 |
| And 291 of the table about copies ([WEB-014](../WEB-014-copies-of-structs)) | 75 |
| With seven more things in this table | **77, or 82 of 100** |

What the first pages missed showed two gaps:

- **Every loop of these tables called a function.** Go Web looks into the body of a loop over a map. If it may add
  something to the map, the loop takes a careful and slower way. Otherwise, a key that is deleted and set again would
  come once more, for ever. For each call of a function, Go Web takes the careful way at once, so nothing tested the
  rest of this decision.
- **Nothing changed a struct that came out of a map with `v, ok := m[k]`.** Go Web has to copy it there, and does. But
  the pages didn't notice when a planted mistake left the copy out.

Go Web was right in both, so the new pages found no real mistake.

Of the other 17 mistakes, 14 don't change an answer: they take the careful way more often, copy what needs no copy, or
only change how the JavaScript looks. Three are about a map literal in which the same key comes twice, once as a
constant and once not. Go's specification leaves open which one counts, and no page asks.

### What the prediction was worth

- **No new kind of mistake showed up.** I had given 25 of 100 to at least one.
- **Go Web refused fewer than 1 of 1,000 lines.** I had said fewer than 5 of 100.
- **Go never disagreed with itself.** I had given 85 of 100 for that.
- **The case that has to fail did,** in 65 of 100 cases at first and in 82 of 100 now. I had said at least 80, so I was
  wrong about the pages as they were.

## What this doesn't show

- **Three things that happen,** or two other maps that are the same one.
- **What a loop does with keys that come while it runs.** Go leaves open whether it still comes to them.
- **Maps with floating numbers, structs or arrays as keys.** Go Web refuses those.
