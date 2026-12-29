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

Written on 29 December 2026 at 19:17 UTC, before the first run. It is about `a7727b1`, the newest Go Web, with the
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

- **10 types:** lists of numbers, texts, bytes, letters, true and false, structs, pointers, other lists and arrays, and one
  with a name and a method. The one with letters came later, after the first result.
- **13 places** where such a list is: a variable, one of the package, an element of a list, an array or a map, a field,
  a loop, an argument, or the last arguments of a function with `...`.
- **93 things that can happen to it.** 50 of them happen at once, such as `v = append(v[:1], v[2:]...)`. The others come
  in two halves, such as `w := v[1:]`, and later `w = append(w, x)`.

One page has one type, one place and one thing that happens. Between its halves, something else happens to the same
list: all other things, one after another, each with types and variables of its own. At the end the page shows both
lists. What Go doesn't compile is left out. That gives 8,643 pages with 639,191 pairs, and NRUNE more with
letters.

The lists take more than 32 bytes. How much room Go gives a smaller one depends on its optimizer, so two builds of
the same program can give two answers, and Go's specification allows both.

**The case that has to fail** is an old version, `50db315`.

## Result

**One more kind of mistake showed up, without a message.** Go gives a list that is made from a constant text no room for
another element. Go Web did, so two lists that both begin with this one overwrote each other:

```go
line := []byte("a constant text of more than 32 letters")
first := append(line, '1')
second := append(line, '2') // In Go Web, first ended in 2 then, too.
```

The smallest page is [constant-bytes](../WEB-001-random-pages/testdata/constant-bytes.go). It is the same for
[a list of letters](../WEB-001-random-pages/testdata/constant-letters.go). On 29 December 2026, with
[a7727b1](https://github.com/gav4you/go-web/commit/a7727b1) and [two more repairs](../WEB-016-embedded-structs#result):

| Pages | Lists of bytes and letters | The other 8 types |
|---|---:|---:|
| The same as in Go | BSAME | OSAME |
| **Another answer, or a stop where Go goes on** | **BBAD** | **OBAD** |
| All | **BALL** | **OALL** |

RESULTREPAIR Go Web refused nothing in the lines of any page.

**The old version failed,** as it had to. Of every twentieth page, 480 in all, `50db315` got 48 wrong. Only one of them
is about a pointer to an element, the mistake that I knew. The other 47 show the new one, which that version has, too.

**What went wrong on the way:** The first table had a hole. Some of its steps stopped the page in Go itself, such as
`v[0][0] = 5` for an empty `v[0]`. Go Web stopped at the same place, so the page counted as right, and nobody saw that all
other steps on it were never compared. It was so on every page with lists of pointers, of lists and of bytes. Now no
step can stop a page, and the program says so if one does. All types whose steps had to change ran again. The tables of the
other experiments have no such page.

### What the prediction was worth

- **Another kind showed up.** I had given that 30 of 100.
- **It is about the room after the last element.** I had given that 60 of 100, if there was one.
- **Go never disagreed with itself.** I had said on fewer than 1 of 100 pages.
- **Go Web refused nothing.** I had said fewer than 5 of 100 lines.
- **The old version got more than 100 pages wrong,** if the others are like every twentieth one.

## What this doesn't show

- **Small lists,** of up to 32 bytes.
- **Three things that happen,** or two other lists that share the same elements.
- **`cap`, `a[i:j:k]` and lists of an array such as `a[:]`.** Go Web refuses all three. So only what two lists share
  shows how much room there is.
- **Several packages.** The [random pages](../WEB-001-random-pages) have those.
