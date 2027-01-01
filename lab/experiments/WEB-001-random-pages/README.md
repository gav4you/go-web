# WEB-001 Does Go Web give the same answers as Go on pages that nobody wrote?

| | |
|---|---|
| **Question** | Does the Go Web in this repository ever give another answer than Go on random pages? |
| **Answer** | Open |
| **Repeat it** | `go run .` on Linux, Windows and Mac |
| **Date** | 30 December 2026 |

This goes on from
[EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/9f463ff728a7d1515ae77073bf426c35a55ec0eb/lab/experiments/EXP-052-random-pages/README.md),
which found 16 kinds of mistakes in Go Web on 25 December 2026. All of them are repaired in
[d8710c3](https://github.com/gav4you/go-web/commit/d8710c3). EXP-052 keeps its versions and its result. This one
always tests the Go Web in this repository, so it can say after every change whether something broke.

The answer stays open until those repairs are on `main`, with
[pull request 2](https://github.com/gav4you/go-web/pull/2). [What came out so far](#result) is about its branch.

## Prediction

### For the first 30,000 numbers

Written on 25 December 2026, before the first of 30,000 new numbers runs with `d8710c3`. They make about 26,000
pages.

In 25,202 pages, the version before showed one kind of mistake, and that one only once. A rule of statistics
(Good and Turing) says that the next page then has a chance of about one in 25,202 to show a kind that nobody has
seen. So:

- More likely than not, about 64 of 100, at least one more kind shows up.
- If there are more than three, the rule doesn't fit, most likely because what Go Web learned in the meantime
  brought new mistakes.
- If there is none, that's good news, but it still allows one wrong page in 8,700.

### For 20,000 more, with better pages

Written on 25 December 2026, before the first of the numbers from 10000001 to 10020000 runs with
[71cd616](https://github.com/gav4you/go-web/commit/71cd616), the newest Go Web. The first 30,000 pages ran only a
fifth of their code, [see below](#what-these-pages-ran). The new ones run about 530 statements each instead of 92, so
these 20,000 run more than four times as much as the 30,000 did.

- More likely than not, about 55 of 100, at least one kind of mistake shows up that nobody has seen. 773 of the new
  pages had none, so it would be rare: fewer than one page in 250.
- With 25 of 100, there are two kinds or more.
- It will be in code that few pages have, such as large whole numbers, lists that share their elements, or packages
  that start in a certain order. Everything ordinary has been right in 26,000 pages.
- On about one page in 200, Go disagrees with itself, because the new pages put lists into themselves more often.

## Test

`go run .` compares three things. Each page runs with Go and, translated by Go Web, with Node.js, and both write
down what they see on the way:

1. **The case that has to fail:** the small pages with an old version of Go Web, `3d8921d`, which has 21 of these
   mistakes. They show up on 22 of the pages. If the program doesn't notice exactly these 22, it stops, because then it
   proves nothing.
2. The 46 small pages in [testdata](testdata): at least one for every mistake that was ever found, two that have to
   stop, two on which Go's own compiler is wrong, and [one](testdata/planted.go) for planted mistakes that nothing else
   noticed. Go Web may only refuse those that say so.
3. 500 random pages. Go Web may refuse one, or stop it with a message that its guide lists. A reason for a refusal
   that nobody has seen before counts as a mistake, and so does anything else that isn't like in Go.

A random page has up to four packages, whose code may load later. What Go Web refuses in it is taken out, until it
accepts the rest.

The same number always gives the same page, so other numbers are other pages:

```sh
go run . -seed 5000 -pages 1000           # other pages, about 300 in a minute
go run . -seed 5000 -pages 1000 -shrink   # and makes those that fail as small as possible
go run . -page testdata/left-replaced.go  # only this one
go run . -goweb DIR                       # with the Go Web in another folder
go run . -site DIR                        # and writes them as a website for any browser, WEB-030
go run . -apart -pages 600                # pages with structs that nothing points to
```

It also compares pages that aren't random, but have everything that a table lists. Other experiments use that:

```sh
go run . -copies     # every copy of a struct or an array, WEB-014
go run . -embedded   # every two things that can happen to an embedded struct, WEB-016
go run . -forms      # every form of a value next to a call, WEB-018
go run . -lists      # every two things that can happen to a list, WEB-020
go run . -json       # every JSON text, in every type, WEB-022
go run . -values     # every calculation with numbers and texts, WEB-024
go run . -loops      # every two things that can happen in a round of a loop, WEB-026
go run . -maps       # every two things that can happen to a map, WEB-028
```

A new mistake gets its smallest page into `testdata`, so that it can't come back.

## Result

### The first 30,000 numbers

From 4000001 to 4030000, on 25 December 2026 with [d8710c3](https://github.com/gav4you/go-web/commit/d8710c3):

| | Pages |
|---|---:|
| The same as in Go | 26,159 |
| Go Web stops them with a message that its guide lists | 81 |
| Go Web refuses them, with a reason | 42 |
| Go disagrees with itself | 1 |
| **Another answer, a crash, or a stop where Go goes on** | **0** |
| All | **26,283** |

**The prediction was wrong.** It said that most likely another kind of mistake shows up, and none did. With 95%
certainty, at most one page in 8,700 is wrong, but only for [the pages of that time](#what-these-pages-ran).
[Better pages](#20000-numbers-with-better-pages) showed four kinds of mistakes in the same version on the same day.

The other numbers gave no page that Go accepts, except these:

- **Two groups of 100 were lost.** In each of them one page used up all memory, in Go itself, and the system stopped
  the whole group. One of them ran again without that page, and its other 85 were right. The other one is somewhere
  in the first 6,000 numbers, and didn't run again.
- **Page 4026717** shows a mistake of Go's compiler, [golang/go #83501](https://github.com/golang/go/issues/83501).
  Without optimization, Go says the same as Go Web.

### What these pages ran

**It was much less than it seemed.** Go's own coverage shows for 100 of these pages that only 9,249 of their 40,782
statements ever ran, 23 of 100. Most of the others waited behind conditions that never came true, such as
`if len(list) > 2` for a list with one element, or were in functions that nothing called.

So the pages were written anew: they first make most conditions true, their lists and maps have something in them,
and they call nearly all of their functions. Now 30,210 of 92,229 statements run in 57 pages. That's still only a
third of the code, but 530 statements on each page and not 92.

### 20,000 numbers with better pages

**Four kinds of mistakes showed up that nobody knew, and none of them has a message:**

| | What happens | Smallest page | First seen on |
|---|---|---|---|
| 1 | In `next := t.next`, the method gets a copy of `t`. Go makes a new copy for every call of `next`, and Go Web has one for all of them. So the second call sees what the first one changed | [method-value](testdata/method-value.go) | 10000398 |
| 2 | In `a, b := n, call(f)`, Go reads `n` after the call. When `call` runs `f`, and `f` changes `n`, Go Web still takes the old value. It should refuse that, and does when `f()` stands there itself | [value-next-to-call](testdata/value-next-to-call.go) | 158 |
| 3 | JSON goes into a list that is in its own first element. It gets one element too many | [json-cycle-grows](testdata/json-cycle-grows.go), [json-into-own-element](testdata/json-into-own-element.go) | 10001427 |
| 4 | In `[]int{1: next(), 0: n}`, Go calls `next` before it reads `n`, because it goes in the order of the source. Go Web goes in the order of the keys | [list-with-keys](testdata/list-with-keys.go) | 10007132 |

**Three of them are in ordinary code**, and all are as old as the translator, or nearly. `d8710c3`, whose 26,283 right
pages hadn't shown them, has them, too.

The second one was the first of a family: a call that changes the value next to it.
[WEB-018](../WEB-018-value-next-to-a-call) went through all forms of that, and found six more kinds that these random
pages hadn't shown.

The first 2,000 numbers, from 10000001 on, ran with `71cd616` itself. Then the first two kinds were repaired in a
copy of it, so that they couldn't hide others, and the numbers to 10016000 ran with that copy. The other 4,000 haven't
run yet, because the tables of the other experiments came first:

| | Pages |
|---|---:|
| The same as in Go | 14,862 |
| Go Web stops them with a message that its guide lists | 367 |
| Go Web refuses them, with a reason | 291 |
| Both stop, and Go first does a call that comes later in the same statement | 6 |
| Go disagrees with itself | 15 |
| Go gives no answer | 5 |
| **Another answer** | **10** |
| All | **15,556** |

Five of the ten put JSON into a list that is in its own element, one has a list with keys, and the other four ask
something [that Go leaves open](#what-went-wrong-on-the-way).

**With all repairs, none was wrong so far.** On 29 December, 977 other pages, those of the numbers from 1798500000 to
1798500999, ran with [6d62660](https://github.com/gav4you/go-web/commit/6d62660), and
[to their end](#what-went-wrong-on-the-way). Go and Go Web wrote down the same 1,466,289 results. 23 of the pages were
refused, 26 stop with a message that the guide lists, and one stops a little sooner than in Go. With 95% certainty, at
most one page in 318 is wrong.

**What the prediction was worth:**

- **At least one new kind showed up,** which I had given 55 of 100. It was four, and for two or more I had said 25 of
  100.
- **It isn't rare code.** I had expected large numbers, lists that share their elements, or packages that start in a
  certain order. Three of the four are in ordinary code.
- **Go disagrees with itself on one page in 1,000,** and not on one in 200.

**When both stop,** as in `add(p.n, hear(5))` with a `p` that is nil, Go calls `hear` before it finds out that `p` is
nil, and Go Web finds that out first. Go's specification allows both. Nobody who looks at the page can see it,
because an action that stops doesn't change anything there.

**When Go disagrees with itself,** its optimizer is wrong. 14 of the 15 pages use `append` to put a list into itself:
that is [golang/go #83501](https://github.com/golang/go/issues/83501), and with Go 1.28rc1 all 14 give the same answer
as Go Web. Page 10008217 shows another mistake, and I found no report of it. Since Go 1.25, and in 1.28rc1, too,
`&list[n-1] == &list[0]` can be false for `n = 1`: [go-first-element](testdata/go-first-element.go).

**When Go gives no answer,** its own JSON code stops with "reflect: slice index out of range". The pages put JSON
into a list that is in its own element there, too.

### Structs that nothing points to

[Planted mistakes](../WEB-007-what-random-pages-miss) showed a gap in all these pages. Go Web looks through a whole page
for what can change a struct through a second name, such as a pointer. Where nothing can, it writes shorter code: it
puts a new value in the place of the old one instead of changing it, and leaves out some copies. Ordinary pages have
many structs like that. In 40 random pages, only 12 of 464 types were.

With `-apart`, everything that points to most of the structs is taken out of a page. 528 of these pages, from the
numbers 1 to 600, ran on 30 December with [6d62660](https://github.com/gav4you/go-web/commit/6d62660). Go and Go Web
wrote down the same 391,036 results. With 95% certainty, at most one page in 177 is wrong.

### What went wrong on the way

- **The test compared only the first 3,000 results of a page.** This limit was from the time of the first pages, and
  only 4 of 354 of them reach it. Of the better ones, 24 of 143 do, and 26 of 100 results come after it. So a quarter of
  what the numbers to 10016000 showed was never compared, and more than half of the first runs about
  [JSON](../WEB-022-json-texts) and [calculations](../WEB-024-numbers-and-texts). Nobody saw it, because the count of
  right pages looks the same. Now a page can write down a million results, the program says how many it has compared,
  and it fails if a page has more.
- **The test couldn't see half a letter.** Go and the page both write down their results as JSON, and JSON puts U+FFFD
  in the place of a letter that can't exist. So a text with half a letter in it counted as the same as one with U+FFFD,
  which Go has there. I saw it because nobody noticed a mistake that I had [planted](../WEB-007-what-random-pages-miss)
  at the first of these letters, U+D800. Now both sides say when a text has one.
- **Two pages that stopped at the same place counted as the same,** also if one of them stopped for another reason. Now
  that is another answer. It showed that a page which calls a function that is nil stops with the words of the browser,
  "is not a function". Go says "nil pointer dereference" there. That's the same reason, so it counts as the same.
- **So the 977 pages and the 528 without pointers ran again** on 30 December, with the repaired test. None was wrong.
  The same goes for all pages about JSON and calculations.
- **The test hid a crash of the translator.** What Go Web refuses is taken out of a page, and a crash of the
  translator also names a place in the page. So that place was taken out, too, and the rest was right. Now a crash
  counts, and a planted one shows that. The first 200 of the 30,000 numbers ran again, and none of them had one.
- **Go's own compiler gave up on one page.** Go 1.27.5 ends with "internal compiler error" when a list is put into
  an element of an array that has no elements. Such pages don't come up anymore, and one that still does wouldn't
  take the others with it.
- **The 20,000 numbers had to start five times.** The test took a label that it had left over itself for a new reason
  to refuse a page. Then a page never ended, because the test had cut out the line that ends its loop, and 99 others
  waited for it, five minutes each time. Now such a loop goes as a whole, and a page that never ends is named after
  20 seconds. Then there was the second mistake to repair. And twice, somebody changed a file that the program was
  just about to read. Since then it runs in a folder of its own.
- **The test knew too few reasons to refuse a page.** It took four pages for wrong because of a pointer to a number, to
  a map, or to `true` and `false`. Go Web's guide says that it doesn't translate those. The table counts them as
  refused.
- **Page 10001736 asked something that Go leaves open:** whether two pointers to a value without a size are equal.
  Such pages don't come up anymore. Because of that, 3 of 100 numbers give another page than they did in this run,
  which had the generator of [2bd5494](https://github.com/gav4you/go-web/commit/2bd5494).
- **Two mistakes of Go Web showed up while planning these pages.** A page stopped at a click when two of its packages
  that load later had the same name, or when one was called `constructor`. Both are repaired in
  [9e96325](https://github.com/gav4you/go-web/commit/9e96325). The random pages couldn't have found them, because
  they don't use a browser.

## What this doesn't show

- **What the pages don't have.** They only have what their generator knows, and
  [WEB-007](../WEB-007-what-random-pages-miss) says which mistakes they would miss.
- **What comes after a stop.** About 23 of 100 pages stop before their end, in Go, too, with a nil pointer or an index
  that is too large. Nobody compares what they would have done after that.
- **The browser.** The JavaScript runs in Node.js, which has the engine of Chrome, and without a page around it.
  [WEB-030](../WEB-030-random-pages-in-browsers) asks the other engines: Q-24.
- **What was refused.** Go Web refused 2 of 100 lines of the first pages and 6 of 100 of the better ones, and these
  were taken out.
- **Whether a refusal is right.** A page only shows what Go Web does with what it accepts.
