# WEB-030 Do the random pages give the same answers in every browser?

| | |
|---|---|
| **Question** | Does a page that gives Go's answers in Node.js also give them in Chrome, Firefox and Safari, new and old, and on a phone? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -site DIR` on Linux, and then any web server for DIR |
| **Date** | 30 December 2026 |

[WEB-001](../WEB-001-random-pages) compares random pages with Go, but it runs them in Node.js. That has the engine of
Chrome. Firefox and Safari have others, and what page code does there was only tested with the pages that we wrote
ourselves.

[What came out so far](#result): yes in Chromium and Firefox, new ones and those from 2020, and in the engine of Safari.
Safari itself, Windows and phones are still open.

## Prediction

Written on 29 December 2026, before the first of these pages ran in a browser.

**No page differs.** Page code is made of whole numbers, texts, lists and maps, and JavaScript's specification
says what these do, to the last bit. Go Web's own tests agree: 481,973 calculations give the same results in all
browsers. If I'm wrong, then most likely in one of these:

- **Calls inside of calls.** Every engine has room for another number of them. The random pages stop at a few hundred,
  so this shouldn't show.
- **Large and small letters.** A browser from 2020 knows fewer of them than Go does.
- **A mistake in an engine.** The pages run every function only a few times, so they hardly test the parts of an
  engine that make code faster.

After 3,000 pages without a difference in one browser, at most one page in 1,000 would still differ there, with 95%
certainty.

A single page that differs in Firefox or Safari and not in Node.js would change my mind. Then these pages have to run
in all browsers with every change, and not only in Node.js.

### For JSON and calculations

Written on 29 December 2026 at 21:03 UTC. The tables of [WEB-022](../WEB-022-json-texts) and
[WEB-024](../WEB-024-numbers-and-texts) ask what random pages hardly do: numbers at the edges of their types, letters
from all over the world, and JSON that is wrong somewhere. Eight of their 3,355 pages, those about package `math`, had
run in Chromium 159 before, to see if a table can become a website. The others hadn't run in any browser.

- **No page differs in Chromium 159 and Firefox 162:** 90 of 100.
- **One differs in a browser from 2020:** 15 of 100. If so, then most likely because that browser knows fewer letters,
  or because Go Web uses something that it doesn't have yet.

At 21:36 UTC, before the engine of Safari ran any of all these pages: **no page differs there, too,** 85 of 100. Its
engine compiles code in other ways than those of Chrome and Firefox. And if it knows an older Unicode than Go does,
then letters that are new could stay small where Go makes them large.

**The case that has to fail:** a page with the last of its answers changed. A browser that finds nothing wrong
with it proves nothing about the others.

## Test

`go run ../WEB-001-random-pages -site DIR` compares random pages with Go as always, and then writes them into DIR as a
website. Whoever opens it gets all pages run in the browser, one after another. Each value that a page writes is
compared with the one from Go, and so is the place where a page stops. At the end, the website says what it has found,
in words for a person and in `globalThis.random` for a program. So it also works on a phone that nobody can control
from a computer.

This ran with [`6d62660`](https://github.com/gav4you/go-web/commit/6d62660), the numbers 1798500000 to 1798500999 and
Go 1.27.5. Together with the smallest pages of older mistakes, that gives 992 pages. The ones that Go Web refuses are
not in there. A second website has all pages about JSON and calculations, `-site DIR -json -values`.

Safari only runs on Apple's computers, but its engine, JavaScriptCore, also comes with Linux, as the program `jsc`. The
website can run there without a browser: `cd DIR && jsc -m jsc.js`. A page may ask for `TextEncoder` and `TextDecoder`,
which only a browser has, and gets them from the test then.

**The case that has to fail** is a part of every such website: one more page, with the last of Go's answers changed.
Without a difference there, the website says that it can't tell anything.

## Result

On 30 December 2026, with the repair of [`strconv.Atoi`](../WEB-024-numbers-and-texts/README.md#result):

| Browser, on Linux | Random pages | Their values | Pages about JSON and calculations | Their values | Differences |
|---|---:|---:|---:|---:|---:|
| Chromium 159 | 992 | 1,466,388 | 3,357 | 24,033,661 | **0** |
| Chromium 86, from 2020 | 992 | 1,466,388 | 3,357 | 24,033,661 | **0** |
| Firefox 162 | 992 | 1,466,388 | 3,357 | 24,033,661 | **0** |
| Firefox 79, from 2020 | 992 | 1,466,388 | 3,357 | 24,033,661 | **0** |
| JavaScriptCore of WebKitGTK 2.52.6, without a browser | 992 | 1,466,388 | 3,357 | 24,033,661 | **0** |

Each of them noticed the changed answer. With 992 random pages and no difference, at most 3 in 1,000 would differ in one
of these browsers, with 95% certainty. 227 of the 992 stop before their end, in Go, too, and nobody compares what would
have come after that.

All but four of these pages had run in the five engines on 29 December already, and no page differed. Then the test
learned to tell [half a letter](../WEB-001-random-pages/README.md#what-went-wrong-on-the-way) from the sign for a broken
one, so they ran once more.

**What went wrong on the way:**

- **The random pages ran twice.** The first time, a page kept only its first 3,000 values, see
  [WEB-001](../WEB-001-random-pages/README.md#what-went-wrong-on-the-way), and so 1,162,244 in all.
- **Firefox 79 seemed to have -0 in place of 0,** on some pages about JSON and one random page. The pages were right,
  and the test was wrong. It asked `Object.is(x, -0)`, and this version sometimes says yes when `x` is 0. That
  happens after about a thousand calls, when the function has seen whole numbers and something that is no number, such
  as a text. Now the test asks `1 / x < 0`. Go Web's own code asks in the old way in four places. I tried these with
  many kinds of values, 60,000 times each, and none was wrong there.

### What the prediction was worth

It holds so far, also in the engine of Safari. But it was about every browser, and Safari itself hasn't run these pages
yet. For JSON and calculations, the browsers from 2020 are as good as the new ones. I had given 85 of 100 for that,
and as much for the engine of Safari. That one knew no letters of Unicode 16, such as U+A7CB, and Go does. So what Go
Web adds for them works.

## What this doesn't show

- **Safari itself, Windows and phones.** The browser checks of Go Web can open such a website there, with new random
  pages in every run. Then their results belong into the table above.
- **What a page does with the browser,** such as writing into an element or sending a form. These pages only
  calculate.
- **Random code that runs often.** An engine makes a function faster after thousands of calls, with another part of
  itself. Only the pages about JSON and calculations call theirs so often, and that showed the mistake of Firefox 79.
