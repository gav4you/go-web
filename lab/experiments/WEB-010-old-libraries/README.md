# WEB-010 Does a page still work next to a library that changes the browser's own functions?

| | |
|---|---|
| **Question** | Some libraries replace functions that belong to the browser, such as `Array.from`. Does page code still give Go's results next to them, and if it doesn't, is the visitor told? |
| **Answer** | Yes. Nothing goes wrong next to any of eleven libraries since [097766d](https://github.com/gav4you/go-web/commit/097766d). With the version before, no form worked next to Prototype, and next to Prototype and older versions of MooTools a new list from `make` held `undefined` instead of zeros. The visitor heard nothing of most of it |
| **Evidence** | Level 2: 28 small programs with Go's own results, a form, and the pages of WEB-002, in Chrome 159 on Linux |
| **Decision** | Go Web does without the few functions that these libraries replace. This experiment runs whenever the platform changes, so that it stays so |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
| **Next** | Q-29 |

Before 2010, browsers could do little, and some libraries added what was missing to the browser's own objects. Two
of them are still on about 7 of 1,000 websites (W3Techs, September 2026):
[MooTools](https://w3techs.com/technologies/details/js-mootools), which came with Joomla, and
[Prototype](https://w3techs.com/technologies/details/js-prototype), which came with Magento 1. Since then, the
language got functions with the same names and other meanings. Whoever adds a page with Go Web to such a website gets
the library's functions, not the browser's.

[ordinary.yml](../../../.github/workflows/ordinary.yml) repeats this whenever the platform changes, and it fails if
anything goes wrong.

## Prediction

Written on 25 December 2026 at 15:27 UTC, after reading `runtime.go` and `web.js` of
[36ab7f7](https://github.com/gav4you/go-web/commit/36ab7f7), and before the first run:

| Library | Prediction | What came out |
|---|---|---|
| Prototype 1.6.0.3 | Wrong without a message: the least and the most of several values, a new list, JSON of arrays | The first two. JSON is right, and no form works |
| Prototype 1.7.3 | Wrong without a message: a new list | Yes, and no form works |
| MooTools 1.4.5 | Wrong without a message: a new list | Yes. Fields that the browser fills in again after Back are lost, too |
| MooTools 1.6.0 | Right | Yes |
| All others | Right | Yes |

Nobody had written down a prediction for Sentry, which came later. The three results that the prediction missed are
all in `web.js`. Reading had only looked for functions of the language there, and not for those of the page.

## Test

`go run .` downloads eleven libraries, and checks that they are the files that it knows. Then every page loads one of
them before anything else:

1. **28 small programs** calculate what pages often do: lists, maps, texts, numbers, JSON. Go runs the same programs,
   and the page has to show the same. They are in [_site/programs](_site/programs/programs.go).
2. **A page with a form** asks the browser for most of what page code can ask for. It hears what somebody types,
   sends the form, shows the answer in new elements, moves the focus, and remembers it all for the next visit.
3. **The pages of [WEB-002](../WEB-002-ordinary-pages)** that work alone, and its test apps, each also made by hand.

What the test itself does in a page has functions of its own, which no library can change.

**The case that has to come out right** is the same page without a library. If it doesn't, the test stops. And the page
made by hand has to work next to the library, or else its result doesn't count.

With `-update`, it also asks about libraries that we don't know: it notes each function of the browser that the
programs and the form call, replaces one after the other by a function that does nothing, and looks who notices.

It needs Go 1.26 or newer, Node.js 24, Chrome and the network, and takes about four minutes, and six with `-update`.

## Result

Since [097766d](https://github.com/gav4you/go-web/commit/097766d), all 28 programs, the form, and all 53 ordinary pages
and test apps work next to all eleven libraries. [result.txt](result.txt) is from
[d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf).

With [36ab7f7](https://github.com/gav4you/go-web/commit/36ab7f7), three of them made results wrong. All of these pages
work next to them when they are made by hand:

| Next to | 28 programs and a form | 51 ordinary pages and test apps |
|---|---|---|
| jQuery 3.7.1, core-js 3.52.0, babel-polyfill 6.26.0, es6-shim 0.35.8, zone.js 0.16.4, Sentry 11.29.0, Sugar 1.4.1, MooTools 1.6.0 | All were right | All worked |
| MooTools 1.4.5, with its old names | **5 were wrong, and nobody was told.** 3 stopped with a message | **1 failed, and nobody was told** |
| Prototype 1.7.3 | **6 were wrong, and nobody was told.** 3 stopped with a message | **9 failed, and nobody was told** |
| Prototype 1.6.0.3 | **8 were wrong, and nobody was told.** 3 stopped with a message | **10 failed, and nobody was told** |

### Why they were wrong

| Function | What the libraries do with it | What page code did with it |
|---|---|---|
| `Array.from` | Prototype and MooTools up to 1.5 leave out the second argument, and so does MooTools 1.6 in its version with the old names | `make([]int, 3)` asked for three zeros, and got three times `undefined`. So 0 was shown as `undefined`, `!list[0]` was `false`, and a text started with "undefined". Arrays of records were made in the same way. When a whole number was added to one of them, page code noticed, and stopped with a message. With a fraction it didn't |
| `Array.prototype.reduce` | Prototype 1.6.0.3 gives back the whole list | `min(3, 1, 2)` was "3,1,2" |
| `Element.prototype.remove` | Prototype fails when the element has no parent | `web.js` called it for a field that it only puts into the page in old browsers. That was before the part that tells the visitor, so a form did nothing, without a word |
| `Event` | MooTools with its old names has an object of its own with this name | `web.js` couldn't tell the page's actions about fields that the browser had filled in again. The page went on without them |

## What this doesn't show

- A library that comes later. All of these are there before page code starts. A script with `async` can change the
  functions while it runs.
- Libraries that we didn't think of. The programs and the form call 113 of the browser's functions. If another script
  replaced one of them by a function that does nothing, nobody would hear of it for 37. Real libraries give something
  else rather than nothing, so there can be more.
- Firefox and Safari. The libraries do the same there, but nobody has looked.
- Whether the library still works. It should, because page code adds no global names and changes none of the browser's
  functions (measured once).

## What follows

This fails when more goes wrong than in [result.txt](result.txt), or when the visitor hears of less. When it's less,
`go run . -update` writes the new result.

To ask another copy of the platform, or only one library:

```sh
go run . -goweb DIR            # DIR has the folder platform
go run . -only Prototype
```
