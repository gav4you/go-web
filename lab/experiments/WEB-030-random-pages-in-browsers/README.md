# WEB-030 Do the random pages give the same answers in every browser?

| | |
|---|---|
| **Question** | Does a page that gives Go's answers in Node.js also give them in Chrome, Firefox and Safari, new and old, and on a phone? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -site DIR` on Linux, and then any web server for DIR |
| **Date** | 29 December 2026 |

[WEB-001](../WEB-001-random-pages) compares random pages with Go, but it runs them in Node.js. That has the engine of
Chrome. Firefox and Safari have others, and what page code does there was only tested with the pages that we wrote
ourselves.

[What came out so far](#result): yes in Chromium and Firefox, new ones and those from 2020. Safari, WebKit, Windows and
phones are still open.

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
[WEB-024](../WEB-024-numbers-and-texts) ask what random pages hardly do: numbers at the edges of their types, letters from
all over the world, and JSON that is wrong somewhere. Eight of their 3,355 pages, those about package `math`, had run in
Chromium 159 before, to see if a table can become a website. The others hadn't run in any browser.

- **No page differs in Chromium 159 and Firefox 162:** 90 of 100.
- **One differs in a browser from 2020:** 15 of 100. If so, then most likely because that browser knows fewer letters,
  or because Go Web uses something that it doesn't have yet.

**The case that has to fail:** a page with the last of its answers changed. A browser that finds nothing wrong
with it proves nothing about the others.

## Test

`go run ../WEB-001-random-pages -site DIR` compares random pages with Go as always, and then writes them into DIR as a
website. Whoever opens it gets all pages run in the browser, one after another. Each value that a page writes is
compared with the one from Go, and so is the place where a page stops. At the end, the website says what it has found,
in words for a person and in `globalThis.random` for a program. So it also works on a phone that nobody can control
from a computer.

This ran with [`6d62660`](https://github.com/gav4you/go-web/commit/6d62660), the numbers 1798500000 to 1798500999 and
Go 1.27.5. Together with the smallest pages of older mistakes, that gives 988 pages. The ones that Go Web refuses are
not in there.

**The case that has to fail** is a part of every such website: one more page, with the last of Go's answers changed.
Without a difference there, the website says that it can't tell anything.

## Result

| Browser, on Linux | Pages | Values | Stops | Differences | Seconds |
| --- | --- | --- | --- | --- | --- |
| Chromium 159 | 988 | 1,162,244 | 226 | 0 | 13 |
| Chromium 86, from 2020 | 988 | 1,162,244 | 226 | 0 | 20 |
| Firefox 162 | 988 | 1,162,244 | 226 | 0 | 18 |
| Firefox 79, from 2020 | 988 | 1,162,244 | 226 | 0 | 29 |

Each of them noticed the changed answer. With 988 pages and no difference, at most 3 pages in 1,000 would differ in
one of these browsers, with 95% certainty.

### What the prediction was worth

It holds so far. But it was about every browser, and the engine of Safari hasn't run these pages yet.

## What this doesn't show

- **Safari, WebKit, Windows and phones.** The browser tests of Go Web get a check that opens such a website, with new
  random pages in every run. Their results belong into the table above.
- **What a page does with the browser,** such as writing into an element or sending a form. These pages only
  calculate.
- **Code that runs often.** An engine makes a function faster after thousands of calls, with another part of itself.
