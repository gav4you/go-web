# WEB-009 Who tells somebody about their mistake?

| | |
|---|---|
| **Question** | When somebody who starts with Go Web makes a usual mistake, does anybody tell them what it is? |
| **Answer** | For 80 of 96 mistakes, yes. For four more, the message doesn't help. Nobody tells seven, and the other five make no difference. On the first day, nobody told 28. Five of the seven are new here: a password in page code, which every visitor can read, and three that somebody makes who adds a second page |
| **Evidence** | Level 2: a small project with one mistake at a time, in Chrome 159 on Linux. Without a mistake it has to work, and does |
| **Decision** | The guide has to say that everybody can read what page code uses, and which line keeps a package on the server: gap 27 of the [coverage page](../../COVERAGE.md#what-to-close-first). When two computers of a team make other files from the same code, `goweb` has to say why: gap 28. Whoever adds a second page has to hear of it when the two mix: gap 29. The first 82 mistakes were gap 14, which has closed. All of them run whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 30 December 2026 |
| **Next** | Q-04 |

People who write Go are used to a compiler that finds a misspelled name. In a page, much of what can be misspelled
is a text: the id of an element, an event, a key. This asks who notices then.

## Prediction

Nobody wrote one down before the first look, which was at 90 mistakes by hand. The mistakes here are those, and
what they should name was written before this program ran. The last fourteen came on 30 December, with three more
questions: can visitors read what only the server should know, does everybody in a team get the same files, and what
happens when somebody adds a second page?

## Test

[The project](_site) is a page with a shopping list, made in the way that the guide describes: a form, a button that
asks the server for a price, and a server. `go run .` makes one [mistake](mistakes.mjs) after the other in it. There
is at least one for each step of the guide, for each part of an action, and for most of what page code can ask for.

Then it does what the maker would do: it runs `goweb build` and `go build`, starts the server, opens the page in
Chrome, writes something into the list, and asks for the price. It looks for the first one who says something:
`goweb build`, Go, the browser's console or the server. The message has to name the mistake, such as the misspelled
word. If nobody says anything, and the page doesn't do what its maker wanted, that counts as **nobody**. So does a
page that has the password in one of the files that it asks for.

One group adds a second page to the project, for notes, as somebody does who copies the lines of the first page and
forgets to change one of them. There, somebody writes a note on the second page, goes back, and looks whether the list
is still there. For the last group, somebody else has another computer. There, Go is 1.26, or git has written all
files again with the line ends of Windows, as it does there.

It needs Go 1.27 or newer, git, Node.js 24 and Chrome, downloads Go 1.26, and takes a minute.

## Result

With commit [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Mistakes | Told | Not what it is | Nobody | No difference |
|---|---|---|---|---|---|
| In the server | 13 | 11 | | | 2 |
| In the HTML | 11 | 7 | | 2 | 2 |
| In the list of actions | 20 | 20 | | | |
| In what page code asks for | 22 | 22 | | | |
| In Go | 16 | 15 | | | 1 |
| In what everybody can read | 3 | 1 | | 2 | |
| With a second page | 8 | 4 | 1 | 3 | |
| On another computer | 3 | | 3 | | |

[result.txt](result.txt) has all of them, and `go run . -v` prints what is said.

- **Nobody tells that `.Head` is forgotten,** because then nothing of Go Web is in the page. The guide does: when the
  message about the missing part appears and the console is empty, `.Head` isn't there.
- **Nobody tells that visitors can read a password.** The server and the page can use the same packages, and that is
  what Go Web is for. But when page code uses the shop's name, and that stands in one struct with the address of the
  database, the whole struct is in the page's JavaScript, with the password. The same is true for a map. Variables and
  constants that page code doesn't use stay out of it.
- **Two pages can mix, and nobody tells.** In the server's code, a page has three lines of its own: one gets it by its
  name, one puts its `.Head` into the HTML, and one its `.Body`. Whoever copies them for a second page and forgets a
  name gets `.Head` of one page with `.Body` of the other. Then the page only says that a part of it is missing, which
  is the message for a file that got lost. Worse is the name that `Body` gets for what the page saves. If both pages
  have the same one, each takes the place of what the other has saved, so the shopping list is gone when somebody comes
  back from the notes.
- **A second page needs the same command.** When it has a comment for `go generate` of its own, the second command
  forgets the first page, and the server says `there is no page "list", only ["notes"]`. That is true, but not what the
  mistake is, and the guide doesn't say how to build two pages.
- **On another computer, the message doesn't help.** The same page code can become other files there. Page code gives
  the answers of the Go that translated it, and `strings.ToUpper` knows the letters of Unicode 17 with Go 1.27, and
  those of Unicode 15 with Go 1.26. It also has a text from `//go:embed` as it is, and git writes other line ends into
  it on Windows. In both cases `goweb build --check` says that the files don't fit, and to run `goweb build`, which
  their maker just did. Then the other computer says the same.
- **A `goweb` that was installed before Go was updated** breaks off with `panic: cannot decode "encoding/json", export
  data version 5 is greater than maximum supported version 2`. With `go tool goweb`, as in the guide, that can't happen.

### What changed

On 25 December, with [36ab7f7](https://github.com/gav4you/go-web/commit/36ab7f7), 45 of the first 82 were told, 4 not
clearly, and 28 by nobody. A browser by itself tells none of those 28, so a page made by hand isn't better there. But
somebody could know them, and since [8d13957](https://github.com/gav4you/go-web/commit/8d13957) somebody tells:

| Who | What, for example |
|---|---|
| `goweb build` | An event called `clik`: "no browser has an event "clik". Is it "click"?" A key called `Esc`, a time limit of 5, `checked` with the value `false`, text for `Post` that isn't JSON |
| The browser's console, on the maker's own computer | `SetText` for a field, two elements with one id, a button that also sends its form, a field without a name. Visitors never download the file that looks for these |
| The server | Page code that was changed after the last `go generate`, and data with a field that JSON leaves out |

And `println` works now. It writes into the browser's console, which is how most people look for their first mistake.

### How others keep a secret on the server

| | |
|---|---|
| [Next.js](https://nextjs.org/docs/app/guides/environment-variables) | "Non-`NEXT_PUBLIC_` environment variables are only available in the Node.js environment, meaning they aren't accessible to the browser" |
| [Vite](https://vite.dev/guide/env-and-mode) | "`VITE_*` variables should not contain sensitive information such as API keys" |
| [SvelteKit](https://svelte.dev/docs/kit/server-only-modules) | A file or a folder has `server` in its name. Code for the browser that needs it, also indirectly, is an error |
| Go Web | The line `//go:build !js` at the top of a package's files does the same. When page code uses such a package, `goweb build` refuses and names it. The guide doesn't say so |

## What this doesn't show

- What people really do. No stranger has tried the guide yet: Q-04. These are the mistakes that we could think of.
- Whether they understand the messages.
- Mistakes that no program can know, such as the wrong text.
- Firefox and Safari, whose consoles say the same in other words.
