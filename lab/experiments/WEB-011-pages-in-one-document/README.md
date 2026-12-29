# WEB-011 Does a website behave the same when another script puts its pages into one document?

| | |
|---|---|
| **Question** | With [Turbo](https://turbo.hotwired.dev) or [HTMX](https://htmx.org), the browser doesn't load the next page. They fetch it, and put it into the document that is there. Does a visitor see, keep and send the same as when the browser loads every page? |
| **Answer** | Yes, since [d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf), but for one thing that HTMX does by itself: after Back, what somebody typed is gone. In a small shop, all 49 ways are the same with Turbo, and 45 with HTMX. With the version before, five more things went wrong, and nobody was told of three of them |
| **Evidence** | Level 2: 24 ways that we chose and 25 random ones, with the real Turbo 8.0.23 and HTMX 2.0.11, in Chrome 159 and Firefox 162 on Linux. In Safari 27.2 on a Mac, only the 24 that we chose |
| **Decision** | Nothing to repair any more. The guide names what HTMX forgets. This runs whenever the platform changes, so that it stays so |
| **Repeat it** | `go run .` on Linux, every week, and in Safari on GitHub |
| **Date** | 29 December 2026 |
| **Next** | Q-14 |

Turbo comes with Ruby on Rails, and HTMX is popular with people who write servers in Go. Both make a website faster by
keeping the document: its scripts, variables, timers and listeners stay, and only the elements change. For page code
that is another world. Nothing starts by itself, and nothing ends by itself. Since
[097766d](https://github.com/gav4you/go-web/commit/097766d), Go Web starts a page's code again for each page that such
a script puts there, and tells the page before that it is gone. The guide says that this is "as if the browser had
opened the page". This asks whether that is so.

[ordinary.yml](../../../.github/workflows/ordinary.yml) repeats this whenever the platform changes, and it fails if
less is the same than before.

## Prediction

Written on 25 December 2026 at 16:09 UTC, after reading `start.js`, `web.js` and `first.js` of 097766d, and before
the first run:

| Prediction | What came out |
|---|---|
| A visitor who waits for each page sees the same at every step | Not with HTMX in Chrome. Back stops the page if the first one had no Go code |
| Two pages share what they save. Whoever comes back to a page whose code was there first gets what was saved before the last page | Only with Turbo, and only for an address that Turbo has no copy of |
| With HTMX, whoever goes on before the code has arrived gets a page that stops, because the late code takes the new page for its own | Yes |
| Each page that somebody opens leaves its variables in the memory | Yes, 5 kB for each page of this shop |
| What somebody typed is gone after Back, while the browser keeps it | Yes |

Nobody had predicted that a page sends its work to the wrong address.

## Test

[The shop](_site) has seven pages. In one page people choose things, and the next one has them in a basket, which they
can empty. A page stores notes a moment after the last letter, or when somebody leaves. One searches with the server's
help, one tells the server every tenth of a second that it is open, and one loads more code when somebody asks. The
last one has no Go code. The server refuses what the pages of other websites send, with
[Go's own protection](https://pkg.go.dev/net/http#CrossOriginProtection), and the test asks first whether it does. So
all that these pages send has to get through it. The server sends each page in five ways:

| | How one page follows the other |
|---|---|
| Browser | The browser loads each page. That is what has to come out |
| Turbo | Turbo does it, as the guide says |
| HTMX, head | HTMX does it, with its extension for what stands in the head |
| HTMX, body | HTMX does it, and what `Head` returns stands in the body |
| HTMX, part | HTMX takes only the main part of the next page |

[24 visitors](ways.mjs) take ways that we chose: through every page and all the way back, away before a note is
stored, on to the next page before the code of the last one has arrived. 25 more take random ones, which are the same
in every run. After most steps the test looks at the page, what stands in its fields, what the browser has stored, and
what has arrived at the server. The first look that differs from the browser's own way ends the way, and counts:

- **told**: the page says that it stopped
- **SILENT**: nobody hears of it

**The case that has to come out worse** is a website that forgets what the guide asks for with HTMX. Then the page has
to say that a part of it is missing. If it doesn't, the test notices nothing, and stops.

What somebody types on the page without Go code doesn't count, because Turbo and HTMX forget that in their own ways.
Pages start again after Back. The browser's memory for whole pages is switched off, because it would hide most of this.

It needs Go 1.26 or newer, Node.js 24, Chrome or Firefox, and the network, and takes six minutes for both. Firefox
needs [geckodriver](https://github.com/mozilla/geckodriver/releases). In Safari, it takes seven minutes for the 24 ways
alone, because Safari's driver opens one page at a time.

## Result

With [6d62660](https://github.com/gav4you/go-web/commit/6d62660), in Chrome, Firefox and Safari. The random ways ran
in the first two:

| | 24 ways | 25 random ways |
|---|---|---|
| Turbo | All are the same | All are the same |
| HTMX, each of its three ways | 23 are the same, 1 SILENT | 22 are the same, 3 SILENT |

[chrome.txt](chrome.txt), [firefox.txt](firefox.txt) and [safari.txt](safari.txt) name them, with the steps that lead
there. Things in the basket, forms, notes, answers that come late, a clock that has to end, code that comes when it is
needed, and a page that is used before its code is there: all of it works as when the browser loads each page.

Ten runs on GitHub's Linux computers gave the same in Chrome each time, and in Firefox eight times. Two times, and once
in Safari, one more way was named. The mistake was the test's: the computer took so long to type a word, or to leave
after it, that the page had stored its first letter by then, or all of it. That doesn't count any more. A note that is
stored twice does.

**The four ways that differ with HTMX have one cause.** Somebody types in the search field, goes on, and comes back.
HTMX then shows its own copy of the page, and that has no text in its fields. It is the same on a page without Go
code, and the guide says so.

### What went wrong before

With [097766d](https://github.com/gav4you/go-web/commit/097766d), 20 of the 24 ways were the same with Turbo. With HTMX
it was 17 in Chrome and 20 in Firefox. There were five causes:

| | What happened | With | Was anybody told? | Since d62ddaf |
|---|---|---|---|---|
| 1 | **A page sent its work to the next page's address.** Turbo and HTMX change the address before page code hears that its page is gone. `b.Post("saved", "save", …)` means the address next to the page. So a note of `/notes/7/` that was stored when somebody left for `/notes/8/` arrived at `/notes/8/save` | Both | **Nobody** | An address belongs to the page that names it, until that page has ended |
| 2 | **A page opened with old data.** Somebody took a thing out of the basket and opened the shop, and the shop still counted it. When the code of the shop was there before the basket's, it opened before the basket had stored its change | Turbo | **Nobody** | The page before ends first |
| 3 | **What somebody typed was gone after Back.** Both show a copy of the page then, and Go Web loads the page again, because the copy has no variables. The browser keeps the text when it goes back by itself, and Turbo's copy still has it | Both | **Nobody** | What stands in the copy's fields comes back. HTMX's copy has nothing there |
| 4 | **Back stopped the page** when the first page of the visit had no Go code. Chrome calls listeners at the window in the order in which they came, so Go Web heard after HTMX that somebody goes back | HTMX in Chrome | The page said that it stopped | It waits a moment before it decides |
| 5 | **The next page stopped** when somebody went on before the last page's code was there. The late code found one page, the next one, and took it for its own | HTMX | The page said that it stopped | Late code looks whether the page is its own |

With `hx-boost`, HTMX sends all forms, also one that page code handles. The form needs `hx-boost="false"`, and the
guide says so.

## What this doesn't show

- Other scripts that do the same, such as Unpoly, Swup and Barba, and Turbo's frames.
- The same website over a slow network. Here everything is on one computer, and only the ways that ask for it wait.
- Whether the ways are those that people take. They were made to find what goes wrong, so nobody can read from this how
  often it happens.

## What follows

This fails when less is the same than in [chrome.txt](chrome.txt), [firefox.txt](firefox.txt) or
[safari.txt](safari.txt), or when the visitor hears of less. When it's more, `go run . -update` writes the new results.

To look for a new cause, let it take other random ways, or ask what is different on one:

```sh
go run . -seed 1000 -random 100
go run . -browser chrome -only "random way 7"
go run . -goweb DIR            # DIR has the folder platform
```
