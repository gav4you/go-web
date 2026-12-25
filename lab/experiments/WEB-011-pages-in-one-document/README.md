# WEB-011 Does a website behave the same when another script puts its pages into one document?

| | |
|---|---|
| **Question** | With [Turbo](https://turbo.hotwired.dev) or [HTMX](https://htmx.org), the browser doesn't load the next page. They fetch it, and put it into the document that is there. Does a visitor see, keep and send the same as when the browser loads every page? |
| **Answer** | Not always. In a small shop, 20 of 24 ways are the same with Turbo, and with HTMX 17 in Chrome and 20 in Firefox. Five causes explain the others. Three of them are wrong without a message: a page can send its work to the address of the next page, open with old data, and forget what somebody typed |
| **Evidence** | Level 2: 24 ways that we chose and 25 random ones, with the real Turbo 8.0.23 and HTMX 2.0.11, in Chrome 159 and Firefox 162 on Linux |
| **Decision** | This stays gap 11 of the [coverage page](../../COVERAGE.md#what-to-close-first) until all ways are the same. Until then, page code on such a website uses whole addresses |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 25 December 2026 |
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
last one has no Go code. The server sends each page in five ways:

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

It needs Go 1.26 or newer, Node.js 24, Chrome or Firefox, and the network, and takes four minutes for both. Firefox
needs [geckodriver](https://github.com/mozilla/geckodriver/releases).

## Result

| | 24 ways, Chrome | 24 ways, Firefox | 25 random ways, Chrome | 25 random ways, Firefox |
|---|---|---|---|---|
| Turbo | 20 are the same, 4 SILENT | 20 are the same, 4 SILENT | 17 are the same, 8 SILENT | 17 are the same, 8 SILENT |
| HTMX, each of its three ways | 17 are the same, 6 told, 1 SILENT | 20 are the same, 2 told, 2 SILENT | 3 are the same, 18 told, 4 SILENT | 8 are the same, 13 told, 4 SILENT |

[chrome.txt](chrome.txt) and [firefox.txt](firefox.txt) name them, with the steps that lead there. Most of what people
do works: things in the basket, forms, answers that come late, a clock that has to end, code that comes when it is
needed, and a page that is used before its code is there.

### Why the others differ

| | What happens | With | Is anybody told? |
|---|---|---|---|
| 1 | **A page sends its work to the next page's address.** Turbo and HTMX change the address before page code hears that its page is gone. `b.Post("saved", "save", …)` means the address next to the page. So a note of `/notes/7/` that is stored when somebody leaves for `/notes/8/` arrives at `/notes/8/save`. With Turbo, a timer can do the same while the next page is still on its way | Both | **Nobody** |
| 2 | **A page opens with old data.** Somebody takes a thing out of the basket and opens the shop, and the shop still counts it. When the code of the shop was there before the basket's, it hears of the new page first, and opens it before the basket has stored its change | Turbo | **Nobody** |
| 3 | **What somebody typed is gone after Back.** Both show a copy of the page then, and Go Web loads the page again, because the copy has no variables. The browser keeps the text when it goes back by itself, and Turbo's copy still has it | Both. HTMX loses it by itself, too | **Nobody** |
| 4 | **Back stops the page** when the first page of the visit had no Go code. `first.js` has to know that somebody goes back, before HTMX puts its copy there. In Chrome it hears of it after HTMX, because Chrome calls listeners at the window in the order in which they came | HTMX in Chrome | The page says that it stopped |
| 5 | **The next page stops** when somebody goes on before the last page's code was there. The late code finds one page, the next one, and takes it for its own | HTMX | The page says that it stopped |

All of the random ways that differ have one of these five causes.

Two more things that we saw on the way:

- Each page leaves its variables behind, because its listeners at the window stay. That is 5 kB for each page of this
  shop, and 12 kB for each when every third page holds a text of 20,000 letters (measured once, with Turbo).
- With `hx-boost`, HTMX sends all forms, also one that page code handles. The form needs `hx-boost="false"`.

## What this doesn't show

- Safari.
- Other scripts that do the same, such as Unpoly, Swup and Barba, and Turbo's frames.
- The same website over a slow network. Here everything is on one computer, and only the ways that ask for it wait.
- Whether the ways are those that people take. They were made to find what goes wrong, so nobody can read from this how
  often it happens.

## What follows

This fails when less is the same than in [chrome.txt](chrome.txt) or [firefox.txt](firefox.txt), or when the visitor
hears of less. When it's more, `go run . -update` writes the new results.

To look for a new cause, let it take other random ways, or ask what is different on one:

```sh
go run . -seed 1000 -random 100
go run . -browser chrome -only "random way 7"
go run . -goweb DIR            # DIR has the folder platform
```
