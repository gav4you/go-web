# WEB-024 Does Go Web calculate with numbers and texts like Go?

| | |
|---|---|
| **Question** | JavaScript has one type for all numbers and keeps texts in another form than Go. Does every calculation with a number or a text still give the same result as in Go, at the edges of every type, too? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -values` on Linux |
| **Date** | 30 December 2026 |

Everything else rests on this. A random page rarely has a number like -2147483648, and when it does, it rarely divides
it by -1. Random texts are short, and most of their letters are plain ones. So here the numbers and the texts come from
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

- **13 types of numbers:** all ten integers, one with a name, and both floating types. Each has 17 to 30 values, among
  them the smallest, the largest, those next to them, powers of two, and for floating ones also -0, infinity and NaN.
- **All pairs of values** with all operators, comparisons, `min` and `max`, on variables, fields, elements and maps.
- **Every value with constants** on either side, and with two constants.
- **Three values with every two operators,** in both orders.
- **All conversions** from one type into another one and on into a third, and results that become another type before
  the next operator.
- **All 65,536 pairs** of numbers with 8 bits for each operator, all numbers with 16 bits next to a constant, and
  random pairs of every type: 51,200 of integers and 2,000 of floating ones for each operator.
- **94 texts,** alone, in all pairs, and with ten others as a third one, in 29 lines that have everything Go Web can do
  with a text: comparing, cutting, joining, searching, counting letters, and reading a number.
- **1,771 numbers in texts:** 23 numbers at the edges of 53, 63 and 64 bits, with seven beginnings such as `-` or `+-`,
  and eleven endings such as `x` or `_0`. And 398 letters in the message for a text that is no number.
- **Every letter of Unicode,** as a large and a small one, whether it is a space, and how many bytes it takes.
- **Long texts** of more than 300 bytes. Pieces of each are cut out, and then cut again.
- **22 functions of package `math`,** with 39 floating numbers, all pairs of them, and the bits of 18 more. Among them
  are the numbers that are hard to round, such as 0.49999999999999994 and 4503599627370497.5.

A division by zero and a negative shift would stop a page, so they are left out. So are floating numbers that don't fit
an integer type, because Go doesn't say what comes out. That gives 1,427 pages.

**The case that has to fail** is an old version, `50db315`.

## Result

**One new kind of mistake showed up, and it's about texts.** When a text begins with a number that is too large, and
goes on with something else, `strconv.Atoi` gave another answer:

```go
n, err := strconv.Atoi("99999999999999999999x")
// Go:     9223372036854775807, strconv.Atoi: parsing "99999999999999999999x": value out of range
// Go Web: 0, strconv.Atoi: parsing "99999999999999999999x": invalid syntax
```

Go reads one digit after the other, and stops at the one with which the number no longer fits into 64 bits. It never
comes to the `x`. Go Web looked at the whole text first. Both say that this is no number, but a page that only looks at
`n`, or shows the message, does something else. The repair is one line, and with it all pages are right. It isn't on
GitHub yet. The page is [small now](../WEB-001-random-pages/testdata/atoi-too-big-then-more.go), and WEB-001 asks it
each time.

On 29 December 2026, with [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Pages |
|---|---:|
| The same as in Go | 1,424 |
| **Another answer, both for this reason** | **2** |
| All | **1,426** |

They write down 10,589,766 results. Go Web refused nothing in any of their lines.

On 30 December, the page with long texts and the 398 letters came in. With the repair of `strconv.Atoi`, all 1,427 pages
give Go's answers, 10,753,132 results.

**The first table hadn't shown it.** Its 1,425 pages were all right. Then small mistakes went into the JavaScript that
Go Web adds to pages, one at a time, as in [WEB-007](../WEB-007-what-random-pages-miss). Nobody noticed when a number in
the code for letters was one too large, or when the message of `strconv.Atoi` was wrong. So the table had no text of 64
bytes or more, no letter at the edges of UTF-8, and never showed that message. Four texts, the message and one page
about numbers in texts came after that. One of the four texts begins with 60 digits and goes on with letters.

**What still gets through:** The 32 pages about texts come to 461 of the 1,103 mistakes, and notice 276, 60 of 100. I
read the code at the other 185. Most belong to lists and to numbers, or only make Go Web slower. Six make a page stop
with a message that the guide lists, where it should go on. And 14 take away what has to stop a page, such as an index
after the end of a text, or a cut inside of a letter. These pages never stop, so they don't show whether one does where
it has to.

**The old version gave no wrong answer,** so it doesn't show that these pages notice one. Of every twentieth page, 71 in
all, `50db315` refused something on 35, because it knew integers only up to 2^53, and gave Go's answers on the other 36.

**What went wrong on the way:**

- The first run, with [a7727b1](https://github.com/gav4you/go-web/commit/a7727b1), looked right, but it proved less
  than half of that. The program kept only the first 3,000 results of a page, and 60 of 100 came after them. Now it
  compares all, and says so if a page ever has too many.
- At first the old version seemed to crash on all 71 pages. That was a mistake of the test, too: a helper of its own
  couldn't handle pages that import nothing.
- The test couldn't tell half a letter from U+FFFD, see
  [WEB-001](../WEB-001-random-pages/README.md#what-went-wrong-on-the-way). With the repaired one, all pages are right.

### What the prediction was worth

- **A new kind of mistake showed up, and it's about texts.** I had given 25 of 100 to the first, and 65 to the second.
  But the table that I had made for it didn't find it.
- **Go Web refused nothing,** and I had given that only 50 of 100.
- **Go never disagreed with itself.**
- **The old version got no page wrong.** I had given 85 of 100 for more than ten.
- **The functions of package `math` are right.** I had given that 85 of 100.

## What this doesn't show

- **Texts that aren't valid UTF-8.** Go Web stops with a message there, and its guide says so.
- **Functions that Go Web refuses,** such as `math.Sin` or `strings.Title`, and the bits or the sign of a NaN, where it
  stops with a message.
- **Other engines.** Upper and lower case come from the browser, and Go Web corrects what differs. This ran in Node.js,
  which has the engine of Chrome. [WEB-030](../WEB-030-random-pages-in-browsers) ran the same pages in Firefox and in
  the engine of Safari, and they were right there, too.
- **How long it takes.**
