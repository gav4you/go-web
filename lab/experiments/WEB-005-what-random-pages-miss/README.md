# WEB-005 Which mistakes would the random pages not notice?

| | |
|---|---|
| **Question** | If somebody breaks a small thing in Go Web, which of the mistakes do 1,000 random pages not notice? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -mistakes 1 -pages 1000` on Linux |
| **Date** | 25 December 2026 |

[WEB-001](../WEB-001-random-pages) sends random pages through Go and Go Web. That none of them is wrong only
means something if they would notice a mistake. On 25 December 2026 they had found 16 kinds of real mistakes, but
only three of the 25 kinds that reading the code had found.

## Prediction

Written on 25 December 2026, before the program's first run:

- **The translator's Go code:** 20 of 100 mistakes are in places that no page needs, such as those for several
  packages. Of the others, the pages notice 75 of 100.
- **The JavaScript that it adds to pages:** The pages notice at least 75 of 100. Go Web's own tests notice 85
  ([EXP-055](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes)).
- **What it should refuse:** When a mistake makes Go Web accept something that it can't translate, the pages notice
  fewer than half, because nothing asks whether a refusal is missing.
- **More pages help little.** 1,000 pages notice at most 5 of 100 more than 300 do.

If it's fewer than 60 of 100 in the Go code, then thousands of pages without a mistake mean little, and better
pages come before more of them.

## Test

A program goes through the code of Go Web, and lists small mistakes that somebody could make: a condition that is
always true or never, `<` instead of `<=`, `+` instead of `-`, a number that is one too large, a step that is left
out, a function that returns nothing. It turns on one at a time, translates the pages again, and runs those whose
JavaScript is different now. Then it compares what they do with Go, in the same way as WEB-001.

What Go Web refuses in a page gets taken out in WEB-001, step by step. Here, each of these steps is translated, too.
So the program sees when a mistake makes Go Web refuse more or less than before.

**Without a mistake, nothing may change.** Otherwise the program stops.
