# WEB-012 How much of a large app could Go Web run today, and what is in its way?

| | |
|---|---|
| **Question** | Go Web wants to take the place of WebAssembly. How much of a large app that already runs as Go's own WebAssembly could it run today, and what is in the way of the rest? |
| **Answer** | A page could use 257 of the 2,483 functions of the app that we asked about, 10 of 100. What it accepts is right: 6,168 calls gave nothing wrong. 34 of 100 functions have nothing in their own code that is refused. Interfaces are in the way of 46 of 100, and one lock in start-up code stops 51 of 100. In the browser, three things are missing that no list had: answers in the middle of a function, code that pages share, and a mistake that stops only its own part of a page |
| **Evidence** | Level 2: one app, on Linux, with Go and with Go Web's JavaScript in Node.js. A mistake that the program puts into a small sample has to be found every time, and is |
| **Decision** | This app is the test for gap 8 from now on: run this again after each new part of Go, and the 10 and the 34 have to rise with nothing wrong. Gaps 16 to 18 are new on [the coverage page](../../COVERAGE.md#what-to-close-first) |
| **Repeat it** | `go run .` on Linux |
| **Date** | 26 December 2026 |
| **Next** | Q-28, Q-12 |

[WEB-004](../WEB-004-ordinary-go) asked Go's own tests and popular modules. Neither is an app. This asks one, with
forms, menus, dialogs, a text editor, a canvas and files to send. It is written in Go, runs in browsers as
WebAssembly, and its download is 1.7 MB after compression.

The app is private, so nothing here names its parts. The owner of this repository can give access to it, and to the
list of every refusal with its file and line. `_sample` is a very small app of the same kind, for everybody else.

## For whoever works on Go Web

This is what comes next:

1. **Get the app**, and repeat the numbers below:

   ```
   cd lab/experiments/WEB-012-large-app
   go run . -app DIR -run -out refused.txt ./cmd/…
   ```

   `DIR` is the app, and the last argument is the package that starts it. It takes about 40 seconds, writes nothing
   into `DIR`, and names every refused function in `refused.txt`. That file has the app's names in it, so it stays
   out of this repository.
2. **Practise on it.** Close what is missing, run this again after each step, and see the numbers rise with nothing
   wrong. The two tables under [Result](#result) say what opens most. The order is yours to choose.
3. **Connect Go Web to it.** The app asks the browser for everything through one Go interface, and one package
   behind that interface uses `syscall/js`. So Go Web needs a second package behind the same interface, and the rest of
   the app can stay nearly as it is. Begin with one small part of the app on a page of its own, and compare it with
   the same part as WebAssembly.

## Prediction

Nobody wrote one down before the first run, which breaks the lab's rule. So here is one for the next run, from the
tables below: with interfaces, 67 of 100 functions have nothing in their own code that is refused. A page can use
no more than 36 of 100, and only if start-up code may have a lock by then. With interfaces alone it is no more
than 19.

## Test

`go run . -app DIR` copies the app's own packages, and writes a page for each function that only names it. The
platform's answer says whether a page could use the function. Each refusal is counted where it stands: a
function's **own** code is refused, or only something that it **calls**, or start-up code of a package that it
needs.

With `-run`, each function that a page can use is called 24 times, with Go and with Node.js. The inputs are made from
the types of its parameters: texts with accents, emoji and HTML, numbers that are negative or too large, empty
lists, and structs filled with all of these. Everything that it returns is compared, and everything that it changed in
what it got.

**The case that has to fail** is in `go run .` without an app. It asks about `_sample`, whose answers are known for
each of its 11 functions. Then one letter of a function changes for Go alone, and this has to be found.

The features and their order are worked out as in WEB-004, so the numbers can be compared. It needs Go 1.26 or newer,
and Node.js.

## Result

[large-app.txt](large-app.txt) has the numbers for the app, with commit
[8d13957](https://github.com/gav4you/go-web/commit/8d13957) of [pull request 2](https://github.com/gav4you/go-web/pull/2).
[result.txt](result.txt) has the sample's.

| | Functions | Lines |
|---|---|---|
| In the 48 packages that don't use `syscall/js` | 2,483 | 32,314 |
| Nothing in their own code is refused | 842, 34% | 24% |
| A page can use them, with all that they call | 257, 10% | |

`main` accepts 848, and the version in this branch 843. The later ones refuse a few more places where Go leaves the
order open.

**What it accepts is right.** Of the 257 functions, 254 gave the same results as Go. The other three stopped at limits that
the guide names: texts that aren't valid UTF-8, and a float too large for an integer. Of 6,168 calls, 5,680 gave the same,
482 stopped in both, and 6 stopped only in Go Web.

### What opens most

Each line counts with those above it. The left table is about a function's own code, and the right one about what a
page needs to use it.

| Own code | Accepted | | With all that it calls | Accepted |
|---|---|---|---|---|
| Now | 34% | | Now | 10% |
| Interfaces | 67% | | Locks in start-up code | 22% |
| The rest of `strings`, `strconv`, `unicode`, `slices` | 81% | | Interfaces | 36% |
| Generic code | 85% | | The rest of `strings`, `strconv`, `unicode`, `slices` | 53% |
| `time` | 89% | | An order that Go leaves open | 59% |
| An order that Go leaves open | 91% | | `range` over functions | 63% |
| Pointers to numbers and texts, and assignments through them | 95% | | The same pointers | 68% |

- **Locks** look like the cheapest step. Five packages have six lines like `var x = sync.OnceValue(…)`. Page code has
  only one thread, so that is a function that remembers its result. But such a line stops every function of every
  package that imports it, 51 of 100 in all, also those that never use `x`. Alone, they bring a page from 10 to 22 of
  100, and interfaces alone bring it to 19.
- **Interfaces** are nearly always the app's own, with methods. An empty interface is in 25 functions, a type
  assertion with two results at some 20 places, and a type switch at 2.
- **Of the standard library**, these are used most: `strings.Cut` (70 functions), `strconv.FormatBool` (46),
  `strings.Builder` (37), `strings.IndexByte` (31), `slices.ContainsFunc` (28), `slices.Clone` (26),
  `slices.Contains` (18), `strconv.FormatFloat` (17), `slices.IndexFunc` (17), `strings.CutPrefix` (17),
  `utf16.Decode` (13) and `strconv.ParseFloat` (11).
- **Not needed at all:** `fmt`, `regexp` and `reflect`. An app that has to be small has avoided them already. Goroutines and
  channels stand only in the package that uses `syscall/js`, and `defer` in 9 other functions.

### Mistakes in Go Web that it showed

None makes a wrong answer. All of them cost somebody time.

| | Mistake | How to see it |
|---|---|---|
| 1 | Start-up code that a page never needs stops the page. A variable that is refused should only matter to pages that use it, if nobody can notice that it is missing | `clock.Text` in `_sample` |
| 2 | "… has no body in Go" stands next to "generic functions" for methods of a generic type. They have a body. 25 functions | Call a method of `type T[A any] struct{}` |
| 3 | "This assignment" and "an assignment to this" don't say what is wrong. The first is mostly a type assertion with two results (21 functions), and the second nearly always goes through a pointer to a number, a text or a slice (33) | `s, ok := v.(string)`, and `*p = 1` |
| 4 | `math.Round`, `IsInf`, `Inf`, `NaN`, `Min`, `Mod` and `Float64bits` are refused because "its result can differ in the last digit". Their results are exact in Go and could be in a browser. It is true for `Hypot`, `Sincos` and `Atan2` | A call of each |
| 5 | Pages don't share code. Two small pages that use the same 200 functions became two files of 41,589 bytes, and each has all 200. In an app with many pages, visitors download the common part again for each | Two pages that import one package |

### What the app needs from the browser

The app has 86 requests to the browser, and 34 more for drawing, writing and files. The coverage page knows much of what
Go Web lacks for them: the address and Back (gap 4), headers, DELETE and files (5), dates (6), where something is
and saying no to the browser (7), the canvas (10), several parts on one page (11), and the clipboard, scrolling and news
from the server (13). The app adds this:

| What | How the app uses it | Go Web now |
|---|---|---|
| **An answer in the middle of a function** | 27 of the 86 requests give one. A page could know some of these beforehand, such as the language and the address. Others change while the function runs: where an element is, what has the focus, whether a text fits, and on the canvas how wide a text is. The app puts a menu next to a button, measures it, and moves it if it doesn't fit, before anybody sees it | A function can only ask. The browser does it after the function has ended, and what an adapter returns is dropped. An answer can only come with a later event. So this needs a decision about the design, also about what such a call answers in a test with ordinary Go |
| **Writing with bold text, lists and pictures** | The app draws the text itself and gets every key, the place in the text, what is selected, words that somebody is still composing (Japanese, or any phone keyboard), and HTML from the clipboard | Fields only |
| **Elements in the middle** | It compares two trees and inserts, moves and takes out what differs. It takes over what the server has drawn | New elements only at the end of another one. Only all that is inside of an element can go |
| **Files that stay in the browser** | Choose or drop one, read a part of it, show it, make a picture smaller, take a picture out of a film, send it in parts with progress, and stop | None |
| **Parts that begin and end** | A dialog, a menu or an editor gets its keys, timers and requests when it opens, and all of them end with it | One list of actions for the page, and `Cancel` for each name |
| **A mistake in one part** | The part goes, and the others stay | The whole page stops |

An adapter can do some of this today, in JavaScript that somebody writes by hand. This app has no
such JavaScript, so for it these things have to be part of Go Web itself.

### Failed runs

- The first run counted 8 `init` functions as refused, because a page can't name them. Now they count as start-up code.
- The first comparison didn't build: it wrote `func() (nil)` for an empty function. That was a mistake in this program.

## What this doesn't show

- **Another app.** This is one app with rules of its own, such as no `fmt`. Others will need other things
  first.
- **That accepted functions are right with every input.** The inputs are made up. In a test, 36 small changes
  to the app's functions were made for Go alone, one at a time, and the comparison noticed 27. So about a quarter of
  such mistakes would get through.
- **The other 585 functions** whose own code is accepted, but that no page can use yet. Nobody has run them.
- **What the app would weigh.** What `main` could translate of a slightly older version, 7,771 lines, became 48,388 bytes
  after compression. If the rest is alike, the whole app is about 300 KB instead of 1.7 MB. That is a guess.
- **How fast it would be**, and anything in a real browser. No part of the app has run in one with Go Web.
- **The percentages are the most that a step can bring.** In `i.M(strings.TrimLeft(s, "a"))`, the platform names the
  interface and not `TrimLeft`. So behind a refusal there can be another one that nobody has seen.
- **Windows and Mac.** Nobody has tried.
