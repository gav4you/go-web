# What Go Web covers, and what it doesn't

The goal is full coverage: whatever Go code somebody writes and whatever a website does, a page made with
Go Web gets it right, or says clearly that it can't. This page asks where that isn't so. Every answer was
tried with the real thing on 29 December 2026, with commit
[d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf) of
[pull request 2](https://github.com/gav4you/go-web/pull/2), or with a version of 25 December where the
page says "measured once".

- [In short](#in-short)
- [What to close first](#what-to-close-first), and [what has closed](#what-has-closed)
- [The questions, one by one](#the-questions-one-by-one)
- [How we looked](#how-we-looked)
- [What nobody has looked at](#what-nobody-has-looked-at)

## In short

- **Go code:** 223 of 1,054 of Go's own test programs are accepted, and all of these give the same answers as
  Go. The others are refused with a reason. But random programs found six rare kinds of code that still give
  another answer, and nobody is told. None of the 930 examples that people copy first works as it stands, because
  page code has no `fmt.Println`.
- **Pages:** known test apps nearly all work. Of 78 small things that we suspected, 49 work, 26 fail and 3 are
  refused. The most important ones that fail are the address with the Back button, signing in with a token,
  prices and dates.
- **When something gets lost on the way,** the visitor hears about it within five seconds, in all 57 cases.
- **When somebody makes a mistake** in their page, they hear of it in 74 of 82 usual cases. 5 more make no difference,
  and nobody tells the last 2.
- **Next to other scripts** it works, also next to old libraries that change the browser's own functions, and on
  websites that put their pages into one document, as Turbo and HTMX do.
- **When other programs change a page,** such as extensions or a host, it works, or the visitor is told. In one case
  nobody is: gap 20.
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
| 19 | **Rare wrong answers.** Six kinds of code give another answer than Go: JSON that goes into a list that contains itself, in two ways; a value next to a call that changes it through a pointer to another struct type, or to one without a name; and a method that somebody takes from its type, such as `T.sum(t)`, when it belongs to a struct inside of `T`, or gets a pointer | They are silent, but for one that stops the page. Hardly anybody writes such code, but the goal is 100% right. Repairs are on the way | The random programs of [WEB-001](experiments/WEB-001-random-pages), and those that write every form of a line, find nothing wrong any more |
| 20 | **A form that is sent early, when another program has changed the address of the scripts.** Some services give out a website's files from computers of their own, and write that into its pages. Then nothing keeps a form that somebody sends before the page's code is there. The page loads again, and the text is gone | It's silent, and it's a small repair: one comparison in `first.js` | No way is silent any more in [WEB-013](experiments/WEB-013-other-programs) |
| 4 | **The address and Back.** Page code can't read or change the address, so a link can't lead to a filter, a search or page 2, and Back leaves the page | 96% read it, and 40% change it | Both scenarios work, and TodoMVC passes completely |
| 5 | **Every kind of request.** Loading, and sending JSON or a form, work now. Headers, DELETE, files and cookies don't, nor opening the page that the server names after saving | Without a header, nobody can sign in with a token. The [RealWorld app](https://docs.realworld.show/), a well-known example, needs 19 requests, and 7 are possible | All 19 are possible |
| 6 | **Time and numbers.** There is a clock now. Dates, the visitor's time zone, chance, and numbers with decimals are missing | A price, a date, a dice. `strconv.ParseFloat`, `time.Now` and `fmt.Sprintf` are among the seven functions that popular modules use most and page code can't. 37% ask for the visitor's time zone or way to write a date | Its four scenarios work |
| 7 | **More about each event:** where, which files, how wide the window is, how far it is scrolled, whether Ctrl was pressed. And a way to say no to what the browser does by itself | 73% ask how wide the window is, 71% where something is, and 58% how far it is scrolled. 58% can ask before somebody leaves | Its 10 scenarios work |
| 21 | **What people copy first.** None of 930 examples from the documentation of Go's packages, A Tour of Go and Go by Example works as it stands, not even "Hello, World", because all of them print with `fmt` | It decides the first minutes with Go Web. With `println` instead, as the message says, 35 work. With `fmt.Print`, `Println` and `Printf` for the browser's console, it would be 81, and 42 of the Tour's 79. After that, more of `strings`, `strconv`, `bytes`, `slices` and `sort` helps most | The first chapter of the Tour works as it stands in [WEB-004](experiments/WEB-004-ordinary-go) |
| 8 | **Interfaces**, with type switches and own error types, then generic code and more of the standard library | They open the most Go code. Of 100 functions in popular modules, page code could use 6 now, 12 with interfaces, and 33 with generic code, `regexp`, `fmt` and all of `strings` and `strconv` | [WEB-004](experiments/WEB-004-ordinary-go) again, with nothing wrong |
| 11 | **Two parts of one page that both have code of their own**, such as a shop and its basket from different packages. One document can have one page of Go code at a time. With two, the page stops when it starts, and says so | [HTMX](https://htmx.org) and web components put such parts together | The scenario with two parts in [WEB-002](experiments/WEB-002-ordinary-pages) works |
| 10 | **Drawing and long work:** a canvas, and calculations that don't stop the page | 37% draw on a canvas, 21% use a worker | Both scenarios work |
| 13 | **Smaller things that pages do:** HTML from the server, news that the server sends by itself, more rows at the end of a list, scrolling to something, the clipboard, a picture or another file that isn't text in `//go:embed` | 56% notice when something is scrolled into view, and 11% keep a connection open for news | Their scenarios work |

Gaps 19 and 20 are mistakes in what Go Web already has. The others decide who can use it, and for what. Every new
ability can bring new mistakes, so each needs its comparison with Go, or with a page made by hand, before it counts as
closed.

Of the 29 scenarios of WEB-002 that fail or are refused, 27 belong to one of these gaps. The other two stay as they
are: browsers don't run such code from the disk, or in a frame with `sandbox`, and the page says so.

### What has closed

On the morning of 25 December, this list began with gaps 1, 2, 3 and 9. These and three more have closed since, on the
way to `main` with pull request 2, and so has most of gap 11:

| | Gap | How we know |
|---|---|---|
| 1 | **Mistakes in what it already has.** They were wrong, and nobody was told: loops in old modules, embedded files, a text of more than 64 KB that was never saved, a shortcut that took its letter out of every text field, and more | [WEB-002](experiments/WEB-002-ordinary-pages), [WEB-004](experiments/WEB-004-ordinary-go) and its own tests have a case for each of them |
| 2 | **Silence.** A page did nothing and said nothing if its code didn't arrive, if it was opened from the disk, or if the browser was too old. And nothing led from a visitor's mistake to its line in Go | [WEB-003](experiments/WEB-003-missing-code): 57 cases in three browsers, and three about what the maker hears |
| 3 | **A command for any website.** It built only its own demo | WEB-003, WEB-005 and WEB-006 build their websites with it. Whether a stranger can is Q-04 |
| 12 | **Servers that only trust scripts with a nonce.** A page never worked there, because the tags that Go Web writes had none | [WEB-003](experiments/WEB-003-missing-code): four cases with a nonce |
| 11 | **Pages that other scripts put into one document**, as [Turbo](https://turbo.hotwired.dev) and [HTMX](https://htmx.org) do. Page code didn't start again. Later it did, but what a page sent when somebody left it could go to the next page's address, so note 7 was stored as note 8. A page could open with old data, and what somebody had typed was gone after Back. Nobody was told | [WEB-011](experiments/WEB-011-pages-in-one-document): 49 ways through a small shop are the same as without these scripts, but for one thing that HTMX does by itself. What is left has the same number above |
| 14 | **Mistakes that nobody tells.** An event called `clik`, a key called `Esc`, a time limit in seconds, `SetText` for a field, `Form` with the id of a button: the page did nothing, and said nothing to its maker. And page code couldn't print anything | [WEB-009](experiments/WEB-009-usual-mistakes): of 28 such mistakes, 2 are left. In both, nothing of Go Web is in the page, so nothing of it can speak. The guide names that |
| 15 | **Libraries that change the browser's own functions.** Next to [Prototype](http://prototypejs.org), no form worked. Next to Prototype and older versions of [MooTools](https://mootools.net), a new list from `make` held `undefined` instead of zeros. Nobody was told. About 7 of 1,000 websites have one of the two ([W3Techs](https://w3techs.com/technologies/overview/javascript_library), September 2026) | [WEB-010](experiments/WEB-010-old-libraries): next to eleven libraries, nothing goes wrong |
| 9 | **Modules that ask for an older Go.** They were refused, because loops had another meaning before Go 1.22 | [WEB-004](experiments/WEB-004-ordinary-go): 269 programs in a module for Go 1.21 give the same results as in Go |

## The questions, one by one

**Yes** means that it was tried and works. **No** means that it was tried and fails, or is refused.

### The Go that people write

| Question | | What we know |
|---|---|---|
| Does accepted code always give the same answer as Go? | Nearly always | Yes for all 223 of Go's own tests that it accepts, 22 with several packages and 269 programs in a module for an older Go: [WEB-004](experiments/WEB-004-ordinary-go). But six rare kinds of code give another answer. They are gap 19. Random programs such as those of [WEB-001](experiments/WEB-001-random-pages) found them, and we tried each of them once more |
| Is everything else refused with a reason? | **Yes** | All 829 of Go's own tests that it refuses get a reason. Of 11,592 functions, none makes the translator fail. [WEB-004](experiments/WEB-004-ordinary-go) |
| How much of the language works? | Half | 52 of 97 features. Missing are interfaces, generic code, `defer`, goroutines, pointers to numbers and texts, and others. [WEB-004](experiments/WEB-004-ordinary-go) |
| How much of the standard library? | Little | 21 of the 150 most used functions. [WEB-004](experiments/WEB-004-ordinary-go) |
| The examples that people copy first? | Not as they stand | None of 930, because they print with `fmt`: gap 21. When the page shows the results itself, 81 work, and give the same as Go. [WEB-004](experiments/WEB-004-ordinary-go) |
| Other people's modules? | Hardly | 285 of 6,222 functions of 64 popular modules. [WEB-004](experiments/WEB-004-ordinary-go) |
| Texts from files, with `//go:embed`? | **Yes** | The same as in Go, also with Windows line ends, a byte order mark, signs of every language and 1 MB. A file that isn't text is refused, and the message says so. Measured once |
| Large tables and long texts? | **Yes** | Measured once: a table with 30,000 rows in the code builds in 0.2 seconds. With 100,000 letters or items, everything that we tried took time in proportion to the length. JSON with 100,000 items takes 0.6 seconds to write or read, and in Go less than 0.1 |

### Making and publishing a website

| Question | | What we know |
|---|---|---|
| Can somebody build a website of their own? | **Yes** | `goweb build` made the websites of three experiments here. Whether a stranger can do it with the guide is Q-04 |
| Does a page stay small in a large website? | **Yes** | The same page is the same file in a website with 10 and with 1,000 pages. All 1,000 are built in 18 seconds. [WEB-006](experiments/WEB-006-large-websites) |
| Can its maker find a mistake that a visitor had? | **Yes** | The server hears of it, with the line in Go, if the page names an address for that. So do programs that collect errors. Not when the page's code never comes and the connection stays open. [WEB-003](experiments/WEB-003-missing-code) |
| Does its maker hear of their own mistakes? | **Yes**, nearly always | Of 82 usual ones, 74 are told, and one with words that don't help. 5 make no difference, and nobody tells 2. [WEB-009](experiments/WEB-009-usual-mistakes) |
| Is a new release safe for people who have the old page open? | **Yes** | A new release while somebody fills in its form: [WEB-002](experiments/WEB-002-ordinary-pages), and its own checks |
| Does it work on somebody else's server, such as GitHub Pages? | Unknown | Q-06 |
| With a server's strict rules (`Content-Security-Policy`)? | **Yes** | With the rules that the guide names, with Trusted Types, and with a nonce. [WEB-003](experiments/WEB-003-missing-code) |
| Behind [Go's own protection](https://pkg.go.dev/net/http#CrossOriginProtection) against what other websites send? | **Yes** | All that the pages of a shop send gets through: forms, notes that are stored when somebody leaves, and a clock. What another website sends is refused. [WEB-011](experiments/WEB-011-pages-in-one-document) |
| Behind a host or a network that changes its pages? | Mostly | Smaller HTML, a bar on top and Cloudflare's Rocket Loader make no difference. When something changes the JavaScript, the page says that a part is missing. When the scripts come from another address, all but gap 20 works. [WEB-013](experiments/WEB-013-other-programs) |

### What a page does

| Question | | What we know |
|---|---|---|
| Can it be a list, a form, a dialog, a menu, a spreadsheet? | **Yes** | Six known test apps pass 39 of 41 checks. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Does it get a form as the browser sends it? | **Yes** | 400 random forms in every browser, except for files. [WEB-005](experiments/WEB-005-random-forms) |
| Can it be a website with addresses, search results and Back? | **No** | [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can people sign in, send and delete? | Partly | It can send JSON and forms, and visitors who are signed in with a cookie stay so. No other headers, no DELETE, no files. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can it show prices, dates, times? | **No** | It knows what time it is, in seconds since 1970. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can it show 1,000 or 10,000 rows? | **Yes** | Measured on 29 December: 1,000 rows are there after 68 ms and 10,000 after 745, and made by hand after 50 and 435. A version of 25 December took 630 ms for 10,000, because it didn't watch the page for elements that other scripts replace. A row in the middle can only be hidden, not taken out |
| Can people drag, draw, choose files, write bold text? | **No** | [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can other scripts work on the same page? | **Yes** | HTMX, web components and scripts that bring or replace elements. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Can Turbo or HTMX open the next page, in the same document? | **Yes** | 49 ways through a small shop are the same as when the browser loads each page. Only what somebody typed is gone after Back with HTMX, which it does by itself. [WEB-011](experiments/WEB-011-pages-in-one-document) |
| And libraries that change the browser's own functions? | **Yes** | Next to jQuery, core-js, zone.js, Sentry, Prototype, MooTools and three others, nothing goes wrong. [WEB-010](experiments/WEB-010-old-libraries) |
| Is its text there for search engines, and for people whose browser runs no code? | **Yes** | The demo's pages have all of their text and links in the HTML, and say what needs JavaScript |
| Can people print it? | **Yes** | The paper has the same text as the screen. Measured once |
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
| With an extension that blocks advertisements, makes everything dark or keeps passwords? | **Yes** | The 50 most used extensions of Firefox change nothing that page code does. Only NoScript does, which blocks scripts, and then the page says that a part is missing. [WEB-013](experiments/WEB-013-other-programs) |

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
| Somebody clicks, types or sends a form before the code is there? | **Yes**, but for one case | Nothing is lost. [WEB-002](experiments/WEB-002-ordinary-pages). Only a form is, if another program has changed the address of the scripts: gap 20 |
| Page code has a mistake? | **Yes** | The page stops and tells the visitor, and programs that collect errors. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Somebody leaves and comes back, opens two tabs, uses it for hours? | **Yes** | 100,000 clicks don't lose memory, and a stopwatch is right after its tab was hidden. [WEB-002](experiments/WEB-002-ordinary-pages) |
| Another script takes the page away and puts it back? | **Yes** | The page is loaded again, because a copy has no variables. What somebody typed is still there, if the copy has it. [WEB-002](experiments/WEB-002-ordinary-pages), [WEB-011](experiments/WEB-011-pages-in-one-document) |
| Texts from strangers try to run code? | **Yes** | None of 16 runs. A link that starts with `javascript:` leads nowhere, as with Go's own `html/template`. [WEB-002](experiments/WEB-002-ordinary-pages) |

### Its own tests

| Question | | What we know |
|---|---|---|
| Would they notice a mistake? | Mostly | In the part that calculates, they notice 796 of 901 small mistakes that a program put in, and none of the others can make an answer wrong. [EXP-055](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes) again, with [d8710c3](https://github.com/gav4you/go-web/commit/d8710c3). For the part that connects the code with the page, [WEB-008](experiments/WEB-008-deliberate-mistakes) tries 672 more |
| Do they ask about more than the demo? | **Yes** | WEB-002 to WEB-006, WEB-009 to WEB-011 and WEB-013 run whenever the platform changes, and fail if anything does less than before |
| How often do they fail? | Unknown | Q-02 |

## How we looked

Tests that we make up ourselves show what we thought of. So the lists come from people who have never heard
of Go Web:

| For | The list |
|---|---|
| The language | The chapters of [Go's specification](https://go.dev/ref/spec), and the 1,082 programs with which Go tests itself |
| The library and modules | 64 popular modules, and the 150 standard functions that most of them call |
| Pages | [7GUIs](https://7guis.github.io/7guis/), [TodoMVC](https://todomvc.com/), the [W3C's 30 patterns](https://www.w3.org/WAI/ARIA/apg/patterns/), the [RealWorld app](https://docs.realworld.show/), and Chrome's statistics about what websites use |
| Browsers | The shares of [caniuse](https://caniuse.com/) |
| The tests | Small mistakes that a program puts in, one at a time |

## What nobody has looked at

- **People**: with a screen reader, with a finger, with a Japanese keyboard: Q-07, Q-17.
- **Strangers who write page code**, and whether its messages help them: Q-04.
- **Apps that show websites in a window of their own**, the reader's view, and the extensions of Chrome, Edge and
  Safari: Q-29.
- **Safari and Firefox with random pages**: Q-24.
