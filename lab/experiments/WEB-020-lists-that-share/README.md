# WEB-020 Do two lists that share their elements behave like in Go, whatever happens to one of them?

| | |
|---|---|
| **Question** | `b := a[1:]` and `b := append(a, x)` can give a second list with the same elements in memory. When one of the two changes, does Go Web show the change in the other one exactly when Go does? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -lists` on Linux |
| **Date** | 29 December 2026 |

Whether `append` writes into the memory of the old list or takes a new one depends on how much room is left after the
last element. JavaScript's lists know nothing like that, so Go Web calculates it. [WEB-016](../WEB-016-embedded-structs)
found mistakes where somebody keeps a part of something, and then the whole changes. A list has more such parts than
anything else in Go.

## Prediction

Written on 29 December 2026 at 19:20 UTC, before the first run. It is about `a7727b1`, the newest Go Web, with the
repairs of WEB-016:

- **At least one new kind of mistake shows up:** 30 of 100. Lists are in nearly every random page, and no wrong answer
  there was about their room. But the random pages had missed the mistakes with embedded structs, too.
- **If there is one, it is about the room after the last element:** 60 of 100. That is what Go Web has to
  calculate itself. The rest is about a pointer to an element that `append` or `copy` puts something else into.
- **Go disagrees with itself on fewer than 1 of 100 pages.** Its optimizer gives small lists more room, and the
  lists here are too large for that. Only some steps make a small one.
- **Go Web refuses fewer than 5 of 100 lines.** These are lines that ordinary code has.
- **The case that has to fail does:** `50db315` is from before a pointer to an element was corrected. It gets more
  than 100 pages wrong.

## Test

`go run ../WEB-001-random-pages -lists` puts together all rows of the tables in
[lists](../WEB-001-random-pages/lists), in the same way as WEB-016:

- **9 types:** lists of numbers, texts, bytes, true and false, structs, pointers, other lists and arrays, and one with a
  name and a method.
- **13 places** where such a list is: a variable, one of the package, an element of a list, an array or a map, a field,
  a loop, an argument, or the last arguments of a function with `...`.
- **93 things that can happen to it.** 50 of them happen at once, such as `v = append(v[:1], v[2:]...)`. The others come
  in two halves, such as `w := v[1:]`, and later `w = append(w, x)`.

One page has one type, one place and one thing that happens. Between its halves, something else happens to the same
list: all other things, one after another, each with types and variables of its own. At the end the page shows both
lists. What Go doesn't compile is left out. That gives 8,643 pages with 639,191 pairs.

The lists take more than 32 bytes. How much room Go gives a smaller one depends on its optimizer, so two builds of
the same program can give two answers, and Go's specification allows both.

**The case that has to fail** is an old version, `50db315`.

## Result

RESULT20

### What the prediction was worth

PREDICTION20

## What this doesn't show

- **Small lists,** of up to 32 bytes.
- **Three things that happen,** or two other lists that share the same elements.
- **`cap`, `a[i:j:k]` and lists of an array such as `a[:]`.** Go Web refuses all three. So only what two lists share
  shows how much room there is.
- **Several packages.** The [random pages](../WEB-001-random-pages) have those.
