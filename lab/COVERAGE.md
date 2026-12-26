# What Go Web covers, and what it doesn't

The goal is full coverage: whatever Go code somebody writes and whatever a website does, a page made with
Go Web gets it right, or says clearly that it can't. This page asks where that isn't so. Every answer was
tried with the real thing on 25 December 2026 (the large app a day later), with commit
[097766d](https://github.com/gav4you/go-web/commit/097766d) of
[pull request 2](https://github.com/gav4you/go-web/pull/2), or with an earlier version of that day where the
page says "measured once".

- [In short](#in-short)
- [What to close first](#what-to-close-first), and [what has closed](#what-has-closed)
- [The questions, one by one](#the-questions-one-by-one)
- [How we looked](#how-we-looked)
- [What nobody has looked at](#what-nobody-has-looked-at)

## In short

- **Go code:** 223 of 1,054 of Go's own test programs are accepted, and all of these give the same answers as
  Go. The others are refused with a reason.
- **A large app** that runs as WebAssembly today: a page could use 257 of its 2,483 functions, and these are right.
- **Pages:** known test apps nearly all work. Of 78 small things that we suspected, 49 work, 26 fail and 3 are
  refused. The most important ones that fail are the address with the Back button, signing in with a token,
  prices and dates.
- **When something gets lost on the way,** the visitor hears about it within five seconds, in all 57 cases.
- **When somebody makes a mistake** in their page, they hear of it in 45 of 82 usual cases. Nobody tells 28, such as a
  misspelled event.
- **Next to other scripts** it mostly works, also next to old libraries that change the browser's own functions. On
  websites that put their pages into one document, as Turbo and HTMX do, three things can go wrong without a message.
- **People's browsers:** Chrome, Firefox and Safari agree in all but one of the things that we could test. It works in
  browsers from 2020 on. About 1 in 100 visitors has an older one, and is told.
- **Its own tests** notice 796 of 901 small mistakes in the part that calculates, and none of the others can make
  an answer wrong. The part that connects the code with the page hasn't been asked yet.

## What to close first

What is wrong without a message comes first, because the goal is 100% right. Then comes what most websites
need. The shares say on how many page loads Chrome saw a website use it
([Chrome's statistics](https://chromestatus.com/metrics/feature/popularity), 23 December 2026). They count
advertising and statistics scripts, too, so only their order means something. The gaps keep their numbers.

| | Gap | Why now | It's closed when |
|---|---|---|---|
| 11 | **Pages that other scripts put into one document**, as [Turbo](https://turbo.hotwired.dev) and [HTMX](https://htmx.org) do. Page code starts again for each page now. But what a page sends when somebody leaves it can go to the next page's address, so note 7 is stored as note 8. A page can open with old data, and what somebody typed is gone after Back. With HTMX, a page can stop. And two parts of one page can't both have code of their own | The first three are wrong without a message | All ways of [WEB-011](experiments/WEB-011-pages-in-one-document) are the same as without these scripts, and the last of its three scenarios in [WEB-002](experiments/WEB-002-ordinary-pages) works |
| 4 | **The address and Back.** Page code can't read or change the address, so a link can't lead to a filter, a search or page 2, and Back leaves the page | 96% read it, and 40% change it | Both scenarios work, and TodoMVC passes completely |
| 5 | **Every kind of request.** Loading, and sending JSON or a form, work now. Headers, DELETE, files and cookies don't, nor opening the page that the server names after saving | Without a header, nobody can sign in with a token. The [RealWorld app](https://docs.realworld.show/), a well-known example, needs 19 requests, and 7 are possible | All 19 are possible |
| 6 | **Time and numbers.** There is a clock now. Dates, the visitor's time zone, chance, and numbers with decimals are missing | A price, a date, a dice. `strconv.ParseFloat`, `time.Now` and `fmt.Sprintf` are among the seven functions that popular modules use most and page code can't. 37% ask for the visitor's time zone or way to write a date | Its four scenarios work |
| 7 | **More about each event:** where, which files, how wide the window is, how far it is scrolled, whether Ctrl was pressed. And a way to say no to what the browser does by itself | 73% ask how wide the window is, 71% where something is, and 58% how far it is scrolled. 58% can ask before somebody leaves | Its 10 scenarios work |
| 8 | **Interfaces**, with type switches and own error types, then generic code and more of the standard library | They open the most Go code. Of 100 functions in popular modules, page code could use 6 now, 12 with interfaces, and 33 with generic code, `regexp`, `fmt` and all of `strings` and `strconv`. In a large app, they bring it from 34 to 67 of 100, counting only a function's own code. There, `sync.OnceValue` in start-up code has to work, too, because it stops half of the app | [WEB-004](experiments/WEB-004-ordinary-go) and [WEB-012](experiments/WEB-012-large-app) again, with nothing wrong |
| 16 | **Answers in the middle of a function.** Page code can only ask the browser for something, and an answer comes with a later event. So it can't put a menu next to a button, see that it doesn't fit, and move it before anybody sees it | A large app needs it for menus, dialogs, dragging, writing and drawing: 27 of its 86 kinds of requests give an answer at once. It changes the design, so it should be decided before gaps 7 and 10 are built | A function can go on with the place and the size of an element, a test with ordinary Go can give the same answer, and the [first small part of the app](experiments/WEB-012-large-app) works |
| 14 | **Mistakes that nobody tells.** An event called `clik`, a key called `Esc`, a time limit in seconds, `SetText` for a field, `Form` with the id of a button: the page does nothing, and says nothing to its maker. And page code can't print anything | Whoever starts makes them first, and `goweb build` or the page could know most of them | [WEB-009](experiments/WEB-009-usual-mistakes): nobody tells only what no program can know |
| 10 | **Drawing and long work:** a canvas, and calculations that don't stop the page | 37% draw on a canvas, 21% use a worker | Both scenarios work |
| 17 | **Pages that belong together.** Pages don't share code: two that use the same 200 functions each bring all of them. And a mistake in one part of a page stops all of it | An app with many pages has most of its code in common, and a mistake in a menu shouldn't take away what somebody is writing | The second page of an app downloads only what the first one didn't have, and one part can stop alone |
| 18 | **What an app does with elements, files and text:** put an element in the middle, move it or take it out, read a part of a file, make a picture smaller, send it with progress, and write bold text, lists and pictures with any keyboard | The [large app](experiments/WEB-012-large-app) does all of it. Gaps 5, 7 and 13 have the simple cases | Each has a scenario in WEB-002, and works |
| 13 | **Smaller things that pages do:** HTML from the server, news that the server sends by itself, more rows at the end of a list, scrolling to something, the clipboard, a picture or another file that isn't text in `//go:embed` | 56% notice when something is scrolled into view, and 11% keep a connection open for news | Their scenarios work |

Gap 11 decides whether Go Web is right. The others decide who can use it, and for what. Every new ability can bring
new mistakes, so each needs its comparison with Go, or with a page made by hand, before it counts as closed.

Of the 29 scenarios of WEB-002 that fail or are refused, 27 belong to one of these gaps. The other two stay as they
are: browsers don't run such code from the disk, or in a frame with `sandbox`, and the page says so.

### What has closed

In the morning, this list began with gaps 1, 2, 3 and 9. These and two more have closed on the same day, on the way to
`main` with pull request 2:

| | Gap | How we know |
|---|---|---|
| 1 | **Mistakes in what it already has.** They were wrong, and nobody was told: loops in old modules, embedded files, a text of more than 64 KB that was never saved, a shortcut that took its letter out of every text field, and more | [WEB-002](experiments/WEB-002-ordinary-pages), [WEB-004](experiments/WEB-004-ordinary-go) and its own tests have a case for each of them. Only Turbo's copy is left, now gap 11 |
| 2 | **Silence.** A page did nothing and said nothing if its code didn't arrive, if it was opened from the disk, or if the browser was too old. And nothing led from a visitor's mistake to its line in Go | [WEB-003](experiments/WEB-003-missing-code): 57 cases in three browsers, and three about what the maker hears |
| 3 | **A command for any website.** It built only its own demo | WEB-003, WEB-005 and WEB-006 build their websites with it. Whether a stranger can is Q-04 |
| 12 | **Servers that only trust scripts with a nonce.** A page never worked there, because the tags that Go Web writes had none | [WEB-003](experiments/WEB-003-missing-code): four cases with a nonce |
| 15 | **Libraries that change the browser's own functions.** Next to [Prototype](http://prototypejs.org), no form worked. Next to Prototype and older versions of [MooTools](https://mootools.net), a new list from `make` held `undefined` instead of zeros. Nobody was told. About 7 of 1,000 websites have one of the two ([W3Techs](https://w3techs.com/technologies/overview/javascript_library), September 2026) | [WEB-010](experiments/WEB-010-old-libraries): next to eleven libraries, nothing goes wrong |
| 9 | **Modules that ask for an older Go.** They were refused, because loops had another meaning before Go 1.22 | [WEB-004](experiments/WEB-004-ordinary-go): 268 programs in a module for Go 1.21 give the same results as in Go |

## The questions, one by one

**Yes** means that it was tried and works. **No** means that it was tried and fails, or is refused.

### The Go that people write

| Question | | What we know |
|---|---|---|
| Does accepted code always give the same answer as Go? | **Yes**, as far as we know | [WEB-004](experiments/WEB-004-ordinary-go): 223 of Go's own tests, 20 with several packages and 268 programs in a module for an older Go. The random pages of [WEB-001](experiments/WEB-001-random-pages) go on looking, because they find what is rarely wrong |
| Is everything else refused with a reason? | **Yes** | All 829 of Go's own tests that it refuses get a reason. Of 11,592 functions, none makes the translator fail. [WEB-004](experiments/WEB-004-ordinary-go) |
| How much of the language works? | Half | 51 of 96 features. Missing are interfaces, generic code, `defer`, goroutines, pointers to numbers and texts, and others. [WEB-004](experiments/WEB-004-ordinary-go) |
| How much of the standard library? | Little | 21 of the 150 most used functions. [WEB-004](experiments/WEB-004-ordinary-go) |
| A large app? | A little | 257 of its 2,483 functions, and 842 if only their own code counts. Called 6,168 times, they gave nothing wrong. [WEB-012](experiments/WEB-012-large-app) |
| Other people's modules? | Hardly | 285 of 6,222 functions of 64 popular modules. [WEB-004](experiments/WEB-004-ordinary-go) |
| Texts from files, with `//go:embed`? | **Yes** | The same as in Go, also with Windows line ends, a byte order mark, signs of every language and 1 MB. A file that isn't text is refused, and the message says so. Measured once |
| Large tables and long texts? | **Yes** | Measured once: a table with 30,000 rows in the code builds in 0.2 seconds. With 100,000 letters or items, everything that we tried took time in proportion to the length. JSON with 100,000 items takes 0.6 seconds to write or read, and in Go less than 0.1 |

### Making and publishing a website

| Question | | What we know |
|---|---|---|
| Can somebody build a website of their own? | **Yes** | `goweb build` made the websites of three experiments here. Whether a stranger can do it with the guide is Q-04 |
| Does a page stay small in a large website? | **Yes** | The same page is the same file in a website with 10 and with 1,000 pages. All 1,000 are built in 8 seconds. [WEB-006](experiments/WEB-006-large-websites) |
| Can its maker find a mistake that a visitor had? | **Yes** | The server hears of it, with the line in Go, if the page names an address for that. So do programs that collect errors. Not when the page's code never comes and the connection stays open. [WEB-003](experiments/WEB-003-missing-code) |
| Does its maker hear of their own mistakes? | Mostly | Of 82 usual ones, 45 are told, and 4 with words that don't help. Nobody tells 28. [WEB-009](experiments/WEB-009-usual-mistakes) |
| Is a new release safe for people who have the old page open? | **Yes** | A new release while somebody fills in its form: [WEB-002](experiments/WEB-002-ordinary-pages), and its own checks |
| Does it work on somebody else's server, such as GitHub Pages? | Unknown | Q-06 |
| With a server's strict rules (`Content-Security-Policy`)? | **Yes** | With the rules that the guide names, with Trusted Types, and with a nonce. [WEB-003](experiments/WEB-003-missing-code) |

### What a page does

| Question | | What we know |
|---|---|---|
| Can it be a list, a form, a dialog, a menu, a spreadsheet? | **Yes** | Six known test apps pass 39 of 41 checks. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Does it get a form as the browser sends it? | **Yes** | 400 random forms in every browser, except for files. [WEB-005](experiments/WEB-005-random-forms) |
| Can it be a website with addresses, search results and Back? | **No** | [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can people sign in, send and delete? | Partly | It can send JSON and forms, and visitors who are signed in with a cookie stay so. No other headers, no DELETE, no files. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can it show prices, dates, times? | **No** | It knows what time it is, in seconds since 1970. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can it show 1,000 or 10,000 rows? | **Yes** | Measured once: 1,000 rows are there after 55 ms and 10,000 after 554, and made by hand after 49 and 396. A row in the middle can only be hidden, not taken out |
| Can people drag, draw, choose files, write bold text? | **No** | [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can other scripts work on the same page? | **Yes** | HTMX, web components and scripts that bring or replace elements. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can Turbo or HTMX open the next page, in the same document? | Mostly | Of 24 ways through a small shop, 20 are the same as when the browser loads each page with Turbo, and 17 with HTMX. Of the others, some are wrong without a message. [WEB-011](experiments/WEB-011-pages-in-one-document) |
| And libraries that change the browser's own functions? | **Yes** | Next to jQuery, core-js, zone.js, Sentry, Prototype, MooTools and three others, nothing goes wrong. [WEB-010](experiments/WEB-010-old-libraries) |
| Is its text there for search engines, and for people whose browser runs no code? | **Yes** | The demo's pages have all of their text and links in the HTML, and say what needs JavaScript |
| Sound, film, captions, 3D? | **Yes** | Its own checks. How it does in 4K and 8K is Q-09 |

### The people who use it

| Question | | What we know |
|---|---|---|
| With only a keyboard? | **Yes** | Tabs, menus, dialogs, lists and shortcuts work. [WEB-002](experiments/WEB-002-ordinary-pages) |
| With a screen reader? | Unknown | The checker axe-core 4.14.1 finds no problem on the demo's pages. No person has tried: Q-17 |
| In Japanese, Chinese or Korean? | **Yes** | The Enter that ends a word sends nothing, and correcting a field doesn't disturb the word. That was imitated, and no person has tried: Q-17. [WEB-002](experiments/WEB-002-ordinary-pages) |
| From right to left? | **Yes** | Its demo has Hebrew, and its own checks use it |
| With a page that the browser translated? | **Yes** | [WEB-002](experiments/WEB-002-ordinary-pages) |
| When Chrome fills in name and address? | **Yes** | [WEB-002](experiments/WEB-002-ordinary-pages) |

### Browsers and devices

| Question | | What we know |
|---|---|---|
| In today's Chrome, Firefox and Safari? | **Yes** | WEB-002, WEB-003 and WEB-005 found one difference between them: moving the focus to an element and back scrolls to it in Chrome and Firefox, and not in Safari. How often its own checks fail is Q-02 |
| In older browsers? | From 2020 on | Its own checks run in Chromium 86 and Firefox 79 with every change. caniuse knows the browsers of 97.5 of 100 visitors, and 96.5 have one that is new enough. The others are told |
| On phones, with a real graphics card, on a new Mac? | Unknown | [Q-07 and Q-08](QUESTIONS.md#next) |

### When something goes wrong

| Question | | What we know |
|---|---|---|
| The connection breaks, data is damaged, the storage is full, a new release comes? | **Yes** | Its own checks. No work is lost |
| The page's code or data doesn't arrive? | **Yes** | The visitor hears about it within five seconds, in all 57 cases, and it works when they try again. [WEB-003](experiments/WEB-003-missing-code) |
| Somebody clicks, types or sends a form before the code is there? | **Yes** | Nothing is lost. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Page code has a mistake? | **Yes** | The page stops and tells the visitor, and programs that collect errors. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Somebody leaves and comes back, opens two tabs, uses it for hours? | **Yes** | 100,000 clicks don't lose memory, and a stopwatch is right after its tab was hidden. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Another script takes the page away and puts it back? | Mostly | The page is loaded again, because a copy has no variables. What somebody typed is gone then. [WEB-002](experiments/WEB-002-ordinary-pages), [WEB-011](experiments/WEB-011-pages-in-one-document) |
| Texts from strangers try to run code? | **Yes** | None of 16 runs. A link that starts with `javascript:` leads nowhere, as with Go's own `html/template`. [WEB-002](experiments/WEB-002-ordinary-pages) |

### Its own tests

| Question | | What we know |
|---|---|---|
| Would they notice a mistake? | Mostly | In the part that calculates, they notice 796 of 901 small mistakes that a program put in, and none of the others can make an answer wrong. [EXP-055](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes) again, with [d8710c3](https://github.com/gav4you/go-web/commit/d8710c3). For the part that connects the code with the page, [WEB-008](experiments/WEB-008-deliberate-mistakes) tries 672 more |
| Do they ask about more than the demo? | **Yes** | WEB-002 to WEB-006 and WEB-009 to WEB-011 run whenever the platform changes, and fail if anything does less than before |
| How often do they fail? | Unknown | Q-02 |

## How we looked

Tests that we make up ourselves show what we thought of. So the lists come from people who have never heard
of Go Web:

| For | The list |
|---|---|
| The language | The chapters of [Go's specification](https://go.dev/ref/spec), and the 1,082 programs with which Go tests itself |
| The library and modules | 64 popular modules, and the 150 standard functions that most of them call |
| Pages | [7GUIs](https://7guis.github.io/7guis/), [TodoMVC](https://todomvc.com/), the [W3C's 30 patterns](https://www.w3.org/WAI/ARIA/apg/patterns/), the [RealWorld app](https://docs.realworld.show/), and Chrome's statistics about what websites use |
| An app | A large one with forms, menus, a text editor and a canvas, which runs as Go's own WebAssembly today. It is private |
| Browsers | The shares of [caniuse](https://caniuse.com/) |
| The tests | Small mistakes that a program puts in, one at a time |

## What nobody has looked at

- **People**: with a screen reader, with a finger, with a Japanese keyboard: Q-07, Q-17.
- **Strangers who write page code**, and whether its messages help them: Q-04.
- **The examples in Go's documentation**, which people copy first: Q-26.
- **Everything around a page**: pages behind a company's proxy that changes them, extensions that change them,
  printing, and pages inside of apps: Q-27.
- **Safari and Firefox with random pages**: Q-24.
