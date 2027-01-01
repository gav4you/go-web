# The board

What we want to know about Go Web, which turns Go into the JavaScript of a website. The question that
could stop it comes first, and of these the one with the cheapest test. The [handbook](README.md) says
how a question becomes an experiment.

This board began in [Golang-Development-Project](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/QUESTIONS.md),
and its questions keep their numbers. The first experiments about Go Web, EXP-051 to EXP-055, stay there.
New ones have the letters WEB.

- [What we trust](#what-we-trust)
- [Where it stands](#where-it-stands), and [what it covers](COVERAGE.md)
- [Next](#next), and [what only a real device can answer](#what-only-a-real-device-can-answer)
- [Answered](#answered)

## What we trust

| | |
|---|---|
| **This decides what is right** | Go itself. The same code runs with Go and as JavaScript in every browser, and the answers have to be equal |
| **This has to fail** | A mistake that we know. One check changes a value in a recording, another opens a page that needs WebAssembly, and the random pages have to find the mistakes of two older versions |
| **This says how good it is** | The wrong answers that we know, how much ordinary Go it refuses, how often a check fails, and the bytes and the time until the first click works |

## Where it stands

It is **ready** when it has passed gates 1 to 4, and every question in this table and in the
[next one](#next) is answered. The gates and the thirteen questions are those of the
[handbook](README.md#6-the-order-of-operations).

On 30 December 2026, **one of the thirteen is answered and six are partly**, with
[pull request 2](https://github.com/gav4you/go-web/pull/2). The results of the checks in the browsers are in
[STATUS.md](../evidence/STATUS.md).

| Gate | Question | Answered? | Known so far | What is missing |
|---|---|---|---|---|
| 1. The problem is real | 1. Who has this problem, and what does it cost them? | **Yes** | 46% of Go developers build websites, and [no good answer exists](https://github.com/gav4you/Golang-Development-Project/pull/3). The code of one course page is 1,256,666 bytes as Go's own WebAssembly, and 12,726 bytes with Go Web | |
| | 2. What do they use today, and how good is that? | No | | The same page made in the other ways that need no WebAssembly: Q-05 |
| | 3. What is the smallest thing that would already help? | No | Only its own demo uses it. [The coverage page](COVERAGE.md) says what other pages would need first | One real page: Q-04 |
| | 4. Which result would make us stop? | No | Nobody wrote it down before the first test | Q-05 has to say it before it starts |
| 2. It is right | 5. Does it give the same answer as something that we trust? | No | Its own tests compare 478,473 cases with Go. On 25 December [reading its code](https://github.com/gav4you/Golang-Development-Project/commit/abb6956f9dafba37f9061b055d7ce28ccc7ce358) still found 25 kinds of mistakes, [EXP-051](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-051-start-up-order) one more, [EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/9f463ff728a7d1515ae77073bf426c35a55ec0eb/lab/experiments/EXP-052-random-pages/README.md) 16 with random pages, and [EXP-053](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-053-ordinary-go) three more, with Go's own tests and other people's modules. Embedded files stayed empty, too. All of them are repaired, but some of the repairs come to `main` with [pull request 2](https://github.com/gav4you/go-web/pull/2), such as [45f8465](https://github.com/gav4you/go-web/commit/45f8465) for a loop that counts with a variable of its package, [0bf367d](https://github.com/gav4you/go-web/commit/0bf367d) for loops in modules that name no version of Go, and [4a16643](https://github.com/gav4you/go-web/commit/4a16643) for a call that replaces what its result goes into. On 29 December, random programs had found six more kinds, all of them rare. They are repaired in [6d62660](https://github.com/gav4you/go-web/commit/6d62660). Four more are left, just as rare: [gap 19](COVERAGE.md#what-to-close-first). And the tests that Go has for its own packages found two in JSON, one of these four and gap 23 ([WEB-004](experiments/WEB-004-ordinary-go)) | Q-01, these repairs on `main`, and gaps 19 and 23 |
| | 6. When it can't give the right answer, does it say so? | Partly | It refuses what it can't translate, and none of 12,252 functions makes the translator fail ([WEB-004](experiments/WEB-004-ordinary-go)). 44 cases that can't be exact stop with a message in every browser. A page whose code or data gets lost says so within five seconds, in all 60 cases ([WEB-003](experiments/WEB-003-missing-code)). Whoever makes a page hears of 80 of 96 usual mistakes. Nobody hears of six things: the mistakes that are left in question 5, a password that goes to every visitor because it stands beside a setting that page code uses, two pages that mix or save in the same place (both in [WEB-009](experiments/WEB-009-usual-mistakes)), what gets lost right after Back on a website with Turbo or HTMX ([WEB-011](experiments/WEB-011-pages-in-one-document)), a page that waits forever because it asked by itself for code that hadn't come, and a film that starts where somebody wanted to be in the one before ([WEB-017](experiments/WEB-017-promises)) | Q-01, and [gaps 19, 23 to 27 and 29](COVERAGE.md#what-to-close-first) |
| 3. It is reliable | 7. How often does it fail? | No | 113 checks in real browsers. [On 27 December](https://github.com/gav4you/go-web/actions/runs/52077666737), they ran once in each of 13 browsers, 1,284 runs in all, and none failed. But after one run, a check that fails every second time can still look good | Q-02 |
| | 8. What happens when something around it breaks? | Partly | No work is lost, and the visitor is told within five seconds, with one exception. Its checks break the connection at every stage, damage the data, fill the storage, open two tabs, press twice and publish a new release. [WEB-003](experiments/WEB-003-missing-code) loses files in 15 ways, in Chrome, Firefox and Safari. While a new version reaches one server after the other, a page can say that a part is missing, and works when somebody tries again ([WEB-015](experiments/WEB-015-release-on-two-servers)). [WEB-017](experiments/WEB-017-promises) asks 59 cases that no other test had looked at, and has the exception: page code that asks by itself, once more, for code that didn't come. Then the page waits forever, and nobody is told | [Gap 25](COVERAGE.md#what-to-close-first) |
| 4. It is better | 9. Where is it better, and where is it worse? | Partly | Opening a course page takes 24,672 bytes in 4 requests, where the brief allows 150,000 | Q-05 |
| | 10. How far does it go? | Partly | With 10,000 courses a page opens with the same 24,672 bytes, and in a website with 1,000 pages each page is the same file as in one with 10 ([WEB-006](experiments/WEB-006-large-websites)). 5,000 calls inside each other always work. It accepts 228 of 1,054 of Go's own test programs ([WEB-004](experiments/WEB-004-ordinary-go)). Of 78 small things that looked doubtful, 49 work ([WEB-002](experiments/WEB-002-ordinary-pages)). 10,000 rows are there in 0.75 seconds | Q-09, Q-12, Q-14 |
| 5. It works on real devices | | No | Only GitHub's virtual computers and emulated Android phones | Q-07, Q-08, Q-09 |
| 6. Others can use it | 11. Can a stranger use it? | No | Nobody has published it, and there is no release. On `main`, its command builds only its own demo. With [ddb9398](https://github.com/gav4you/go-web/commit/ddb9398) it builds other projects, too | That command on `main`, Q-04, Q-06 |
| | 12. Can a stranger repeat our results? | Partly | The experiments of the lab take one command. Its own checks in the browsers take three | One command for those, too |
| 7. It is watched | 13. What will break it next year? | Partly | The checks run when its code changes. WEB-002 to WEB-006, WEB-009 to WEB-011, WEB-013, WEB-015 and WEB-017 also run every Monday, with the newest Go and the newest browsers that GitHub has | Q-10 |

## Next

| | Question | How we find out | What it needs |
|---|---|---|---|
| Q-01 | Does Go Web ever give another answer than Go, without a message? | [EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/9f463ff728a7d1515ae77073bf426c35a55ec0eb/lab/experiments/EXP-052-random-pages/README.md) says that it did, on one of 25,202 random pages even after 15 kinds of mistakes were repaired. That one is repaired, too. Now [WEB-001](experiments/WEB-001-random-pages) sends 30,000 new numbers through the repaired version, and then new ones through every change | The repairs of question 5 on `main` |
| Q-02 | How often does one of its checks fail? | All of them 300 times in a row, in every browser | Hours on GitHub |
| Q-04 | Can a stranger make a page with it? | The [landing page of 24 December](https://github.com/gav4you/Golang-Development-Project/blob/main/research/implementation/landing-page-test-2026-12-24.md) again: three examples to switch between and a form with seven questions. The first prototype could make one button of it. Now its makers have [all of it](https://github.com/gav4you/go-web/commit/a5dbf3b), so somebody else has to try | The command of [ddb9398](https://github.com/gav4you/go-web/commit/ddb9398) on `main`, and **a person** who didn't build Go Web |
| Q-05 | Is it better than the other ways that need no WebAssembly, and which result would make us stop? | The same course page by hand in JavaScript, with a Go server and HTMX, and with GoESM and GopherJS: bytes, time until the first tap works, lines of code | Nothing |
| Q-06 | Does the published demo work without WebAssembly and without a server of ours? This is release test D2 | The workflow publishes it on GitHub Pages and opens the public address | **The owner** switches GitHub Pages on |
| Q-07 | Does it work on the phones that people have? | [By hand](#what-only-a-real-device-can-answer), with the published demo | **Real devices:** a cheap Android phone and an iPhone. Q-06 comes first |
| Q-08 | Does it work with a real graphics card, and in Safari on a new Mac? | Its browser checks, [on both](#what-only-a-real-device-can-answer) | **Real devices:** the Windows test computer, and a Mac |
| Q-09 | Can it keep up with 3D in 4K and film in 8K? These are release tests G1, V1, X1 and X2 | 10 minutes of 3D, 30 minutes of film, then both together | **A real device:** a computer that can play 8K, with a 4K screen. Somebody has to build the test page first |
| Q-10 | What does a new version of Go or of a browser break? | All of its checks every week, with the newest versions | Nothing |
| Q-12 | Does ordinary Go work: interfaces, generic code, own error types, `fmt`? | [WEB-004](experiments/WEB-004-ordinary-go) again after each of them. The 228 of 1,054 programs become more, so do the 26 of 1,991 tests that Go has for its own packages, and none is wrong | The features, in the order that [the coverage page](COVERAGE.md#what-to-close-first) gives |
| Q-14 | Can a page do what ordinary websites do? | [WEB-002](experiments/WEB-002-ordinary-pages) again: the 78 scenarios, all of TodoMVC, and all 19 requests of the [RealWorld app](https://docs.realworld.show/) | Gaps 4 to 7, 10, 11, 13 and 24 of [the coverage page](COVERAGE.md#what-to-close-first), such as the address, headers, numbers and dates, and more about each event |
| Q-17 | Can people use its pages with a screen reader, a finger or a Japanese keyboard? | Search, play, write a note and open the 3D model with each | **People** who use them every day, and Q-06 |
| Q-24 | Do the random pages give the same answers in Firefox and Safari? | The pages of [WEB-001](experiments/WEB-001-random-pages) in both, compared with Go. Until now they ran in Node.js, which has the engine of Chrome | Nothing |
| Q-25 | Which mistakes would the random pages not notice? | They found only three of the 25 kinds that reading the code had found. So: deliberate mistakes like those of Q-19, one at a time, with 1,000 random pages each. What gets through says what the pages still need | Nothing |
| Q-29 | Does a page work inside of an app that shows websites in a window of its own, such as one for messages? | Send somebody the address of the published demo, open it from the message, and play, search and write a note. Then the same in the reader's view, and with extensions in Chrome, Edge and Safari | **Real devices:** those of Q-07. Q-06 comes first |
| Q-39 | Would its tests notice a mistake that only shows in Safari? | The 21 mistakes of [WEB-008](experiments/WEB-008-deliberate-mistakes) that Chrome can't show, one at a time, with the platform's own checks in Safari | Hours on GitHub's Mac |

Under "What it needs" stands in bold what GitHub's computers can't do: a real device, a person who didn't
build the project, or the owner. Numbers are never used again.

### What only a real device can answer

| Device | Answers | What to do | What the lab needs |
|---|---|---|---|
| The Windows test computer, with Git, Go 1.26 and Node.js 22 or newer | Q-08 | In the folder [qa](../qa): `npm ci`, then `npx playwright install firefox`, then `node run.mjs --browser chrome`, and the same with `msedge` and `firefox`. Leave the computer alone until it's done | `chrome.json`, `msedge.json` and `firefox.json` from the folder `platform/out/qa`. They also name the graphics card |
| A Mac with an Apple chip, with the same programs | Q-08 | In the same folder: `npm ci`, then `sudo safaridriver --enable`, then `node run.mjs --browser safari` | `safari.json` from the same place |
| A cheap Android phone and an iPhone | Q-07 | When the demo is published (Q-06): open it and press Play. Lock the screen and unlock it. Switch flight mode on, wait a minute, and switch it off. Load the page again. Choose captions. Open the course in Hebrew. Open the 3D model and turn it | The model, the versions of system and browser, and for each step what happened |

The question about 4K and 8K (Q-09) will get its steps when its test page exists.

## Answered

| Question | Answer | Experiment |
|---|---|---|
| Can a page made with Go Web do what ordinary websites do? A first answer to Q-14 | In part. Known test apps nearly all work, and of 78 small things that looked doubtful, 49 do. [The coverage page](COVERAGE.md) has all gaps and their order | [WEB-002](experiments/WEB-002-ordinary-pages) |
| Q-15: Do the same pages work in Firefox and Safari? | Yes, all but one: a trick to scroll to the newest message of a chat doesn't work in Safari | [WEB-002](experiments/WEB-002-ordinary-pages) |
| Q-16: Does a page always say when it can't work? | Yes, within five seconds, in 60 cases and three browsers | [WEB-003](experiments/WEB-003-missing-code) |
| Q-03: How much ordinary Go does it accept, and is all of that right? | A fifth of Go's own tests, and 8 of 100 functions of popular modules. All of that is right | [WEB-004](experiments/WEB-004-ordinary-go) |
| Q-26: Do the examples work that people copy first? | Not as they stand: none of 930 from the documentation of Go's packages, A Tour of Go and Go by Example, because they print with `fmt`. With `println` 35 do, and 87 when the page shows the results itself. All of these give the same as Go | [WEB-004](experiments/WEB-004-ordinary-go) |
| Q-33: Would page code pass the tests that Go has for its own packages, such as `fmt`, `strings` and `sort`? | It can run 29 of 1,991 now. 26 pass, one stops at a known limit, and two found a mistake that nothing else had shown: `json.Number` is taken for an ordinary text ([gap 23](COVERAGE.md#what-to-close-first)). 1,279 wait only for more of their own package, so they check each function as soon as it's there | [WEB-004](experiments/WEB-004-ordinary-go) |
| Q-35: Is it true what the guide says about the standard library? | Yes, and a little more works. Page code can use exactly the 43 functions that the guide names, of 1,889, and all 3,076 constants have the same value as in Go. The guide promises only plain numbers among the types, and 75 others work as well. None but `json.Number` gives another JSON than in Go | [WEB-004](experiments/WEB-004-ordinary-go) |
| Q-13: Can page code use modules that ask for a Go before 1.22? | Yes. Their loops keep the old meaning | [WEB-004](experiments/WEB-004-ordinary-go) |
| Does page code get every form exactly as the browser would send it? | Yes, 400 of 400 random forms in each browser, except for files | [WEB-005](experiments/WEB-005-random-forms) |
| Who tells somebody who makes a usual mistake? | For 80 of 96, `goweb build`, the server or the browser's console. For 4 the message doesn't help, gaps 28 and 29. For 7 nobody, and 5 make no difference. At first, it was nobody for 28. Two of the seven bring a password to every visitor, gap 27, and three mix two pages, gap 29 | [WEB-009](experiments/WEB-009-usual-mistakes) |
| Does a page still work next to a library that changes the browser's own functions? | Yes, next to all eleven that we tried. Next to Prototype and older versions of MooTools, results were wrong at first | [WEB-010](experiments/WEB-010-old-libraries) |
| Does a website behave the same when Turbo or HTMX puts its pages into one document? | Yes, as long as somebody waits for each page: all 50 ways through a small shop with Turbo, and 46 with HTMX, which forgets by itself what somebody typed. What somebody presses or types right after Back is lost with both, and nobody is told ([gap 24](COVERAGE.md#what-to-close-first)) | [WEB-011](experiments/WEB-011-pages-in-one-document) |
| Q-27: What do other programs do to a page? | Nearly nothing. Of the 50 most used extensions of Firefox, 49 make no difference, and with NoScript the page says that a part is missing. Of five kinds of changes on the way, four make no difference, and with the one that touches the JavaScript the page says so. At first, a form that was sent early got lost when the scripts came from another address | [WEB-013](experiments/WEB-013-other-programs) |
| Q-31: What do visitors see while a new version reaches one server after the other? | The page, or that a part of it is missing, and then it works when they try again. 48 of 900 read that when they opened the page, and 152 when they pressed a button. With a page made by hand, nobody is told. When a service such as Cloudflare stands in front and remembers for minutes that a file wasn't there yet, every visitor reads it in that time. One more line in Go Web repairs that ([gap 22](COVERAGE.md#what-to-close-first)) | [WEB-015](experiments/WEB-015-release-on-two-servers) |
| Q-19: Would its tests notice a mistake? | In the part that calculates, they notice 796 of 901 small mistakes that a program puts in, and none of the others can make an answer wrong ([EXP-055](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes)). In the part that connects the code with the page, they noticed 701 of 851. For 73 of the others, nobody would have heard of a broken promise, and these have checks now. The 77 that are left make no difference, or only in browsers that this doesn't use | [WEB-008](experiments/WEB-008-deliberate-mistakes) |
| Q-37: Does a page keep its promises in moments that no test looked at? | In 49 of 59 cases in Chrome and Safari, and in 48 in Firefox, such as a form whose code can't be loaded, a long text that is sent while the page closes, or a full storage. Two of the others are silent: when code didn't come, a page that asks for it once more by itself waits forever. And a place that somebody chose in one film moves the next one, too | [WEB-017](experiments/WEB-017-promises) |
| Q-18: How large can a website get? | 1,000 pages with 12,001 functions make no page larger, and are built in 16 seconds | [WEB-006](experiments/WEB-006-large-websites) |
| In which order does Go start packages that don't need each other? | In the order of its linker, which isn't the order in Go's specification | [EXP-051](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-051-start-up-order) |
