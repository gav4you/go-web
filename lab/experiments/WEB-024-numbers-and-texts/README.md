# WEB-024 Does Go Web calculate with numbers and texts like Go?

| | |
|---|---|
| **Question** | JavaScript has one type for all numbers and keeps texts in another form than Go. Does every calculation with a number or a text still give the same result as in Go, at the edges of every type, too? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -values` on Linux |
| **Date** | 29 December 2026 |

Everything else rests on this. A random page rarely has a number like -2147483648, and when it does, it rarely divides it
by -1. Random texts are short, and most of their letters are plain ones. So here the numbers and the texts come from
tables, and each of them meets each other one.

## Prediction

Written on 29 December 2026 at 19:36 UTC, before the first run. It is about `a7727b1`, the newest Go Web:

- **At least one new kind of mistake shows up:** 25 of 100. While I wrote the tables, I read how Go Web translates
  numbers, and saw nothing wrong. It even handles the case that I would have bet on, a large `int64` that becomes a
  `float32`.
- **If there is one, it is about texts:** 65 of 100. There are more rules about letters than about numbers.
- **Go Web refuses something on these pages:** 50 of 100, and fewer than 1 of 100 lines.
- **Go never disagrees with itself:** 90 of 100.
- **The case that has to fail does:** `50db315` gets more than ten pages wrong: 85 of 100.

Written on 29 December 2026 at 20:49 UTC, before the first run with functions of package `math`. `6d62660` accepts 16 of
them that no version before it did, such as `Round`, `Mod` and `Float64bits`:

- **No new kind of mistake shows up:** 85 of 100. I read their code first, and it does what Go's documentation says for
  infinity, NaN and -0.
- **If there is one, it is about -0 or about the bits:** 70 of 100.

## Test

`go run ../WEB-001-random-pages -values` takes the numbers and texts of the tables in
[values](../WEB-001-random-pages/values):

- **13 types of numbers:** all ten integers, one with a name, and both floating types. Each has 17 to 30 values, among them
  the smallest, the largest, those next to them, powers of two, and for floating ones also -0, infinity and NaN.
- **All pairs of values** with all operators, comparisons, `min` and `max`, on variables, fields, elements and maps.
- **Every value with constants** on either side, and with two constants.
- **Three values with every two operators,** in both orders.
- **All conversions** from one type into another one and on into a third, and results that become another type before
  the next operator.
- **All 65,536 pairs** of numbers with 8 bits for each operator, all numbers with 16 bits next to a constant, and
  random pairs of every type: 51,200 of integers and 2,000 of floating ones for each operator.
- **90 texts,** alone, in all pairs, and with ten others as a third one, in 29 lines that have everything Go Web can do
  with a text: comparing, cutting, joining, searching, counting letters, and reading a number.
- **Every letter of Unicode,** as a large and a small one, and whether it is a space.
- **22 functions of package `math`,** with 39 floating numbers, all pairs of them, and the bits of 18 more. Among them
  are the numbers that are hard to round, such as 0.49999999999999994 and 4503599627370497.5.

A division by zero and a negative shift would stop a page, so they are left out. So are floating numbers that don't fit
an integer type, because Go doesn't say what comes out. That gives 1,425 pages.

**The case that has to fail** is an old version, `50db315`.

## Result

On 29 December 2026, with [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Pages |
|---|---:|
| The same as in Go | 1,425 |
| **Another answer, a crash, or a stop where Go goes on** | **0** |
| All | **1,425** |

They write down about RESULTS24 million results. Go Web refused nothing in any of their lines.

**The old version gave no wrong answer,** so it doesn't show that these pages notice one. Of every twentieth page, 71 in
all, `50db315` refused something on 35, because it knew integers only up to 2^53, and gave Go's answers on the other 36.
PLANTED24

**What went wrong on the way:**

- The first run, with [a7727b1](https://github.com/gav4you/go-web/commit/a7727b1), looked the same, but it proved less
  than half of that. The program kept only the first 3,000 results of a page, and 60 of 100 came after them. Now it
  compares all, and says so if a page ever has too many.
- At first the old version seemed to crash on all 71 pages. That was a mistake of the test, too: a helper of its own
  couldn't handle pages that import nothing.

### What the prediction was worth

- **No new kind of mistake showed up.** I had given that 75 of 100.
- **Go Web refused nothing,** and I had given that only 50 of 100.
- **Go never disagreed with itself.**
- **The old version got no page wrong.** I had given 85 of 100 for more than ten.
- **The functions of package `math` are right, too.** I had given that 85 of 100.

## What this doesn't show

- **Texts that aren't valid UTF-8.** Go Web stops with a message there, and its guide says so.
- **Functions that Go Web refuses,** such as `math.Sin` or `strings.Title`, and the bits or the sign of a NaN, where it
  stops with a message.
- **Other browsers.** Upper and lower case come from the browser, and Go Web corrects what differs in the one that I
  asked. Its own tests ask the others.
- **How long it takes.**
