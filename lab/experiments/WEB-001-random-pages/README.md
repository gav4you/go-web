# WEB-001 Does Go Web give the same answers as Go on pages that nobody wrote?

| | |
|---|---|
| **Question** | Does the Go Web in this repository ever give another answer than Go on random pages? |
| **Answer** | Open |
| **Repeat it** | `go run .` on Linux, Windows and Mac |
| **Date** | 25 December 2026 |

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

1. **The case that has to fail:** the small pages with an old version of Go Web, `3d8921d`, which has two of these
   mistakes. If the program doesn't notice exactly these two, it stops, because then it proves nothing.
2. The 24 small pages in [testdata](testdata): one for every mistake that was ever found, and one that has to stop
   while it starts. None of them may be refused.
3. 500 random pages. Go Web may refuse one with a reason, or stop it with a message that its guide lists. Anything
   else that isn't like in Go is a mistake.

A random page has up to four packages, whose code may load later. What Go Web refuses in it is taken out, until it
accepts the rest.

The same number always gives the same page, so other numbers are other pages:

```sh
go run . -seed 5000 -pages 1000           # other pages, about 300 in a minute
go run . -seed 5000 -pages 1000 -shrink   # and makes those that fail as small as possible
go run . -page testdata/left-replaced.go  # only this one
go run . -goweb DIR                       # with the Go Web in another folder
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

### What went wrong on the way

- **The test hid a crash of the translator.** What Go Web refuses is taken out of a page, and a crash of the
  translator also names a place in the page. So that place was taken out, too, and the rest was right. Now a crash
  counts, and a planted one shows that. The first 200 of the 30,000 numbers ran again, and none of them had one.
- **Go's own compiler gave up on one page.** Go 1.27.5 ends with "internal compiler error" when a list is put into
  an element of an array that has no elements. Such pages don't come up anymore, and one that still does wouldn't
  take the others with it.
- **Two mistakes of Go Web showed up while planning these pages.** A page stopped at a click when two of its packages
  that load later had the same name, or when one was called `constructor`. Both are repaired in
  [9e96325](https://github.com/gav4you/go-web/commit/9e96325). The random pages couldn't have found them, because
  they don't use a browser.

## What this doesn't show

- **What the pages don't have.** They only have what their generator knows, and
  [WEB-005](../WEB-005-what-random-pages-miss) says which mistakes they would miss.
- **The browser.** The JavaScript runs in Node.js, which has the engine of Chrome, and without a page around it.
  Firefox and Safari have other engines: Q-24.
- **What was refused.** Go Web refused 2 of 100 lines of the first pages and 6 of 100 of the better ones, and these
  were taken out.
- **Whether a refusal is right.** A page only shows what Go Web does with what it accepts.
