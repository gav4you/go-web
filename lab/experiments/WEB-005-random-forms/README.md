# WEB-005 Does page code get every form exactly as the browser would send it?

| | |
|---|---|
| **Question** | Does page code get the fields of every form exactly as the browser would send them by itself? |
| **Answer** | Yes, for all 400 random forms in each browser, and for other ones in every run |
| **Evidence** | Level 3: random forms in Chrome 159 and Firefox 162 on Linux, and in Safari 27.2 on a Mac. Page code that forgets one value had to be noticed, and was |
| **Decision** | Nothing to repair. This runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
| **Next** | Q-14 |

The guide promises that page code gets a form "as the browser sends a form without page code", so that one
function can check it in the browser and on the server. HTML has many rules for that: which boxes and buttons
count, what happens to line ends, which fields are switched off, what a field without a name does. Nobody
remembers all of them, but every browser knows them.

## Prediction

Written after the first runs in Chrome and Firefox, and before the first one in Safari: Safari gives the same
answer. If a form differs there, it has a date, a colour or `dirname`, because browsers correct or add something
by themselves for these.

Before the first run in Chrome, nobody wrote one down.

## Test

`go run .` opens a page that makes 400 random forms, each of them twice. Then it presses the same button in both.
The first one goes out by itself, as HTML has always done it, and page code sends the second one with `PostForm`.
A server compares what arrives.

[forms.js](forms.js) makes the forms. They have up to ten fields of 23 types, lists, boxes, groups that are
switched off, buttons with and without a type, fields that belong to another form, names such as `__proto__`, `id`,
`a[]` and none at all, and values with line ends, half characters and signs of other languages.

**The case that has to come out worse** is page code that forgets the first value of each form. More than 30 of
40 forms have to be different then. The others had an empty value there.

Every run makes other forms. It prints the number that they come from, and `-seed` repeats them.

It needs Go 1.26 or newer, Node.js 24, and a browser, and takes half a minute for each. Firefox needs
geckodriver. Safari has to allow its driver, once, with `sudo safaridriver --enable`.

## Result

With commit [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Forms | The same | Page code that forgets a value |
|---|---|---|---|
| Chrome 159 | 400 | 400 | 37 of 40 are different |
| Firefox 162 | 400 | 400 | 36 of 40 are different |
| Safari 27.2 | 400 | 400 | 39 of 40 are different |

Earlier in the day, such forms in Chrome 93 to 111 and in Firefox 108 showed that browsers from before 2023 leave
out the button that was pressed. That is repaired since
[de668a6](https://github.com/gav4you/go-web/commit/de668a6), and the platform's own checks now ask old browsers,
too.

## What this doesn't show

- Files. Page code doesn't get them, and the guide says so.
- The order of fields with different names. Page code gets them by name, as Go's `url.Values` does.
- What people write. A program fills in the fields here.
- Forms that are sent before the page's code is there. [WEB-002](../WEB-002-ordinary-pages) has one of these.
