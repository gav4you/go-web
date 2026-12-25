# WEB-002 Can page code do what ordinary websites do, in every browser?

| | |
|---|---|
| **Question** | Can a page made with Go Web do what ordinary websites do, in Chrome, Firefox and Safari, and what happens to it where people really open it? |
| **Answer** | In part. Of 49 small things that looked doubtful, 29 work, 17 fail, and 3 are refused when the page is built. Known test apps nearly all work. The three browsers agree in everything that their tools can test |
| **Evidence** | Level 3: every page ran in Chrome 159 and Firefox 162 on Linux and in Safari 27.2 on a Mac, and the same page made by hand in JavaScript passed the same check |
| **Decision** | First keep a form that somebody sends before the page's code has arrived, because it is lost without a message. Then the address, every kind of request and the time, in the order of [the coverage page](../../COVERAGE.md#what-to-close-first) |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 25 December 2026 |
| **Next** | Q-14 |

This goes on from
[EXP-054](https://github.com/gav4you/Golang-Development-Project/tree/claude/project-thread-1i5e5x/lab/experiments/EXP-054-ordinary-pages),
which asked 42 of these things about an older version, in Chrome alone. This one tests the platform in this
repository. [ordinary.yml](../../../.github/workflows/ordinary.yml) repeats it whenever the platform changes,
and it fails if a page does less than before.

## Prediction

Written on 25 December 2026, after the first run in Firefox and before the first one in Safari: the three
browsers agree in all scenarios that their drivers can do. Nothing that fails in Chrome fails because of
Chrome. In Safari, up to three could differ, most likely those with Back, with a file from the disk, and
with a tab in the background.

## Test

`go run .` makes each page twice, with the same HTML: by hand in JavaScript, and with page code in Go, as
well as package `web` allows. Then it uses both as a visitor does, with real presses of the mouse and of
keys. The pages are in [scenarios.mjs](scenarios.mjs), [_pages](_pages) and [_release](_release).

**The page made by hand has to pass every check.** That shows that a browser can do it, and that the check
notices when it works.

Six test apps come from other people, who also wrote down what they have to do: four of the
[7GUIs](https://7guis.github.io/7guis/tasks/), [TodoMVC](https://todomvc.com/), and seven of the
[W3C's 30 patterns](https://www.w3.org/WAI/ARIA/apg/patterns/) such as tabs, menus and dialogs.

It needs Go 1.26 or newer, Node.js 24, and a browser, and takes about a minute for each. Firefox needs
geckodriver. Safari has to allow its driver, once, with `sudo safaridriver --enable`.

## Result

| | Works | Fails | Refused |
|---|---|---|---|
| What a visitor does | 11 | 6 | |
| What a page shows | 2 | 5 | 3 |
| What a page sends and gets | 6 | 2 | |
| What happens to a page | 10 | 4 | |

| Test app | Checks that pass |
|---|---|
| 7GUIs: temperature converter, flight booker, list of names, spreadsheet with 2,600 cells | 16 of 16 |
| TodoMVC | 11 of 12 |
| 7 of the W3C's patterns | 12 of 13 |

[chrome.txt](chrome.txt), [firefox.txt](firefox.txt) and [safari.txt](safari.txt) have all of them. Of the
41 things that EXP-054 had asked, too, 9 worked with that morning's version, and 23 do now.

These are the causes of what doesn't work:

| Cause | What fails because of it |
|---|---|
| **A mistake:** the page keeps what somebody clicks, types and chooses until its code is there, but not a form that is sent | The browser sends the form to the page's own address and loads the page again. What was written is gone and stands in the address, and nobody is told |
| **An event says too little** | Where somebody clicked. What is in a file. Text written in the page. How wide the window is. The address |
| **Page code can't say no** to what the browser does by itself | A menu for the right button. Dropping a card. A question before unsaved text is lost |
| **Nothing for it** in package `web` | Changing the address, so Back leaves the page, and TodoMVC's filter isn't in it. A canvas. A request with a header, so nobody can sign in with a token. Cookies. More rows at the end of a list |
| **No numbers or chance** in the library | A price, today's date, a dice |
| **The page's code can't run there** | Opened from the disk. In a frame with `sandbox`. The page says so in both |
| **One thing at a time** | A long calculation stops everything else |

Whatever is missing can be added today with an adapter, which is JavaScript written by hand. That is what
Go Web is meant to spare people.

### The browsers

| | Works | Fails | Refused | Its driver can't test |
|---|---|---|---|---|
| Chrome 159 | 29 | 17 | 3 | |
| Firefox 162 | 27 | 17 | 3 | 2: an address that Chrome fills in, and how much memory a page uses |
| Safari 27.2 | 26 | 16 | 3 | 4: the same two, a page from the disk, and a field that the browser fills in again after Back |

The prediction was right: no scenario differs. What looked different at first came from the drivers:

- Safari's driver doesn't let a page read a file that it chose, so the test chooses a copy of it in the page.
  In a frame, it counts from the corner of the window instead of the frame's. It keeps the last two pages in
  memory, so the test goes back three.
- GitHub's Macs with macOS 26 don't start Safari's driver, and `macos-15-intel` does.
- All of them wait until a page has loaded. A page that never ends needs the page load strategy `none`.

## What this doesn't show

- Phones: a finger, a screen keyboard, a page that the phone throws out of its memory.
- People. A keyboard for Japanese and a screen reader do more than this test can imitate.
- Older browsers. [older.mjs](older.mjs) opens a page in Chromium from 83 on and in Firefox from 91 on, for a
  page that does its checks by itself.
- The other 23 patterns of the W3C. From reading them, two can't be made for the reasons above: a splitter
  that is moved with the mouse, and an endless feed.
- How often websites need each of these. The 49 things are there because they looked as if they might fail, so
  "29 of 49" says nothing about websites in general. The coverage page uses Chrome's own statistics for that.

## What follows

When the platform can do more, `go run . -update` writes the new results. To ask another copy of the
platform, one browser, or only some of the pages:

```sh
go run . -goweb DIR                # DIR has the folder platform
go run . -browser firefox
go run . -only "3 times 2.50"
```
