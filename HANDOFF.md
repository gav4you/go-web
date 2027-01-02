# Handoff

For whoever goes on with Go Web and knows only this repository. Written on 1 and 2 January 2027.

**Checked** means that I ran it or read it at its source on one of these days. **Remembered** means that it comes
from my notes or from somebody else's text, and nobody has looked again.

- [In short](#in-short)
- [What to do first](#what-to-do-first)
- [What is finished, and how it was tested](#what-is-finished-and-how-it-was-tested)
- [What is open, in this order](#what-is-open-in-this-order)
- [Building and testing](#building-and-testing)
- [Branches and pull requests](#branches-and-pull-requests)
- [Decisions, and why](#decisions-and-why)
- [Traps](#traps)

## In short

Go Web turns the page code of a website from Go into small JavaScript modules, without WebAssembly. A Go
server gives out ordinary HTML, and [README.md](README.md) shows how somebody uses it.

- **[Pull request 6](https://github.com/gav4you/go-web/pull/6) is the work in progress.** Its branch is
  `claude/go-web-next`, and this file is on it. `main` doesn't have any of it yet.
- **All Go tests pass** on Linux with Go 1.27.5 and 1.26.5, for the code of this commit. Checked.
- **Most browser checks have passed, and the rest have a repair.** The last full run that I have read is
  [the one of a7fe0ee](https://github.com/gav4you/go-web/actions/runs/53294323018). What failed there has a repair here, and
  [this table](#in-which-browsers-the-checks-passed) says which of these were tried. The push of this version started the next
  full run.
- **Nothing is released.** There is no tag, and nobody has tried it on a real phone.

**Only the owner merges, tags, publishes or deletes a branch.** Ask for a yes each time, and for each
pull request by itself. The repository is public, so everything in it can be read by anybody.

## What to do first

1. Open [pull request 6](https://github.com/gav4you/go-web/pull/6) and read the checks of its newest commit. The slow
   ones are two emulated phones and Safari, which take one to two hours.
2. For each job that failed, read the lines that begin with `failed` in its log, and repair the cause.
   [Traps](#traps) says what has misled me. If several fail, use the
   [short way](#a-few-checks-on-github) to try a repair, and push to the pull request once at the end.
3. When all of them pass, ask the owner whether to merge it. Then go on with
   [what is open](#what-is-open-in-this-order).

## What is finished, and how it was tested

All of this is in pull request 6. `main` has none of it.

| What | Where | How it was tested |
|---|---|---|
| Ordinary Go in page code: interfaces, `fmt`, generic code, `defer`, goroutines, and about 50 more packages | [`platform/emit`](platform/emit) | Go tests. 21 tables with 6.3 million cases, equal to native Go in Node.js (remembered, from an earlier commit). In browsers, the checks whose names begin with `same` compare them again |
| Repairs of every silent mistake that was known in `main` | The text of pull request 6 names them | One small page for each of 46 mistakes, none wrong (remembered) |
| A warning when a password or a key gets into a page | [`secrets.go`](platform/emit/secrets.go) | Go tests |
| Addresses and Back, files, canvas, pages without a connection, long calculations beside the page | [`platform/web`](platform/web), [`platform/pages`](platform/pages) | Checks `address`, `requests`, `canvas`, `offline`, `jobs` |
| Dragging, dropping files, pasting, menus of the right button, sizes, where somebody tapped | [`platform/web`](platform/web) | Check `events` |
| An editor with bold text, lists, headings and links | [`platform/web/rich`](platform/web/rich) | Check `editor`. Go tests with random texts, also that nothing harmful gets through |
| Dialogs, location, notifications, sharing, clipboard, printing, whole screen, saving a file, other tabs | [`platform/web/device`](platform/web/device), `ShowDialog` in [`web.go`](platform/web/web.go) | Check `device`. Where a browser would ask the visitor, the check answers in its place. So nobody has seen the real questions |
| A WebSocket that connects again by itself | [`platform/web/socket`](platform/web/socket) | Check `device`, and a Go test |
| How far an upload is: `Upload` | [`web.go`](platform/web/web.go) | Check `requests` |
| Changing a list in place by key: `Arrange` | [`web.go`](platform/web/web.go) | 5,000 random lists in a Go test, and check `live` |
| A page that several people use at the same time | [`live.go`](platform/internal/conform/live/live.go) | Check `live`: notes that one person adds, moves or removes show for the other, the focus stays, and the page connects again after the connection was lost |

### In which browsers the checks passed

Checked in the logs of GitHub. "Full run" is [the run of a7fe0ee](https://github.com/gav4you/go-web/actions/runs/53294323018), and the
single tries came later, on `claude/go-web-quick`.

| Where | Full run | What failed, and whether its repair was tried |
|---|---|---|
| Go on Linux, Windows and macOS, and the import into another project | Passed | |
| Chromium 83 and 86, Firefox and WebKit on Linux | Passed | |
| Chrome, Edge and Firefox on Windows | Passed | |
| WebKit and Safari on macOS | Passed | |
| Android 15 and 17, emulated | Passed | |
| Chromium, Linux | All but one | `events`, where the check opened a window with a click of a script, which a browser only allows for a moment after a real one. It really clicks now, and passed 20 times |
| Firefox 79 | All but one | `offline-rules`. This Firefox doesn't always say what has become of a service worker, so `offline.js` asks anew. `offline-rules` and `offline-tabs` passed 90 times each |

To look for what fails seldom, I also ran everything four times in Chromium, Firefox and WebKit, and repeated single checks. That found two
mistakes in Go Web, and both are repaired:

- An element told an action for `resize` the same size twice, and a page that draws anew then lost what somebody had drawn in between. About one
  in 50 tries of `canvas` failed, and none of 300 since then.
- Among several tabs, Firefox gives a page a service worker that has left because of another tab. That page wasn't kept. About one in 30 tries
  of `offline-tabs` failed, and none of 240 since then. `ready` in `offline.js` says what else browsers don't tell.

### Checks that ask for less than before

I changed these because I took the browser, and not Go Web, for the cause. They deserve a second look.

| Check | Browser | What it no longer asks for |
|---|---|---|
| `swap-back-turbo`, `swap-late-turbo` | Firefox, WebKit, Safari | Going back to a place inside of a page (`#low`) with Turbo. I saw the browser and Turbo do it wrong, and concluded that page code has no part in it |
| `html` | Android | That the page stays where it is when a new field takes the place of the one with the focus. I think that the keyboard moves it, but haven't proved that |
| `device` | Android | Where the cursor is after a tap on a button |
| `events` | Android | A click with Ctrl, and a link to another window |
| `offline-login` | WebKit on macOS | Everything, as in Safari: there the system asks for the password, and not the page |
| `events` | Android | Hearing that the window has another size, because nobody can change that of a phone |
| `turns-stop` | Android 15 | The line of a call without an end. Its Chrome 124 only says in which function that is |
| `early` | WebKit from Playwright | A link to a download, because this WebKit shows the file as a page |
| `offline-cached` | WebKit, Safari | That a copy has the newest style sheet on the same day. README.md says so |
| `canvas` | Screens where one pixel of a page is no whole number of pixels | Equal edges. One number in 500 may differ |

## What is open, in this order

1. **The checks of pull request 6**, as above.
2. **Merging, each on a yes of its own:** 6, then 4, then 5, then 3.
   See [Branches and pull requests](#branches-and-pull-requests).
3. **Bringing [`evidence/STATUS.md`](evidence/STATUS.md) up to date.** It shows a run of 27 December, from before pull
   request 2. `node evidence.mjs` in [`qa`](qa) writes it from the results of a run on `main`.
4. **A first version.** Projects that use Go Web depend on a commit, because there is no tag. The module is
   in a folder, so the tag has to be called `platform/v0.1.0`, not `v0.1.0`. This needs the owner's yes.
5. **A real phone.** All phones so far were emulated ([Q-07](lab/QUESTIONS.md#next)).
6. **What the first outside website met.** [`lab/NOD.md`](https://github.com/gav4you/go-web/blob/claude/nod-field-report/lab/NOD.md) on the
   branch `claude/nod-field-report` lists it. This is what has become of its points:

   | Point of NOD.md | State |
   |---|---|
   | What `main` lacks for the page: news from the server, where somebody tapped, `Remove`, `MoveBefore`, `Arrange`, `Reveal`, `Match`, files, pasting, `Select` | All in pull request 6 now, also `Arrange` and `Select`, which weren't in e7c5546 |
   | Go that `main` refuses | All in pull request 6 |
   | An example for buttons in a list that changes | In README.md, under "Clicks, keys and dragging" |
   | The failed checks | See the table above. Its sentence that nobody has looked for the causes is out of date |
   | `go test ./emit` takes 114 seconds | 79 to 105 seconds on four processors. Its parts run at the same time now |
   | The README doesn't say that `Open` has to be a named function | It does now, under "Page code" |
   | The same page is 13% larger than with `main` | **Open.** Nobody has looked which pieces could be left out |
   | No tag, no real phone | **Open**, see 4 and 5 |

7. **What page code still can't do:** sound and pictures from a camera while they are recorded, messages that come
   when the page is closed, and the bytes of a chosen file. Of Go's library, `reflect`, `text/template`,
   `encoding/xml` and `flag` are missing. [`platform/emit/README.md`](platform/emit/README.md) has the whole list.
8. **How often a check fails.** Each ran once per try. The goal is 300 times in a row ([Q-02](lab/QUESTIONS.md#next)).

## Building and testing

You need Go 1.26 or newer, and Node 24 for the browser checks only.

### Go

```sh
cd platform && go vet ./... && go test ./...        # about two minutes, most of it in ./emit
cd examples/landing && go generate ./... && go test ./...
cd lab && go test . && go run . check               # the records and links of the lab
```

Run the second line after every change of the translator or of a `.js` file in `platform`, and commit what it
writes. Otherwise `TestStaticIsNew` fails.

### Browsers on your computer

```sh
cd qa
npm ci --ignore-scripts
npx playwright install chromium                     # or firefox, webkit
node run.mjs --browser chromium --only editor,live  # checks whose names begin like this
```

The beginning of [`run.mjs`](qa/run.mjs) has all options. I had no browser on my computer, so all results above are from
GitHub.

### All checks on GitHub

[`go-web-platform.yml`](.github/workflows/go-web-platform.yml) runs with each push to a pull request: Go on three systems,
eight browsers on computers, two old ones and two phones. A new push stops the run before it. Files in `lab` alone
start only [`lab.yml`](.github/workflows/lab.yml).

### A few checks on GitHub

The branch `claude/go-web-quick` has one more workflow, `.github/workflows/quick.yml`. It runs only the browsers and checks in
its `matrix`, with each push, in a few minutes. To use it, merge your work into that branch, edit the `matrix`, and push.
For Safari, take `macos-15-intel` and the step `sudo safaridriver --enable` from `go-web-platform.yml`. Never merge that branch:
it also has a check called `probe` and changes that only print more.

## Branches and pull requests

Checked on 1 January 2027.

| Branch | What it is | What to do with it |
|---|---|---|
| `main` (d6fc5fc) | Pull request 2 is in. In its run, one check of a film failed in WebKit on a Mac, and passed when that job ran again | |
| `claude/go-web-next` | **[Pull request 6](https://github.com/gav4you/go-web/pull/6)**: everything above | Merge it first |
| `claude/project-thread-1i5e5x` (208fe1c) | **[Pull request 4](https://github.com/gav4you/go-web/pull/4)**: twelve experiments that ask where pages fail. All its checks pass; two jobs needed a second try | Second. It has no conflict with 6. Its expected results are those of an older version, so some may have to be recorded again. Nobody has tried that |
| `claude/project-thread-et8f4t` (bdf1524) | **[Pull request 5](https://github.com/gav4you/go-web/pull/5)**: comparisons with Go on 122,771 pages. Five of its jobs failed, and it changes only the lab | Third. It has conflicts with 6 in `compare.go` and `site/run.js` of `lab/experiments/WEB-001-random-pages`. In a trial I took the files of 6 |
| `claude/project-thread-trzli3` (f6c88a5) | **[Pull request 3](https://github.com/gav4you/go-web/pull/3)**: how much of a large app could run | Last. Its base is the branch of 4, so change that to `main` first. It has conflicts with 4 in `lab/COVERAGE.md` and `lab/QUESTIONS.md`, where both have added lines |
| `claude/nod-field-report` (ee448b3) | `lab/NOD.md`, without a pull request | Somebody else's. It merges without a conflict |
| `claude/go-web-quick` | For trying single checks | Not for merging. It can go when 6 is merged, if the owner says so |
| `claude/project-thread-p3truf` | Pull request 2, merged | Nothing |
| `try-webkit` | Experiments of 25 December | Nothing that I know of needs it |

Use a merge commit and don't squash: later branches stand on the commits of earlier ones. A push to `main` also copies the
repository into the public [Golang-Development-Project](https://github.com/gav4you/Golang-Development-Project), so never change
it there.

## Decisions, and why

- **Refuse, never guess.** What the translator can't do exactly stops the build with a message. A wrong answer without
  a message is the worst mistake, and comes before everything else.
- **Native Go decides what is right.** A browser check records what page code did, and `platform/internal/replay` does the
  same steps in native Go. So a new feature needs a small page in `platform/internal/conform`, its line in `replay/main.go`, and
  a check in `qa/checks`.
- **A page only gets what it uses.** The marks `//goweb:if` and `//goweb:end` in the `.js` files cut out the rest, and
  `TestAdapterParts` in `platform/emit/load_test.go` has to know each part.
- **The editor sends text that Go cleans again.** `rich.js` cleans what people paste, but a browser can send a server
  anything, so call `rich.Clean` there, too. Both parts do the same, and a test compares them.
- **The editor uses `execCommand`.** It is old, but all browsers have it, and it keeps their own undo.
- **`Upload` uses `XMLHttpRequest`**, because `fetch` doesn't say how much has gone out.
- **`device`, `rich` and `socket` are packages of their own**, so `web` stays small, and pages without them pay nothing.
- **One processor stays free for the page** while jobs run. On computers with two, pages stood still.
- **Tests for page code wait for goroutines that come back from the system**, not only for those that Go shows as running.
  Otherwise an action that printed something sometimes looked finished too early. See `platform/web/webtest/turns.go`.

## Traps

- **A check that fails once has failed**, also when `once more, alone` passes. The log shows both.
- **Don't switch a check off to make it pass.** Where one asks for less, say why beside it, and in the table above.
- **Playwright's WebKit forgets what it keeps** in an ordinary profile. Checks of pages without a connection ask for a profile
  on disk with `keeps: true`. On a Mac, it can still give a service worker an old file.
- **Among several tabs, Safari doesn't always tell that a service worker is activated.** `offline.js` goes on when it's activating.
- **Safari scrolls to a new field with the focus, also with `preventScroll`**, unless its place was asked for right after. See
  `keeping` in `web.js`.
- **A click on a button doesn't give it the focus** in Safari on a Mac.
- **Firefox gives a script's `ClipboardEvent` no data**, so the checks put their own into it.
- **Chrome drops the space behind a word** when a paste takes its place. See `behind` in `rich.js`.
- **Places on a page can have parts of a pixel.** Round them before you compare, above all on phones.
- **All pages of Playwright's Firefox share one mouse.** When several checks press at the same time, one page can hear where
  the mouse of another one is, mostly on Windows. `takesTurns` in `qa/lib.mjs` gives the mouse to one page at a time.
- **In Firefox, a page can get an answer from a service worker before it knows that there is one.** `offline.js` waits for that.
- **Safari's driver can stop to answer.** `qa/safari.mjs` gives up after 150 seconds and names the command. Before, a whole run
  could hang on it.
- **Without an answer, Safari asks for a WebSocket once more by itself**, and the page never hears of the first try.
- **An emulated phone is slow.** One press takes two seconds, so short waits in a check run out before it.
- **SVG links have no `click()`**, and their `href` is an object.
- **A program of `internal/grid` didn't end once** before Firefox 79 began, and some 850 more runs of these programs did. Now it's stopped
  after ten minutes, and says where it stood.
- **Go itself can crash or hang when it recovers.** Both faults depend on where the stack of a goroutine is and how large. So the
  workflow and `internal/grid` set `GODEBUG=gcshrinkstackoff=1`, and `room` in `webtest` and `internal/grid/native` makes the stack large first.
  - On some newer processors, Windows needs more room below the stack than Go leaves, and the program ends with `exception dispatched below
    goroutine stack bottom`. It is an open [issue of Go](https://github.com/golang/go/issues/81238). Of GitHub's computers, the few
    with an Intel Xeon 6973P-C do that. A goroutine that a page starts itself can't get `room`, so on Windows the workflow changes
    one number in the Go that it has just installed. On two such computers `internal/grid` failed every time without that, and never with it.
    Take the step away when the issue is closed.
  - When a function panics, then `defer f()` runs with an `f` that is nil, and the stack moves before somebody recovers, Go 1.27.5 recovers
    for ever, or ends with `bad recovery` or a segmentation fault. This program of a few lines does that every time: a goroutine that calls
    `func() { defer func() { large(); recover() }(); var f func(); defer f(); panic("first") }()` twice, where `large` needs 64 KB of
    stack. I found no issue of Go about it, and haven't reported it.
- **A difference from native Go can come from the Go side.** Two have: `webtest` gave up on a goroutine that printed into a full pipe, and
  it didn't expect a browser to do in one step what Go does in two. Both are repaired, and have a test in `webtest`.
- **A check with a fast clock can be too fast for a slow computer.** See `hurry` in `qa/checks/news.mjs`.
- **On Windows, paths have `\`** and the time zones come from Go, not from the system. Macs with Intel need more than twice as long
  as Linux for the Go tests, hence the limit of 12 minutes.
- **JavaScript files have no comments behind code.** `TestComments` refuses them.
- **After a merge, GitHub can show a conflict that git doesn't have**, when two branches have joined more than once. Merge `main` into
  the branch on your computer, and push that.
