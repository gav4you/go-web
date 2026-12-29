# WEB-009 Who tells somebody about their mistake?

| | |
|---|---|
| **Question** | When somebody who starts with Go Web makes a usual mistake, does anybody tell them what it is? |
| **Answer** | For 74 of 82 mistakes, yes. One is told, but not what it is, and nobody tells two. The other five make no difference. On the first day, nobody told 28 |
| **Evidence** | Level 2: a small project with one mistake at a time, in Chrome 159 on Linux. Without a mistake it has to work, and does |
| **Decision** | Nothing more to repair. This was gap 14 of the [coverage page](../../COVERAGE.md#what-has-closed), and it runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
| **Next** | Q-04 |

People who write Go are used to a compiler that finds a misspelled name. In a page, much of what can be misspelled
is a text: the id of an element, an event, a key. This asks who notices then.

## Prediction

Nobody wrote one down before the first look, which was at 90 mistakes by hand. The mistakes here are those, and
what they should name was written before this program ran.

## Test

[The project](_site) is a page with a shopping list, made in the way that the guide describes: a form, a button that
asks the server for a price, and a server. `go run .` makes one [mistake](mistakes.mjs) after the other in it. There
is at least one for each step of the guide, for each part of an action, and for most of what page code can ask for.

Then it does what the maker would do: it runs `goweb build` and `go build`, starts the server, opens the page in
Chrome, writes something into the list, and asks for the price. It looks for the first one who says something:
`goweb build`, Go, the browser's console or the server. The message has to name the mistake, such as the misspelled
word. If nobody says anything, and the page doesn't do what its maker wanted, that counts as **nobody**.

It needs Go 1.26 or newer, Node.js 24 and Chrome, and takes 45 seconds.

## Result

With commit [d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf):

| | Mistakes | Told | Told, but not what it is | Nobody | No difference |
|---|---|---|---|---|---|
| In the server | 13 | 11 | | | 2 |
| In the HTML | 11 | 7 | | 2 | 2 |
| In the list of actions | 20 | 20 | | | |
| In what page code asks for | 22 | 22 | | | |
| In Go | 16 | 14 | 1 | | 1 |

[result.txt](result.txt) has all of them, and `go run . -v` prints what is said.

- **Nobody tells that `.Head` is forgotten,** because then nothing of Go Web is in the page. The guide does: when the
  message about the missing part appears and the console is empty, `.Head` isn't there.
- **`time.Now().String()`** is refused as "page code can't use (time.Time).String". That doesn't say how a page gets the
  time.

### What changed

On 25 December, with [36ab7f7](https://github.com/gav4you/go-web/commit/36ab7f7), 45 were told, 4 not clearly, and
28 by nobody. A browser by itself tells none of those 28, so a page made by hand isn't better there. But somebody
could know them, and since [8d13957](https://github.com/gav4you/go-web/commit/8d13957) somebody tells:

| Who | What, for example |
|---|---|
| `goweb build` | An event called `clik`: "no browser has an event "clik". Is it "click"?" A key called `Esc`, a time limit of 5, `checked` with the value `false`, text for `Post` that isn't JSON |
| The browser's console, on the maker's own computer | `SetText` for a field, two elements with one id, a button that also sends its form, a field without a name. Visitors never download the file that looks for these |
| The server | Page code that was changed after the last `go generate`, and data with a field that JSON leaves out |

And `println` works now. It writes into the browser's console, which is how most people look for their first mistake.

## What this doesn't show

- What people really do. No stranger has tried the guide yet: Q-04. These are the mistakes that we could think of.
- Whether they understand the messages.
- Mistakes that no program can know, such as the wrong text.
- Firefox and Safari, whose consoles say the same in other words.
