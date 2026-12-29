# WEB-002 Can page code do what ordinary websites do, in every browser?

| | |
|---|---|
| **Question** | Can a page made with Go Web do what ordinary websites do, in Chrome, Firefox and Safari, and what happens to it where people really open it? |
| **Answer** | In part. Of 78 small things that looked doubtful, 49 work, 26 fail, and 3 are refused when the page is built. All that fail are things that page code can't do yet. Known test apps nearly all work. The three browsers agree in all but one of the things that their tools can test |
| **Evidence** | Level 3: every page ran in Chrome 159 and Firefox 162 on Linux and in Safari 27.2 on a Mac, and the same page made by hand in JavaScript passed the same check |
| **Decision** | Next come the address, every kind of request and the time, in the order of [the coverage page](../../COVERAGE.md#what-to-close-first) |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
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

A second round added 26 scenarios. Written at 12:49 and 13:03 UTC, after reading the platform's code and before
their first run: these seven work: fields with the names of a form's own functions, data from another website, a
visitor with a cookie, a connection that goes away, a hidden tab, somebody else's web component, and a table that
becomes a file. The others fail. For one of them, the copied text with an adapter, nobody wrote anything down.

The last three, a button that another script brings and two with Turbo, came from trying the real libraries, so
they have no prediction.

## Test

`go run .` makes each page twice, with the same HTML: by hand in JavaScript, and with page code in Go, as
well as package `web` allows. Then it uses both as a visitor does, with real presses of the mouse and of
keys. The pages are in [scenarios.mjs](scenarios.mjs), [_pages](_pages) and [_release](_release).

The second round came from looking at what stands around page code on real websites: forms that others wrote,
other scripts such as [HTMX](https://htmx.org) and [Turbo](https://turbo.hotwired.dev), other parts of the same
page, a browser that wants to be quick, and servers that answer with HTML.

**The page made by hand has to pass every check.** That shows that a browser can do it, and that the check
notices when it works.

Six test apps come from other people, who also wrote down what they have to do: four of the
[7GUIs](https://7guis.github.io/7guis/tasks/), [TodoMVC](https://todomvc.com/), and seven of the
[W3C's 30 patterns](https://www.w3.org/WAI/ARIA/apg/patterns/) such as tabs, menus and dialogs.

It needs Go 1.26 or newer, Node.js 24, and a browser, and takes less than a minute for Chrome and for Firefox,
because four of them share the work ([share.mjs](share.mjs)). Safari's driver allows only one, so that takes
three to four minutes. Firefox needs geckodriver. Safari has to allow its driver, once, with `sudo safaridriver --enable`.

## Result

With commit [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Works | Fails | Refused |
|---|---|---|---|
| What a visitor does | 18 | 10 | |
| What a page shows | 4 | 6 | 3 |
| What a page sends and gets | 8 | 6 | |
| What happens to a page | 19 | 4 | |

| Test app | Checks that pass |
|---|---|
| 7GUIs: temperature converter, flight booker, list of names, spreadsheet with 2,600 cells | 16 of 16 |
| TodoMVC | 11 of 12 |
| 7 of the W3C's patterns | 12 of 13 |

[chrome.txt](chrome.txt), [firefox.txt](firefox.txt) and [safari.txt](safari.txt) have all of them. Of the
42 things that EXP-054 had asked, too, 9 worked with that morning's version, and 23 do now.

### What went wrong

The first run of the second round was with [d8710c3](https://github.com/gav4you/go-web/commit/d8710c3), and found
these. They are repaired since, in [9e96325](https://github.com/gav4you/go-web/commit/9e96325),
[5c6e7d6](https://github.com/gav4you/go-web/commit/5c6e7d6),
[71cd616](https://github.com/gav4you/go-web/commit/71cd616) and
[097766d](https://github.com/gav4you/go-web/commit/097766d):

| What | What happened |
|---|---|
| **A form is sent before the page's code is there** | The browser sent it to the page's own address and loaded the page again. What was written was gone, and stood in the address |
| **A form has a field that is called `id`** | The event's ID was `[object HTMLInputElement]`, because in a browser such a field hides the form's own id |
| **A field stands outside of its form** and names it in its attribute `form` | The form's actions didn't hear that somebody types in it |
| **A button stands in a row with a number**, `<li value="7">` | The event's ID was the row's, not the button's |
| **Another script puts a button there anew**, as HTMX does | The new one did nothing |
| **Chrome prepares a page** before somebody opens it, because the website asks for that with speculation rules | The page started at once, and told the server that somebody sees it |
| **Turbo shows its copy of a page** after Back | Its buttons did nothing |
| **An element isn't there**, such as a button that only some visitors get | The page stopped when it started. Now its action can say that it's `Optional` |
| **Turbo opens a page again** without loading it | Its code didn't start again. After four seconds, the page said so |

Nobody was told about the first seven. [WEB-011](../WEB-011-pages-in-one-document) asks more about Turbo and HTMX.

### What is missing

| Cause | What fails because of it |
|---|---|
| **An event says too little** | Where somebody clicked. What is in a file. Text written in the page. How wide the window is. The address. Whether a section is open. Whether Ctrl was pressed |
| **Page code can't say no** to what the browser does by itself | A menu for the right button. Dropping a card. A question before unsaved text is lost. A link that the page answers itself |
| **Nothing for it** in package `web` | Changing the address, so Back leaves the page, and TodoMVC's filter isn't in it. Opening another page, such as the order after buying. A canvas. A request with a header, so nobody can sign in with a token. Cookies. Files in a form. News that the server sends by itself. HTML from the server. More rows at the end of a list. The clipboard. The visitor's time zone |
| **No numbers or chance** in the library | A price, today's date, a dice |
| **The page's code can't run there** | Opened from the disk. In a frame with `sandbox`. The page says so in both |
| **One thing at a time** | A long calculation stops everything else |
| **One page in one document** | Two parts of a page with code of their own, such as a shop and its cart. The page stops when it starts, and says so |

Whatever is missing can be added today with an adapter, which is JavaScript written by hand. The scenario with the
copied text shows it: one line of JavaScript, and it works. But that is what Go Web is meant to spare people.

### The browsers

| | Works | Fails | Refused | Its driver can't test |
|---|---|---|---|---|
| Chrome 159 | 49 | 26 | 3 | |
| Firefox 162 | 46 | 26 | 3 | 3: an address that Chrome fills in, how much memory a page uses, and a page that the browser prepares |
| Safari 27.2 | 44 | 25 | 3 | 6: an address that the browser fills in, a field that it fills in again after Back, a page from the disk, a clock that isn't UTC, how much memory a page uses, and a page that the browser prepares |

One scenario differs, and it isn't one that the prediction had named. In Chrome and Firefox, a chat can show its newest
message by moving the focus there and back. In Safari, the message stays below the edge. This is only a trick, because
package `web` has nothing that scrolls. A maker who tries it in Chrome alone won't notice.

Of the second round, two came out better than predicted: this chat, and a page that checks two fields and switches the
button off until they are right, so that the browser sends the form itself. What else looked different between the
browsers at first came from the drivers:

- Safari's driver doesn't let a page read a file that it chose, so the test chooses a copy of it in the page.
  In a frame, it counts from the corner of the window instead of the frame's. It keeps the last two pages in
  memory, so the test goes back three.
- GitHub's Macs with macOS 26 don't start Safari's driver, and `macos-15-intel` does.
- All of them wait until a page has loaded. A page that never ends needs the page load strategy `none`.

## What this doesn't show

- Phones: a finger, a screen keyboard, a page that the phone throws out of its memory.
- People. A keyboard for Japanese and a screen reader do more than this test can imitate.
- Older browsers. The platform's own checks also run in Chromium 86 and Firefox 79, from 2020.
- The other 23 patterns of the W3C. From reading them, two can't be made for the reasons above: a splitter
  that is moved with the mouse, and an endless feed.
- How often websites need each of these. The 78 things are there because they looked as if they might fail, so
  "49 of 78" says nothing about websites in general. The coverage page uses Chrome's own statistics for that.

## What follows

When the platform can do more, `go run . -update` writes the new results. To ask another copy of the
platform, one browser, or only some of the pages:

```sh
go run . -goweb DIR                # DIR has the folder platform
go run . -browser firefox
go run . -only "3 times 2.50"
```
