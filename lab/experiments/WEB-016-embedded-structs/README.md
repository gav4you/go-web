# WEB-016 Does a struct that embeds another one behave like in Go, whatever happens to it?

| | |
|---|---|
| **Question** | A struct can embed another struct, a pointer, a list, a map, an array, a number or a function, and gets its fields and methods. Does Go Web do everything with it that Go does? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -embedded` on Linux |
| **Date** | 25 December 2026 |

Two of the eleven mistakes that showed up on 25 December 2026 had to do with embedded structs, and both only in
[WEB-018](../WEB-018-value-next-to-a-call), which was about something else: a call replaced an embedded pointer, and a
pointer to an embedded struct lost it. In both cases two things came together that are right alone. So here a program
writes all pairs of things that can happen to such a struct.

## Prediction

Written on 25 December 2026 at 17:06 UTC, before the first run. It is about a copy of Go Web in which both mistakes
are repaired:

- **At least one more kind of mistake shows up:** 45 of 100. Two were found by accident, but the pages of
  [WEB-014](../WEB-014-copies-of-structs), which copy structs in 44 ways, showed no wrong answer until now.
- **If there is one, it needs a pointer, a method or a function that somebody kept before the struct changed:** 70
  of 100. Everything else happens in one line, and random pages have a lot of that.
- **If there is one, the struct embeds something in two steps, or something that isn't a struct:** 50 of 100.
- **The case that has to fail does:** `097766d`, which still has both mistakes, gets more than 100 pages wrong.

## Test

`go run ../WEB-001-random-pages -embedded` puts together all rows of the tables in
[embedded](../WEB-001-random-pages/embedded):

- **15 types.** They embed a struct, a pointer, two structs, a list, a map, an array, a number or a function. Four of
  them embed something in two steps, with and without pointers, and two hide a field or a method of what they embed.
- **14 places** where such a value is: a variable, one of the package, a pointer, an element of a list, an array or a
  map, a field, a loop, or an argument.
- **84 things that can happen to it.** 36 of them happen at once, such as `e.x = 5`, `e.P = P{5, 6}`, or a method. The
  others come in two halves, such as `r := &e.P`, and later `r.x = 5`.

One page has one type, one place and one thing that happens. Between its halves, something else happens to the same
value: all other things, one after another, each with types and variables of its own. At the end the page shows the
value. What Go doesn't compile is left out. That gives 7,032 pages with 302,798 pairs.

**The case that has to fail** is the version before the last repairs, `097766d`.

## Result

RESULT16

### What the prediction was worth

PREDICTION16

## What this doesn't show

- **Three things that happen,** or two that are kept.
- **Embedded interfaces and generic types.** Go Web refuses both.
- **Embedded types of another package,** whose fields may be hidden. The [random pages](../WEB-001-random-pages) have
  several packages, but they embed very little.
