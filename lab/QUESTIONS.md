# The board

What we want to know about Go Web, which turns Go into the JavaScript of a website. The question that
could stop it comes first, and of these the one with the cheapest test. The [handbook](README.md) says
how a question becomes an experiment.

This board began in [Golang-Development-Project](https://github.com/gav4you/Golang-Development-Project/blob/b08c1e3a11dd64f2be4a9dc913b91beda7d062d3/lab/QUESTIONS.md),
and its questions keep their numbers. The first experiments about Go Web, EXP-051 and EXP-052, stay there.
New ones have the letters WEB.

- [What we trust](#what-we-trust)
- [Where it stands](#where-it-stands)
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
| | 3. What is the smallest thing that would already help? | No | Only its own demo uses it | One real page: Q-04 |
| | 4. Which result would make us stop? | No | Nobody wrote it down before the first test | Q-05 has to say it before it starts |
| 2. It is right | 5. Does it give the same answer as something that we trust? | No | Its own tests compare 478,473 cases with Go. On 25 December [reading its code](https://github.com/gav4you/Golang-Development-Project/commit/abb6956f9dafba37f9061b055d7ce28ccc7ce358) still found 25 kinds of mistakes, [EXP-051](https://github.com/gav4you/Golang-Development-Project/blob/b08c1e3a11dd64f2be4a9dc913b91beda7d062d3/lab/experiments/EXP-051-start-up-order) one more, and [EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/b08c1e3a11dd64f2be4a9dc913b91beda7d062d3/lab/experiments/EXP-052-random-pages) others. The last known one is being repaired: a loop that counts with a variable of its package | Q-01, Q-03 |
| | 6. When it can't give the right answer, does it say so? | Partly | It refuses what it can't translate, and 30 cases that can't be exact stop with a message in every browser. Some of the mistakes of question 5 had no message | Q-01, Q-03 |
| 3. It is reliable | 7. How often does it fail? | No | 76 checks in real browsers, five times each. [On 25 December](https://github.com/gav4you/Golang-Development-Project/actions/runs/51741889166) all of them passed in Chrome, Edge, Chromium and WebKit, 3 failed in Firefox, and Safari didn't get to the end. After five runs, a check that fails 45 of 100 times can still look good | Q-02 |
| | 8. What happens when something around it breaks? | Partly | Its checks break the connection at every stage, damage the data, fill the storage, open two tabs, press twice and publish a new release. No work is lost. But when code never arrives, the page says so only after 20 seconds, and the goal is five | A shorter wait, and the accidents that nobody has tried |
| 4. It is better | 9. Where is it better, and where is it worse? | Partly | Opening a course page takes 17,393 bytes in 4 requests, where the brief allows 150,000 | Q-05 |
| | 10. How far does it go? | Partly | With 10,000 courses a page opens with the same 17,393 bytes. 5,000 calls inside each other always work | Q-09, and how large a page can get |
| 5. It works on real devices | | No | Only GitHub's virtual computers and emulated Android phones | Q-07, Q-08, Q-09 |
| 6. Others can use it | 11. Can a stranger use it? | No | Nobody has published it, and there is no release | Q-04, Q-06 |
| | 12. Can a stranger repeat our results? | Partly | The experiments of the lab take one command. Its own checks in the browsers take three | One command for those, too |
| 7. It is watched | 13. What will break it next year? | No | The checks run when its code changes | Q-10 |

## Next

| | Question | How we find out | What it needs |
|---|---|---|---|
| Q-01 | Does Go Web ever give another answer than Go, without a message? | A program writes thousands of random pages, and each one runs with Go and with Go Web. To show that it would notice, it also has to find the mistakes that are known from older versions. [EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/b08c1e3a11dd64f2be4a9dc913b91beda7d062d3/lab/experiments/EXP-052-random-pages) is at it | Nothing |
| Q-02 | How often does one of its checks fail? | All of them 300 times in a row, in every browser | Hours on GitHub |
| Q-03 | How much ordinary Go does it accept, and is all of that right? | Go's own test programs and the examples in its documentation: how many are right, how many are refused, and how many are wrong | Nothing |
| Q-04 | Can a stranger make a page with it? | The [landing page of 24 December](https://github.com/gav4you/Golang-Development-Project/blob/main/research/implementation/landing-page-test-2026-12-24.md) again: three examples to switch between and a form with seven questions. The first prototype could make one button of it | **A person** who didn't build Go Web |
| Q-05 | Is it better than the other ways that need no WebAssembly, and which result would make us stop? | The same course page by hand in JavaScript, with a Go server and HTMX, and with GoESM and GopherJS: bytes, time until the first tap works, lines of code | Nothing |
| Q-06 | Does the published demo work without WebAssembly and without a server of ours? This is release test D2 | The workflow publishes it on GitHub Pages and opens the public address | **The owner** switches GitHub Pages on |
| Q-07 | Does it work on the phones that people have? | [By hand](#what-only-a-real-device-can-answer), with the published demo | **Real devices:** a cheap Android phone and an iPhone. Q-06 comes first |
| Q-08 | Does it work with a real graphics card, and in Safari on a new Mac? | Its browser checks, [on both](#what-only-a-real-device-can-answer) | **Real devices:** the Windows test computer, and a Mac |
| Q-09 | Can it keep up with 3D in 4K and film in 8K? These are release tests G1, V1, X1 and X2 | 10 minutes of 3D, 30 minutes of film, then both together | **A real device:** a computer that can play 8K, with a 4K screen. Somebody has to build the test page first |
| Q-10 | What does a new version of Go or of a browser break? | All of its checks every week, with the newest versions | A public repository, where GitHub's computers cost nothing |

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
| In which order does Go start packages that don't need each other? | In the order of its linker, which isn't the order in Go's specification | [EXP-051](https://github.com/gav4you/Golang-Development-Project/blob/b08c1e3a11dd64f2be4a9dc913b91beda7d062d3/lab/experiments/EXP-051-start-up-order) |
