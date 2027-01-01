# WEB-007 Which mistakes would the random pages not notice?

| | |
|---|---|
| **Question** | If somebody breaks a small thing in Go Web, which of the mistakes do the random pages not notice? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -mistakes 30 -pages 100` on Linux |
| **Date** | 30 December 2026 |

[WEB-001](../WEB-001-random-pages) sends random pages through Go and Go Web. That none of them is wrong only
means something if they would notice a mistake. On 25 December 2026 they had found 16 kinds of real mistakes, but
only three of the 25 kinds that reading the code had found.

[What came out so far](#result): 100 random pages miss 42 of 100 mistakes, and more of them hardly help. All tests
together notice 166 of 208, and 35 of the others can't change an answer.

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
JavaScript is different now. Then it compares what they do with Go, in the same way as WEB-001. What takes too long gets
a second try with five times the time, and only counts as a mistake that somebody notices if that isn't enough, either.

What Go Web refuses in a page gets taken out in WEB-001, step by step. Here, each of these steps is translated, too.
So the program sees when a mistake makes Go Web refuse more or less than before.

**What isn't a mistake may not be noticed.** Without one, nothing may change. The program checks that before the first
mistake and after the last one. It also adds a blank line to the end of every page, and nothing may notice that.
Otherwise it stops.

```sh
go run ../WEB-001-random-pages -mistakes 30 -pages 100         # every thirtieth mistake
go run ../WEB-001-random-pages -mistakes 10 -json -pages 100   # every tenth in the JavaScript, with the pages of a table
```

The mistakes come in a mixed order that is always the same, so the first ones are a fair sample of all.

The pages of a table, such as those with JSON, are only asked about the JavaScript, because the rest of Go Web hardly
matters to them.

## Result

### The first pages noticed only 55 of 100

With 884 of the pages that WEB-001 had until then, and Go Web `9e96325`. The program went through the code from
`builder.go` to `order.go`, and was stopped after 382 of 1,047 mistakes, because the answer was clear:

| What the mistake did | Mistakes |
|---|---:|
| The translator crashed or hung, or a page stopped where Go doesn't | 139 |
| Another answer | 53 |
| **Noticed** | **192** |
| Other JavaScript, but the same answers | 71 |
| Only more was refused, or a page stopped with a message that the guide lists | 45 |
| The same JavaScript | 40 |
| No page came to the place | 34 |

That's 192 of the 348 mistakes to whose place a page came, 55 of 100. **So 26,283 pages without a wrong answer
meant less than they seemed to.** 1,000 pages noticed 2.6 of 100 more than 300 did, so more of the same pages
wouldn't have helped.

Go's own coverage showed why: only 23 of 100 statements in these pages ever ran. The others waited behind conditions
that never came true. So the pages were written anew, see
[WEB-001](../WEB-001-random-pages/README.md#what-these-pages-ran).

### The better pages

100 of them, with Go Web [6d62660](https://github.com/gav4you/go-web/commit/6d62660) and every thirtieth of 6,228
mistakes, on 29 and 30 December 2026. 97 could be used:

| What the mistake did | In the translator | In its JavaScript |
|---|---:|---:|
| The translator crashed or hung, or a page stopped where Go doesn't | 46 | 7 |
| Another answer | 17 | 13 |
| Something was refused for a reason that the test doesn't know | 14 | 0 |
| **Noticed** | **77** | **20** |
| Other JavaScript, but the same answers | 24 | 11 |
| Only more was refused, or a page stopped with a message that the guide lists | 5 | 0 |
| The same JavaScript | 30 | 0 |
| No page came to the place | 36 | 5 |

**The pages noticed 97 of the 167 mistakes to whose place they came, 58 of 100:** 77 of 136 in the translator, 57 of
100, and 20 of 31 in the JavaScript, 65 of 100.

**So better pages alone didn't help as much as I had hoped.** A new reason to refuse something didn't count in the run
above. Without this row it's 63 of 136 in the translator now, 46 of 100, after 55. But it took 100 pages for that, and
not 884.

**More of the same pages help little.** One page notices 56 of the 97, ten notice 77, and 50 notice 93. 300 other
random pages got 48 of the mistakes that these had missed, and noticed 2 more.

### What the tables add

The tables of WEB-014 to WEB-028 came after the first run, because it had said that better pages come first. All
mistakes that the 100 pages had missed went on to them, and then to everything else that tests Go Web:

| Who was asked | New ones noticed | Together |
|---|---:|---:|
| 100 random pages, as above | 97 | 97 |
| 300 other random pages, only about 48 mistakes | 2 | 99 |
| 399 pages from all tables | 7 | 106 |
| The 45 small pages that WEB-001 had until then | 2 | 108 |
| 110 random pages in which [nothing points to most structs](../WEB-001-random-pages/README.md#structs-that-nothing-points-to) | 1 | 109 |
| Whole tables, only about 15 mistakes | 9 | 118 |
| [A new small page](../WEB-001-random-pages/testdata/planted.go), see below | 7 | 125 |
| A new page with long lists, see below | 1 | 126 |
| Go Web's own tests, only about the translator | 40 | **166** |

**Together they notice 166 of 208, 80 of 100:** 135 of 172 in the translator, and 31 of 36 in the JavaScript.

### What the unnoticed ones showed

A mistake that nobody notices says what the pages don't have. So I read the code at each of these places, and at those
of other runs with one table each. Seven things were missing:

| About what | What no page had | Where it is now |
|---|---|---|
| Loops over maps | A loop that adds to a map, and calls nothing | 138 pages of [WEB-026](../WEB-026-loops) |
| Structs in maps | One that comes out of a map or goes into one, and is changed afterwards | Seven more steps in [WEB-028](../WEB-028-maps) |
| Texts | One of 64 bytes or more, one with U+0080, and a long one that is cut twice | Four more texts and a page in [WEB-024](../WEB-024-numbers-and-texts) |
| The message of `strconv.Atoi` | Letters that it writes in another way, such as U+007F | 398 letters in WEB-024 |
| Structs that nothing points to | Many of them. Go Web writes shorter code for these, and random pages point to nearly all | `-apart`, and the new small page |
| Lists | One with more than 32,000 bytes | A page in [WEB-020](../WEB-020-lists-that-share) |
| Letters that can't exist | The comparison itself couldn't see half a letter | [Repaired](../WEB-001-random-pages/README.md#what-went-wrong-on-the-way) |

**One of the longer texts showed a real mistake of Go Web,** in `strconv.Atoi`, which the 90 texts before it hadn't
shown. In all the other places, Go Web does what Go does.

**42 mistakes are left.** I read the code there, too:

- **35 can't change an answer.** They make Go Web more careful than it has to be, or slower, or they change a name, a
  message, or how something is written.
- **Five are about things that my pages don't have:** two about calls of the browser, two about generic functions, which
  Go Web has to refuse, and one about packages outside of a module.
- **One changes what `println` writes** into the browser's console, which the test doesn't read.
- **One is about JSON that goes into a list which contains itself.** There, Go's own JSON code fails.

### What the prediction was worth

- **Places that no page needs:** 36 of 172 in the translator, 21 of 100. I had said 20.
- **The translator's code:** 57 of 100 noticed, after 55 with the first pages. I had said 75, and that fewer than 60
  mean that better pages come before more of them. So the tables came.
- **The JavaScript:** 65 of 100, and I had said at least 75.
- **What it should refuse:** 17 of the 208 take a refusal away. For ten of them no page had the code that should be
  refused, six changed nothing, and one was noticed. So it's fewer than half, as I had said, and much fewer.
- **More pages:** They helped little, as I had said.

### What went wrong on the way

- The first three tries broke off. A planted mistake made Go Web accept a page that ran for ever in Go itself, another
  one filled the memory, and listing all pages with `go list` took minutes after each crash.
- A fourth one failed while it read the better pages, for a reason that nobody found out. It didn't happen again.
- The program was too slow twice, and started again: once because it read all pages again for every mistake, and once
  because Go compiled them all to WebAssembly on the way.
- **The program took slow answers for noticed mistakes.** The translators kept up to 450 pages in their memory. The
  better pages are larger, so it was full, and everything became slow. After 14 seconds the program said that the
  translator hangs. On 25 December, 14 of the first 139 mistakes with the better pages were counted like this, all at
  the same page, and the result seemed to be 96 of 100. Now less stays in the memory, and there is a second try. The
  first pages are smaller, and none of the seven hangs in their run looks like that.
- **Then it compared some pages with the wrong answer,** and said that they noticed what they didn't. A page is
  translated in one package first, and then in several. Go starts these in another order, so each version has its own
  right answer. The program compared both with the answer of the last one. I saw it because 17 different mistakes were
  all noticed at the same page, among them one that only changes the indentation. 23 of 120 were false. So the first
  count with the better pages, 96 of 100, was too high, and so was the second, 72. Now the blank line that nobody may
  notice checks that.
- **Both kinds of pages were compared only up to their first 3,000 results** until 29 December. A quarter of what the
  better pages write down came after that, see [WEB-001](../WEB-001-random-pages/README.md#what-went-wrong-on-the-way).
  The numbers for the first pages are from that time, but only 4 of 354 of these pages write down so much.

## What this doesn't show

- **The Go Web that is on `main` now.** The program can only put mistakes into the one of [pull request
  2](https://github.com/gav4you/go-web/pull/2), which is newer. The question stays open until that is there.
- **What has to stop a page.** The pages of the tables never stop, so they don't notice when an index that is too large
  isn't.
- **Larger mistakes.** Each of these is in one place. Something that was forgotten altogether, or misunderstood, isn't
  among them.
- **Start-up code and package variables of the translator** have no planted mistakes, because they run only once,
  before a mistake can be turned on.
- **`web.js`**, which connects a page to the browser, isn't in it. Its tests are
  [EXP-055](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes)'s
  question.
- **Only every thirtieth mistake was tried** with the better pages, so the shares are right to about 7 of 100. In the
  first run it was every fifth, and they are right to about 5 of 100.
