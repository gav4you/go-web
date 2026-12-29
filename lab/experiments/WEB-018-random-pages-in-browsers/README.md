# WEB-018 Do the random pages give the same answers in every browser?

| | |
|---|---|
| **Question** | Does a page that gives Go's answers in Node.js also give them in Chrome, Firefox and Safari, new and old, and on a phone? |
| **Answer** | Open |
| **Date** | 29 December 2026 |

[WEB-001](../WEB-001-random-pages) compares random pages with Go, but it runs them in Node.js. That has the engine of
Chrome. Firefox and Safari have others, and what page code does there was only tested with the pages that we wrote
ourselves.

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

**The case that has to fail:** a page with the last of its answers changed. A browser that finds nothing wrong
with it proves nothing about the others.
