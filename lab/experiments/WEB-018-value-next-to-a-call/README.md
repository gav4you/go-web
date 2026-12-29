# WEB-018 Does Go Web notice when a call changes the value next to it?

| | |
|---|---|
| **Question** | In `f(n, next())`, Go doesn't say whether it reads `n` before or after the call. Does Go Web refuse every such line in which that matters? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -forms` on Linux |
| **Date** | 25 December 2026 |

Go's compiler reads a plain variable after the call, and JavaScript reads it before. If the call changes the
variable, the two give different answers. Go Web's guide promises a message for such a line. The better random pages
of [WEB-001](../WEB-001-random-pages) found a case without one, and a few more forms that were written by hand found
another. So here a program writes all of them.

## Prediction

The first 14,613 forms ran without a prediction, because they started as a few pages by hand. They are described
under "Result". The rest of the values ran from 16:08 UTC on. This was written on 25 December 2026 at 16:10 UTC,
after the first 4,500 of those and before the other ways to change something and to call:

- **Other ways to change something:** The 14,613 forms change a value with a plain assignment, or with `delete`. Of
  8,525 pages that do it in other ways, such as `copy`, JSON, a loop, or through a function in a list, at least one
  shows a new kind of mistake: 40 of 100. JSON is the likeliest, because it writes through a pointer.
- **Other ways to call:** When the same forms get their call through a function that is handed on, or change
  variables of the function that they are in, there is no new kind: 80 of 100. To Go Web's check, all functions that
  are values are the same.
- **It refuses too much rather than too little.** More than 60 of 100 forms are refused.

At 16:30 UTC, twelve more places joined the table, and this was written before their first run:

- **Lists, arrays and maps with keys** (`[]int{2: next(), 0: n}`): A random page of WEB-001 had just shown that Go
  Web reads `n` too early there. With that repaired, no other mistake shows: 85 of 100.
- **Start-up code** (`var g1, g2 = n, next()`): Go runs it before anything else, in an order of its own. At least one
  form shows a new kind of mistake: 25 of 100.

## Test

`go run ../WEB-001-random-pages -forms` puts together all rows of the tables in
[forms](../WEB-001-random-pages/forms):

- **What is read**, such as `n`, `p.x`, `string(b)` or `q.sum`, and what the call changes about it.
- **Where it is read**, such as `f(n, next())`, `[]int{n, next()}`, `n < next()` or `var a, b = n, next()`.
- **Whole lines** with a call in them, such as `list[n] += next()`.
- **How the value changes**, such as `n++`, `copy`, `delete` or JSON, each in all kinds of calls, such as a method, a
  function in a map, or one that another function calls.

It leaves out what Go doesn't compile. That gives 45,209 small pages. They run with Go and Go Web, in the same way as
the random ones. For each page Go Web has to refuse the line, or give the same answer as Go.

**The case that has to fail:** The program first tries an old version of Go Web, `3d8921d`, on the
[small pages](../WEB-001-random-pages/testdata) that show one mistake each. If it doesn't notice all 20 that this
version has, it stops.

## Result

**On 25 December 2026, Go Web was wrong without a message** on 52 of the first 14,613 forms, and then on 80 of 26,138,
all of these about one embedded pointer. Together with what the code of the check and a random page showed, these are
eight kinds of mistakes. The struct behind a pointer is one of them, in two rows:

| What a call changed without a message | Smallest page |
|---|---|
| Anything, when it only runs a function that it gets: `n, call(f)` | [value-next-to-call](../WEB-001-random-pages/testdata/value-next-to-call.go) |
| What is in a list of bytes that becomes a text: `string(list), change()` | [text-next-to-call](../WEB-001-random-pages/testdata/text-next-to-call.go) |
| The text on the right of `<=` or `>`: `next() <= s` | [compare-after-call](../WEB-001-random-pages/testdata/compare-after-call.go) |
| A struct behind a pointer whose method gets a copy: `q.plus(change())` | [copy-behind-pointer](../WEB-001-random-pages/testdata/copy-behind-pointer.go) |
| The same struct, when the method is only stored: `q.get, change()` | [method-behind-pointer](../WEB-001-random-pages/testdata/method-behind-pointer.go) |
| A field of a map's element that the call deletes: `m["a"].n, change()` | [deleted-next-to-call](../WEB-001-random-pages/testdata/deleted-next-to-call.go) |
| An embedded pointer: `e.n, change()`, when the call replaces `e.T` | [embedded-next-to-call](../WEB-001-random-pages/testdata/embedded-next-to-call.go) |
| A struct through a pointer to another type with the same fields | [converted-next-to-call](../WEB-001-random-pages/testdata/converted-next-to-call.go) |
| Another element, in a list with keys: `[]int{1: next(), 0: n}` | [list-with-keys](../WEB-001-random-pages/testdata/list-with-keys.go) |

**On 29 December 2026, it was wrong on none.** This is [a7727b1](https://github.com/gav4you/go-web/commit/a7727b1),
which has the repairs, with [two more](../WEB-016-embedded-structs#result):

| | Forms |
|---|---:|
| The same as in Go | 16,758 |
| Go Web refuses them, with a reason | 28,451 |
| **Another answer, a crash, or a stop where Go goes on** | **0** |
| All | **45,209** |

The converted pointer isn't in the tables, because no form showed it. Its small page is still wrong in `a7727b1`, and the
next version of Go Web refuses it.

This took two runs. The first one stopped after 34,580 forms, because I had deleted its folder while I cleared away
old ones. The second one did the others.

One more showed up on the way that has nothing to do with calls. A pointer to a struct that is embedded in another
one still shows the old values after that struct is replaced, see
[embedded-replaced](../WEB-001-random-pages/testdata/embedded-replaced.go).

### What the prediction was worth

- **Other ways to change something showed no new kind.** 40 of 100 had been for one, and JSON, the likeliest, was
  refused every time.
- **Other ways to call showed none either,** as expected.
- **63 of 100 forms are refused,** and I had said more than 60.
- **Lists with keys and start-up code** had no other mistake. For the lists, 85 of 100 had been for that, and for the
  start-up code 75.

## What this doesn't show

- **What isn't in the tables.** They have what one person could think of. Two of the mistakes came from reading the
  code of the check, and one from a random page.
- **Whether every refusal is needed.** Most are. In a copy of Go Web without the check, I compared every seventh form
  again. Of 3,336 that the check refuses, 2,726 then gave another answer than Go, and 610 the same one. So 18 of 100
  refusals are for nothing, and somebody has to write such a line in another way without a need.
- **Other programs than Go's own compiler.** Go's specification leaves the order open, so another compiler, or a
  later version of this one, may read the value first. Then the right answer is another one.
