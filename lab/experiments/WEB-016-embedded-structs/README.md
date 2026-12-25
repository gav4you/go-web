# WEB-016 Does a struct that embeds another one behave like in Go, whatever happens to it?

| | |
|---|---|
| **Question** | A struct can embed another struct, a pointer, a list, a map, an array, a number or a function, and gets its fields and methods. Does Go Web do everything with it that Go does? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -embedded` on Linux |
| **Date** | 25 December 2026 |

Two of the eleven mistakes that showed up on 25 December 2026 had to do with embedded structs, and both only in
[WEB-012](../WEB-012-value-next-to-a-call), which was about something else: a call replaced an embedded pointer, and a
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
