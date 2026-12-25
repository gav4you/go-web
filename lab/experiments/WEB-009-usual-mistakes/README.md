# WEB-009 Who tells somebody about their mistake?

| | |
|---|---|
| **Question** | When somebody who starts with Go Web makes a usual mistake, does anybody tell them what it is? |
| **Answer** | For 44 of 82 mistakes, yes. 5 are told, but not what they are. Nobody tells 28, and most of those would be easy to notice |
| **Evidence** | Level 2: a small project with one mistake at a time, in Chrome 159 on Linux. Without a mistake it has to work, and does |
| **Decision** | Tell what `goweb build` or the page can know. That is gap 14 of the [coverage page](../../COVERAGE.md#what-to-close-first). This runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 25 December 2026 |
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

| | Mistakes | Told | Told, but not what it is | Nobody | No difference |
|---|---|---|---|---|---|
| In the server | 13 | 8 | 1 | 2 | 2 |
| In the HTML | 11 | 2 | 1 | 6 | 2 |
| In the list of actions | 20 | 12 | | 8 | |
| In what page code asks for | 22 | 11 | | 11 | |
| In Go | 16 | 11 | 3 | 1 | 1 |

[result.txt](result.txt) has all of them, and `go run . -v` prints what is said.

What is told is mostly told well: with the file and the line, or with the name of the element or the action. A
browser by itself tells none of the 28 others, so a page made by hand isn't better there. But somebody could:

- **`goweb build` knows it.** An event called `clik`, `onclick` or `Click`. A key called `Esc` or `escape`, or a comma
  between two keys. A time limit of 5, when somebody thinks of seconds: at home the answer comes in time, and on a
  slow connection never.
- **The page can see it when it opens.** `Form` has the id of something that isn't a form. Two elements have the id
  of an action, and only the first one works. An action waits for a click on the button of a form, and the browser
  sends the form as well.
- **The page can see it when it is asked.** `SetText` or `Empty` for a field do nothing that anybody sees, while
  `SetValue` for a text is told. `SetValue` does nothing for a box, and empties a list of choices that doesn't have
  the value. `SetAttr` with `checked` or `disabled` and the value `false` switches them on.
- **`go generate` was forgotten.** The page goes on with the old code, and nobody says so. `goweb build --check` does,
  if somebody runs it.

Five messages don't help the reader:

- Without `.Body`, the console says `Cannot read properties of null (reading 'textContent')`.
- For `fmt.Println`, `goweb build` advises to join strings with `+`, and for `println` and `time.Now` it advises
  nothing. Printing something is how most people look for their first mistake, and page code has no way to do it.
- When the page's code stands in the server's own package, `goweb build` only complains about the missing folder
  `static`.

If `.Head` is forgotten, nothing of Go Web is in the page, so nobody can tell. The guide could: when the message about
the missing part appears and the console is empty, `.Head` isn't there.

## What this doesn't show

- What people really do. No stranger has tried the guide yet: Q-04. These are the mistakes that we could think of.
- Whether they understand the messages.
- Mistakes that no program can know, such as the wrong text.
- Firefox and Safari, whose consoles say the same in other words.
