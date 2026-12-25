# WEB-006 Does a page stay small when its website gets large?

| | |
|---|---|
| **Question** | Does a page open with as little code in a website with 1,000 pages as in one with 10, and how long does it take to build them? |
| **Answer** | Yes. The same page is the same file in both, and opens with about 5,260 bytes, although the large website has 12,001 functions. All 1,000 pages are built in 8 seconds, and in 22 the first time |
| **Evidence** | Level 2: websites that a program writes, on Linux. A page that uses all shared functions had to be much larger, and was |
| **Decision** | Nothing to repair. This runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 25 December 2026 |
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

| Pages | Functions | A page opens with | The page that uses everything | Built the first time | Built again |
|---|---|---|---|---|---|
| 10 | 121 | 5,254 to 5,263 bytes | 4,301 bytes | 0.2 s | 0.2 s |
| 100 | 1,201 | 5,254 to 5,266 bytes | 9,754 bytes | 2.0 s | 0.9 s |
| 1,000 | 12,001 | 5,254 to 5,270 bytes | 61,273 bytes | 22 s | 8.3 s |

- **All pages of the smaller websites are the same files in the larger ones.** Page 999 is seven bytes larger than
  page 0 because its own numbers have more digits.
- **The first time takes longer** because Go compiles every package once, to check it. After that, it only looks
  at those that have changed.
- **One page alone** takes 0.4 seconds, when somebody names it: `goweb build ./page0001`.

What grows is the part that every page has. In the morning, page 0 had 4,083 bytes, and now it has 5,254. Of these
1,171 bytes, 649 came with the messages for visitors when something doesn't load
([9f02102](https://github.com/gav4you/go-web/commit/9f02102)), and 316 mostly with looking for elements that other
scripts replace ([5c6e7d6](https://github.com/gav4you/go-web/commit/5c6e7d6)).

## What this doesn't show

- Real websites. These pages are all alike, and nobody has written 1,000 pages with Go Web yet.
- Pages with film, 3D or a search, which need more of the platform.
- The time in the browser. That depends on the page, not on its website.
- Windows and Mac, where building takes another time.
