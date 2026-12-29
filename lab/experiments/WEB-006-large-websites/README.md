# WEB-006 Does a page stay small when its website gets large?

| | |
|---|---|
| **Question** | Does a page open with as little code in a website with 1,000 pages as in one with 10, and how long does it take to build them? |
| **Answer** | Yes. The same page is the same file in both, and opens with about 6,470 bytes, although the large website has 12,001 functions. All 1,000 pages are built in 16 seconds, and in 30 the first time |
| **Evidence** | Level 2: websites that a program writes, on Linux. A page that uses all shared functions had to be much larger, and was |
| **Decision** | Nothing to repair in the pages. The build did one thing for every page that it could do once, and that is repaired. This runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
| **Next** | Q-05 |

People complain about Go's WebAssembly because every visitor gets the whole program, however little of it a page
needs. Go Web promises that a page only gets what it uses. Its demo shows that with four pages.

## Prediction

Nobody wrote one down before the first run. A few hours earlier, a website with 1,000 pages had been built by hand
once, with an [older version](https://github.com/gav4you/go-web/commit/a400b52), and there its pages had been the
same size.

## Test

`go run .` writes three websites, with 10, 100 and 1,000 pages. Each page has

- data in JSON, five functions of its own, and a button,
- a dialog, whose code can wait until somebody presses that button,
- and five of the functions that all pages share. There are 50, 500 and 5,000 of them.

Then it builds each website twice with the platform's own command, `goweb build`, and compares the code with which
the pages open, compressed as a server sends it.

**The case that has to come out worse** is one more page, which uses all shared functions. In the largest website
it has to be at least five times as large as the others. Otherwise this test wouldn't notice if every page got
everything.

It fails if a page of a small website is another file in a larger one, if any page is more than 5% larger than
those of the smallest website, or if 1,000 pages take more than a minute. It needs Go 1.26 or newer, and takes 40
seconds.

## Result

With [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| Pages | Functions | A page opens with | The page that uses everything | Built the first time | Built again |
|---|---|---|---|---|---|
| 10 | 121 | 6,464 to 6,472 bytes | 5,150 bytes | 0.2 s | 0.3 s |
| 100 | 1,201 | 6,464 to 6,475 bytes | 10,812 bytes | 2.5 s | 1.7 s |
| 1,000 | 12,001 | 6,464 to 6,482 bytes | 62,273 bytes | 30 s | 16 s |

- **All pages of the smaller websites are the same files in the larger ones.** Page 999 is seven bytes larger than
  page 0 because its own numbers have more digits.
- **The first time takes longer** because Go compiles every package once, to check it. After that, it only looks
  at those that have changed.
- **One page alone** takes 0.4 seconds, when somebody names it: `goweb build ./page0001`.

**What grows is the part that every page has:**

| Version | Page 0 | What came with it |
|---|---|---|
| 25 December, in the morning | 4,083 bytes | |
| [36ab7f7](https://github.com/gav4you/go-web/commit/36ab7f7) | 5,254 bytes | Messages for visitors when something doesn't load, and looking for elements that other scripts replace |
| [097766d](https://github.com/gav4you/go-web/commit/097766d) | 5,758 bytes | Starting again when a script puts the next page into the same document |
| [d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf) | 6,348 bytes | What somebody typed comes back after Back, and an address stays that of its page |
| [6d62660](https://github.com/gav4you/go-web/commit/6d62660) | 6,464 bytes | JSON that goes into a list that contains itself gives the same as in Go |

**The build's time grew with the square of the number of pages,** from
[8d13957](https://github.com/gav4you/go-web/commit/8d13957) to
[d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf). It notes from which files the code was made, so that a server
can tell when they have changed, and it made this whole list again for each page. This test had shown it: building 1,000
pages again took 18 seconds, and with a list that is made once 15. Since 6d62660 the build makes it once. What is left
grows with the number of pages: about 11 thousandths of a second for each of them to translate it, and 2 to pack it, one
page after the other.

## What this doesn't show

- Real websites. These pages are all alike, and nobody has written 1,000 pages with Go Web yet.
- Pages with film, 3D or a search, which need more of the platform.
- The time in the browser. That depends on the page, not on its website.
- Windows and Mac, where building takes another time.
