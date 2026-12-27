# What Go Web covers, and what it doesn't

The goal is full coverage: whatever Go code somebody writes and whatever a website does, a page made with
Go Web gets it right, or says clearly that it can't. This page asks where that isn't so. Every answer was
tried with the real thing on 25 December 2026, with commit
[3d8921d](https://github.com/gav4you/go-web/commit/3d8921d), or with that morning's version where the page
says "measured once" or speaks of older browsers.

**Since then**, two of its gaps have closed, though not on `main` yet: [0bf367d](https://github.com/gav4you/go-web/commit/0bf367d) for loops in modules
that name no version of Go, and [ddb9398](https://github.com/gav4you/go-web/commit/ddb9398) for a command that builds other projects.

- [In short](#in-short)
- [What to close first](#what-to-close-first)
- [The questions, one by one](#the-questions-one-by-one)
- [How we looked](#how-we-looked)
- [What nobody has looked at](#what-nobody-has-looked-at)

## In short

- **Go code:** 223 of 1,054 of Go's own test programs are accepted. One kind of code still gives another
  answer than Go, and nobody is told: loops in modules that name no version of Go. Two more kinds were found
  and repaired on the same day.
- **Pages:** known test apps nearly all work. Of 42 small things that we suspected, 30 fail and 3 are refused.
  The most important ones are the address with the Back button, signing in, prices and dates.
- **Making a website:** the command `goweb` only builds its own demo.
- **People's browsers:** it works in Chrome from 93 and Firefox from 102 on. About 1 in 100 visitors has an
  older browser, and isn't told.
- **Its own tests** notice 817 of 967 small mistakes that we put into it. But they have never asked most of
  the questions on this page.

## What to close first

What is wrong without a message comes first, because the goal is 100% right. Then comes what most websites
need. The shares say on how many page loads Chrome saw a website use it
([Chrome's statistics](https://chromestatus.com/metrics/feature/popularity), 23 December 2026). They count
advertising and statistics scripts, too, so only their order means something.

| | Gap | Why now | It's closed when |
|---|---|---|---|
| 1 | **Mistakes in what it already has:** the loops above, and nine in web pages, such as a text of more than 64 KB that is never saved, or a shortcut that takes its letter out of every text field | They are wrong, nobody is told, and each is a small repair | [EXP-053](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-053-ordinary-go) finds nothing wrong, and the scenarios of [EXP-054](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-054-ordinary-pages) that are marked as mistakes work |
| 2 | **Silence.** A page does nothing and says nothing if its code doesn't arrive, if it's opened from the disk, or if the browser is too old. Programs that collect a website's errors hear nothing either, and nothing says where in the Go code a mistake happened | A visitor can't tell a broken page from a slow one, and its maker never hears of it | Every such page says so within five seconds, and a mistake is reported with its line in Go |
| 3 | **A command for any website.** Today everybody who wants a page of their own has to write a program for it first | Without it nobody but us can use the rest | A stranger makes a page with the guide alone: Q-04 |
| 4 | **The address and Back.** Page code can't read or change the address, so a link can't lead to a filter, a search or page 2, and Back leaves the page | 96% read it, and 40% change it | Both scenarios work, and TodoMVC passes completely |
| 5 | **Every kind of request:** POST, DELETE, headers and cookies | Without them nobody can sign in. The [RealWorld app](https://docs.realworld.show/), a well-known example, needs 19 requests, and 5 are possible | All 19 are possible |
| 6 | **Time and numbers.** There is no clock and no chance, and numbers with decimals can't be read or shown | A price, a date, a stopwatch, a dice. `time.Now`, `strconv.ParseFloat` and `fmt.Sprintf` are among the seven functions that popular modules use most and page code can't | All four work |
| 7 | **More about each event:** where, which field, which files, several choices, how wide the window is, how far it is scrolled. And a way to say no to what the browser does by itself | 73% ask how wide the window is, 71% where something is, 58% how far it is scrolled | The 11 scenarios about it work |
| 8 | **Interfaces**, with type switches and own error types, then generic code and more of the standard library | They open the most Go code. Of 100 functions in popular modules, page code could use 6 now, 12 with interfaces, and 33 with generic code, `regexp`, `fmt` and all of `strings` and `strconv` | EXP-053 again, with nothing wrong |
| 9 | **Modules that ask for an older Go.** They are refused as a whole, because loops had another meaning before Go 1.22 | 37 of 64 popular modules | Their loops keep the old meaning |
| 10 | **Drawing and long work:** a canvas, and calculations that don't stop the page | 37% draw on a canvas, 21% use a worker | Both scenarios work |

Gaps 1 and 2 decide whether Go Web is right and reliable. The others decide who can use it, and for what.
Every new ability can bring new mistakes, so each needs its comparison with Go, or with a page made by hand,
before it counts as closed.

## The questions, one by one

**Yes** means that it was tried and works. **No** means that it was tried and fails, or is refused.

### The Go that people write

| Question | | What we know |
|---|---|---|
| Does accepted code always give the same answer as Go? | **No** | Loops in modules that name no version of Go don't, and 11 of 64 popular modules name none. [EXP-053](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-053-ordinary-go), and with random pages [EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/9f463ff728a7d1515ae77073bf426c35a55ec0eb/lab/experiments/EXP-052-random-pages/README.md) |
| Is everything else refused with a reason? | **Yes** | All 829 of Go's own tests that it refuses get a reason. That morning's version still crashed on 13. EXP-053 |
| How much of the language works? | Half | 50 of 96 features. Missing are interfaces, generic code, `defer`, goroutines, pointers to numbers and texts, and others. EXP-053 |
| How much of the standard library? | Little | 21 of the 150 most used functions. EXP-053 |
| Other people's modules? | Hardly | 285 of 6,222 functions of 64 popular modules. EXP-053 |
| Large tables and long texts? | **Yes** | Measured once: a table with 30,000 rows in the code builds in 0.2 seconds. With 100,000 letters or items, everything that we tried took time in proportion to the length. JSON with 100,000 items takes 0.6 seconds to write or read, and in Go less than 0.1 |

### Making and publishing a website

| Question | | What we know |
|---|---|---|
| Can somebody build a website of their own? | **No** | The command `goweb` only builds the demo. For its pages, EXP-054 had to bring a program of 83 lines. What publishes a site so that no visitor gets half of a new release is part of the demo, too |
| Can its maker find a mistake that a visitor had? | **No** | The browser names the place in the JavaScript, such as `open.js:1:907`, and functions called `C` and `J`. A build with `--readable` keeps the names, and nothing leads to the line in Go |
| Is a new release safe for people who have the old page open? | **Yes** | Its own checks |
| Does it work on somebody else's server, such as GitHub Pages? | Unknown | Q-06 |

### What a page does

| Question | | What we know |
|---|---|---|
| Can it be a list, a form, a dialog, a menu, a spreadsheet? | **Yes** | Six known test apps pass 37 of 41 checks. [EXP-054](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-054-ordinary-pages) |
| Can it be a website with addresses, search results and Back? | **No** | EXP-054 |
| Can people sign in, send and delete? | **No** | Only GET and PUT, without headers and cookies. EXP-054 |
| Can it show prices, dates, times? | **No** | EXP-054 |
| Can it show 1,000 or 10,000 rows? | **Yes** | Measured once: 1,000 rows are there after 55 ms and 10,000 after 554, and made by hand after 49 and 396. A row in the middle can only be hidden, not taken out |
| Can people drag, draw, choose files, write bold text? | **No** | EXP-054 |
| Is its text there for search engines, and for people whose browser runs no code? | **Yes** | The demo's pages have all of their text and links in the HTML, and say what needs JavaScript |
| Sound, film, captions, 3D? | **Yes** | Its own checks. How it does in 4K and 8K is Q-09 |

### The people who use it

| Question | | What we know |
|---|---|---|
| With only a keyboard? | Mostly | Tabs, menus, dialogs and lists work. A list that reacts to Enter takes Enter away from the buttons in it. EXP-054 |
| With a screen reader? | Unknown | The checker axe-core 4.14.1 finds no problem on the demo's pages. No person has tried: Q-17 |
| In Japanese, Chinese or Korean? | **No** | The Enter that ends a word counts as Enter, and correcting a field while somebody types disturbs the word. EXP-054 |
| From right to left? | **Yes** | Its demo has Hebrew, and its own checks use it |
| With a page that the browser translated? | **Yes** | EXP-054 |
| When Chrome fills in name and address? | **No** | An action for the key Enter runs, although nobody pressed it. EXP-054 |

### Browsers and devices

| Question | | What we know |
|---|---|---|
| In today's Chrome, Edge, Firefox and Safari? | Mostly | Its own checks use its demo. [All 76 passed](https://github.com/gav4you/Golang-Development-Project/actions/runs/51741889166) in Chrome, Edge and WebKit, 3 failed in Firefox, and Safari didn't get to the end: Q-02. The scenarios of EXP-054 ran only in Chrome: Q-15 |
| In older browsers? | From 2021 on | From Chrome 93 and Firefox 102 on, all 478,473 cases are the same as in Go. Before Chrome 93 page code can't read JSON, and in Chrome 83 nothing works. 96.5 of 97.5 visitors that caniuse knows have a browser that is new enough. EXP-054 |
| On phones, with a real graphics card, on a new Mac? | Unknown | [Q-07 and Q-08](QUESTIONS.md#next) |

### When something goes wrong

| Question | | What we know |
|---|---|---|
| The connection breaks, data is damaged, the storage is full, a new release comes? | **Yes** | Its own checks. No work is lost |
| The page's code doesn't arrive? | **No** | Nothing happens, and the visitor isn't told. EXP-054 |
| Somebody clicks before the code is there? | **No** | The click is lost. EXP-054 |
| Page code has a mistake? | Partly | The page stops and tells the visitor. Programs that collect errors aren't told. If the page names an element that isn't there, nobody is told at all. EXP-054 |
| Somebody leaves and comes back, opens two tabs, uses it for hours? | **Yes** | 100,000 clicks don't lose memory. In a background tab, a stopwatch runs too slowly, because page code has no clock. EXP-054 |
| Texts from strangers try to run code? | **Yes** | None of 16 runs. But a link that starts with `javascript:` does run when somebody clicks it, unless the website sends the security header that Go Web's guide recommends. Go's own `html/template` takes such a link out |

### Its own tests

| Question | | What we know |
|---|---|---|
| Would they notice a mistake? | Mostly | They notice 817 of 967 small mistakes that a program put in. Most of the others change nothing, and 37 could make a page wrong. For 26 of these, the missing tests are ready in [EXP-055](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes) |
| Do they ask about more than the demo? | Hardly | The comparison with Go is thorough: 478,473 cases. But all checks in browsers use one website |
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

- **Safari and Firefox** with anything other than the demo: Q-15.
- **People**: with a screen reader, with a finger, with a Japanese keyboard: Q-07, Q-17.
- **Strangers who write page code**, and what its messages tell them: Q-04.
- **Everything around a page**: pages behind a company's proxy that changes them, extensions that change
  them, printing, and pages inside of apps.
- **Large websites**: hundreds of pages and thousands of functions, and how long they take to build: Q-18.
