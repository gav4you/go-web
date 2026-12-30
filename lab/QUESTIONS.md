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

On 25 December 2026, **one of the thirteen is answered and five are partly.** The results of the checks
in the browsers are in [STATUS.md](../evidence/STATUS.md).

| Gate | Question | Answered? | Known so far | What is missing |
|---|---|---|---|---|
| 1. The problem is real | 1. Who has this problem, and what does it cost them? | **Yes** | 46% of Go developers build websites, and [no good answer exists](https://github.com/gav4you/Golang-Development-Project/pull/3). The code of one course page is 1,254,796 bytes as Go's own WebAssembly, and 6,829 bytes with Go Web | |
| | 2. What do they use today, and how good is that? | No | | The same page made in the other ways that need no WebAssembly: Q-05 |
| | 3. What is the smallest thing that would already help? | No | Only its own demo uses it. [The coverage page](COVERAGE.md) says what other pages would need first | One real page: Q-04 |
| | 4. Which result would make us stop? | No | Nobody wrote it down before the first test | Q-05 has to say it before it starts |
| 2. It is right | 5. Does it give the same answer as something that we trust? | No | Its own tests compare 478,473 cases with Go. On 25 December [reading its code](https://github.com/gav4you/Golang-Development-Project/commit/abb6956f9dafba37f9061b055d7ce28ccc7ce358) still found 25 kinds of mistakes, [EXP-051](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-051-start-up-order) one more, [EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/9f463ff728a7d1515ae77073bf426c35a55ec0eb/lab/experiments/EXP-052-random-pages/README.md) 16 with random pages, and [EXP-053](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-053-ordinary-go) three more, with Go's own tests and other people's modules. All of them are repaired, but three of the repairs come to `main` with [pull request 2](https://github.com/gav4you/go-web/pull/2): [45f8465](https://github.com/gav4you/go-web/commit/45f8465) for a loop that counts with a variable of its package, [0bf367d](https://github.com/gav4you/go-web/commit/0bf367d) for loops in modules that name no version of Go, and [4a16643](https://github.com/gav4you/go-web/commit/4a16643) for a call that replaces what its result goes into | Q-01, and these three on `main` |
| | 6. When it can't give the right answer, does it say so? | Partly | It refuses what it can't translate, and 30 cases that can't be exact stop with a message in every browser. Some of the mistakes of question 5 had no message. A page that can't start, such as one opened from the disk or in a too old browser, says nothing at all, see [EXP-054](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-054-ordinary-pages) | Q-01, Q-16 |
| 3. It is reliable | 7. How often does it fail? | No | 76 checks in real browsers, five times each. [On 25 December](https://github.com/gav4you/Golang-Development-Project/actions/runs/51741889166) all of them passed in Chrome, Edge, Chromium and WebKit, 3 failed in Firefox, and Safari didn't get to the end. After five runs, a check that fails 45 of 100 times can still look good | Q-02 |
| | 8. What happens when something around it breaks? | Partly | Its checks break the connection at every stage, damage the data, fill the storage, open two tabs, press twice and publish a new release. No work is lost. But when code never arrives, the page says so only after 20 seconds, and the goal is five. [EXP-054](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-054-ordinary-pages) tried nine more accidents, and four end badly, without a message: clicks before the code is there, no server, a frame with `sandbox`, and a program that collects errors | A shorter wait, and Q-16 |
| 4. It is better | 9. Where is it better, and where is it worse? | Partly | Opening a course page takes 17,393 bytes in 4 requests, where the brief allows 150,000 | Q-05 |
| | 10. How far does it go? | Partly | With 10,000 courses a page opens with the same 17,393 bytes. 5,000 calls inside each other always work. It accepts 223 of 1,054 of Go's own test programs ([EXP-053](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-053-ordinary-go)), and 10,000 rows are there in 0.6 seconds | Q-09, Q-12, Q-14, Q-18 |
| 5. It works on real devices | | No | Only GitHub's virtual computers and emulated Android phones | Q-07, Q-08, Q-09 |
| 6. Others can use it | 11. Can a stranger use it? | No | Nobody has published it, and there is no release. On `main`, its command builds only its own demo. With [ddb9398](https://github.com/gav4you/go-web/commit/ddb9398) it builds other projects, too | That command on `main`, Q-04, Q-06 |
| | 12. Can a stranger repeat our results? | Partly | The experiments of the lab take one command. Its own checks in the browsers take three | One command for those, too |
| 7. It is watched | 13. What will break it next year? | No | The checks run when its code changes | Q-10 |

## Next

| | Question | How we find out | What it needs |
|---|---|---|---|
| Q-01 | Does Go Web ever give another answer than Go, without a message? | It did, with 16 kinds of rare code after those of question 5. [WEB-001](experiments/WEB-001-random-pages) sends random pages through both. The first 26,283 were right, but they ran only a fifth of their code. Better ones showed four of the kinds in 16,000 numbers. The questions below this one take one thing each, and ask every form of it. They showed eleven more, and reading the code one. A small page for each stays in WEB-001, so that it can't come back. All but the last one, in WEB-024, are right in [6d62660](https://github.com/gav4you/go-web/commit/6d62660). On 30 December came a 17th, see Q-48. This is answered when all are with the Go Web that is here | [Pull request 2](https://github.com/gav4you/go-web/pull/2) and the repair of WEB-024 on `main` |
| Q-30 | Does a copy of a struct or an array keep its own values? | Yes, on all pages of [WEB-014](experiments/WEB-014-copies-of-structs), which has every way to copy one, and every way to change one of the two. The version before the last repairs lost what somebody changed through a pointer to an embedded struct | [Pull request 2](https://github.com/gav4you/go-web/pull/2) on `main` |
| Q-32 | Does a struct that embeds another one behave like in Go, whatever happens to it? | Now it does. [WEB-016](experiments/WEB-016-embedded-structs) puts together every two things that can happen to one, 302,798 pairs, and found two kinds of mistakes without a message, both about a method that is taken from its type. With their repair, all of it is right | [Pull request 2](https://github.com/gav4you/go-web/pull/2) on `main` |
| Q-34 | In `f(n, next())`, Go doesn't say whether it reads `n` before or after the call. Does Go Web refuse every such line in which that matters? | Now it does. [WEB-018](experiments/WEB-018-value-next-to-a-call) writes all forms of it, 45,209 small pages, and compares each with Go. They and what led to them showed eight kinds of mistakes without a message. With the repairs, no form is wrong, and 63 of 100 are refused | [Pull request 2](https://github.com/gav4you/go-web/pull/2) on `main` |
| Q-36 | When two lists share their elements, does each see the changes of the other exactly when it does in Go? | Now it does. [WEB-020](experiments/WEB-020-lists-that-share) puts together every two things that can happen to a list, on 9,593 pages, and found one kind of mistake without a message: Go gives a list that is made from a constant text no room for another element. With its repair, all of it is right | [Pull request 2](https://github.com/gav4you/go-web/pull/2) on `main` |
| Q-38 | Does a page read every JSON text like Go does, also a wrong one? | Yes, as far as [WEB-022](experiments/WEB-022-json-texts) asks. It reads 5,663 texts into 57 kinds of fields, 322,791 pairs, and all of them are right. The random pages found one more thing, which is repaired, too: a list that is in its own element | [Pull request 2](https://github.com/gav4you/go-web/pull/2) on `main` |
| Q-40 | Does every calculation with numbers and texts give the same result as in Go? | All but one do. [WEB-024](experiments/WEB-024-numbers-and-texts) does every calculation with the numbers at the edges of every type, and everything that Go Web can do with 94 texts. Only `strconv.Atoi` gave another answer without a message, for a text such as `99999999999999999999x`. With its repair, all of it is right | The repair on `main`, after [pull request 2](https://github.com/gav4you/go-web/pull/2) |
| Q-42 | Does every round of a loop do what it does in Go? | Yes, on all pages of [WEB-026](experiments/WEB-026-loops). It puts together every two things that can happen in a round, 177,108 pairs in 29 kinds of loops | [Pull request 2](https://github.com/gav4you/go-web/pull/2) on `main` |
| Q-44 | Does a map do what it does in Go, whatever happens to it? | Yes, on all pages of [WEB-028](experiments/WEB-028-maps). It puts together every two things that can happen to a map, 449,382 pairs | [Pull request 2](https://github.com/gav4you/go-web/pull/2) on `main` |
| Q-46 | Does an interface do what it does in Go, whatever is in it? | Go Web on GitHub doesn't know interfaces yet. The next version does. A table with every kind of value in an interface and everything that can happen to it is ready, and so are random pages with interfaces | The Go Web that knows them, on GitHub |
| Q-48 | Does a page stop wherever Go stops? | Nearly everywhere. None of the tables had asked that, as [WEB-007](experiments/WEB-007-what-random-pages-miss) showed. On 30 December, 37,521 small pages asked for something that they can't have, each in its own way. One line goes on without a message: `_ = P(*p)`, when `p` is nil. The words of some messages differ, too | The repair, and the record |
| Q-02 | How often does one of its checks fail? | All of them 300 times in a row, in every browser | Hours on GitHub |
| Q-03 | How much ordinary Go does it accept, and is all of that right? | [EXP-053](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-053-ordinary-go) has a first answer: 223 of 1,054 of Go's own test programs, and three kinds of code that gave another answer. They are repaired, so it has to run again. The examples in Go's documentation come next, because nobody has tried them | Nothing |
| Q-04 | Can a stranger make a page with it? | The [landing page of 24 December](https://github.com/gav4you/Golang-Development-Project/blob/main/research/implementation/landing-page-test-2026-12-24.md) again: three examples to switch between and a form with seven questions. The first prototype could make one button of it. Now its makers have [all of it](https://github.com/gav4you/go-web/commit/a5dbf3b), so somebody else has to try | The command of [ddb9398](https://github.com/gav4you/go-web/commit/ddb9398) on `main`, and **a person** who didn't build Go Web |
| Q-05 | Is it better than the other ways that need no WebAssembly, and which result would make us stop? | The same course page by hand in JavaScript, with a Go server and HTMX, and with GoESM and GopherJS: bytes, time until the first tap works, lines of code | Nothing |
| Q-06 | Does the published demo work without WebAssembly and without a server of ours? This is release test D2 | The workflow publishes it on GitHub Pages and opens the public address | **The owner** switches GitHub Pages on |
| Q-07 | Does it work on the phones that people have? | [By hand](#what-only-a-real-device-can-answer), with the published demo | **Real devices:** a cheap Android phone and an iPhone. Q-06 comes first |
| Q-08 | Does it work with a real graphics card, and in Safari on a new Mac? | Its browser checks, [on both](#what-only-a-real-device-can-answer) | **Real devices:** the Windows test computer, and a Mac |
| Q-09 | Can it keep up with 3D in 4K and film in 8K? These are release tests G1, V1, X1 and X2 | 10 minutes of 3D, 30 minutes of film, then both together | **A real device:** a computer that can play 8K, with a 4K screen. Somebody has to build the test page first |
| Q-10 | What does a new version of Go or of a browser break? | All of its checks every week, with the newest versions | Nothing |
| Q-12 | Does ordinary Go work: interfaces, generic code, own error types, `fmt`? | [EXP-053](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-053-ordinary-go) again after each of them. The 223 of 1,054 programs become more, and none is wrong | The features, in the order that [the coverage page](COVERAGE.md#what-to-close-first) gives |
| Q-13 | Can page code use modules that ask for a Go before 1.22? | The 37 modules that EXP-053 lists, with loops that keep their old meaning, and Go's own tests for such loops | Nothing |
| Q-14 | Can a page do what ordinary websites do? | [EXP-054](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-054-ordinary-pages) again: the 42 scenarios, all of TodoMVC, and all 19 requests of the [RealWorld app](https://docs.realworld.show/) | The address, more kinds of requests, a clock, and more about each event |
| Q-15 | Do the same pages work in Firefox and Safari? | EXP-054 in both | Nothing |
| Q-16 | Does a page always say when it can't work? | Every way in which its code can fail to arrive or to start, in every browser, and how long it takes until the visitor is told | Nothing |
| Q-17 | Can people use its pages with a screen reader, a finger or a Japanese keyboard? | Search, play, write a note and open the 3D model with each | **People** who use them every day, and Q-06 |
| Q-18 | How large can a website get? | 10, 100 and 1,000 pages with as many functions: how long it takes to build, and the bytes of one page | Nothing |
| Q-19 | Would its tests notice a mistake? | [EXP-055](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes) again, when the 37 places that it found without a test have one | Tests for these places. Those for 26 of them are ready |
| Q-24 | Do the random pages give the same answers in Firefox and Safari? | The pages of [WEB-001](experiments/WEB-001-random-pages) in both, compared with Go. Until now they ran in Node.js, which has the engine of Chrome | Nothing |
| Q-25 | Which mistakes would the random pages not notice? | They found only three of the 25 kinds that reading the code had found. So: deliberate mistakes like those of Q-19, one at a time, with 1,000 random pages each. What gets through says what the pages still need | Nothing |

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
| Can a page made with Go Web do what ordinary websites do? | Not yet. Known test apps nearly all work, but of 42 small things that looked doubtful, 30 fail and 3 are refused. [The coverage page](COVERAGE.md) has all gaps and their order | [EXP-054](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-054-ordinary-pages) |
| In which order does Go start packages that don't need each other? | In the order of its linker, which isn't the order in Go's specification | [EXP-051](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-051-start-up-order) |
| Do the random pages give the same answers in other browsers? A first answer to Q-24 | Yes, in Chromium and Firefox, new ones and those from 2020, and in the engine of Safari. The same goes for all JSON texts and calculations of WEB-022 and WEB-024. Safari itself hasn't run them yet | [WEB-030](experiments/WEB-030-random-pages-in-browsers) |
| Which mistakes would the random pages not notice? A first answer to Q-25 | 42 of 100, and more of the same pages hardly help. With the tables of the lab, its small pages and Go Web's own tests, 166 of 208 are noticed, and 35 of the others can't change an answer. What went unnoticed at first showed a real mistake, in `strconv.Atoi` | [WEB-007](experiments/WEB-007-what-random-pages-miss) |
