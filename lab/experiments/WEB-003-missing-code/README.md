# WEB-003 Does a visitor hear about it when something gets lost on the way?

| | |
|---|---|
| **Question** | If a page, its code or its data doesn't arrive, or arrives damaged, does the visitor hear about it within five seconds, and does it work when they try again? |
| **Answer** | Yes, in all 60 cases and in all three browsers |
| **Evidence** | Level 3: a small website with these accidents in Chrome 159 and Firefox 162 on Linux, and in Safari 27.2 on a Mac. A page without its messages had to come out as silent, and did |
| **Decision** | Nothing to repair. This runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
| **Next** | Q-29 |

A visitor can't tell a broken page from a slow one. So the lab asks that people are told within five seconds.
In the morning, a page whose code didn't arrive said nothing at all, as
[EXP-054](https://github.com/gav4you/Golang-Development-Project/tree/claude/project-thread-1i5e5x/lab/experiments/EXP-054-ordinary-pages)
had found. Since [9f02102](https://github.com/gav4you/go-web/commit/9f02102) it should.

[ordinary.yml](../../../.github/workflows/ordinary.yml) repeats this whenever the platform changes, also in
Safari.

## Prediction

Nobody wrote one down before the first run, although the lab's first rule asks for it. That run was with
commit `7a039e5`, and gave the same result as this one, apart from one case in Safari, see below.

For a server's rules that ask for Trusted Types, written before their first run: the page works, apart from its
second try for code that got lost.

For a new connection that breaks once, written on 29 December 2026 before its first run: Firefox asks again, and
Chrome and Safari don't. So the visitor hears of it there, unless it's the code that opens the page. That was right
for Firefox and Chrome. Safari asks again, too.

## Test

`go run .` builds a small shop with the platform's own command, `goweb build`, in the way that its guide
describes. The page has a button, a form whose code comes later, and a button that asks for a price. A server
then lets one file after the other get lost, in 15 ways:

| What happens to a file | |
|---|---|
| It arrives late or not at all | The connection breaks always, or once: a new one, or one that the browser has used before. No answer comes. It needs 7 seconds |
| Only half of it arrives | And then nothing more, or the connection breaks |
| The server says no | It's gone (404), or an error (500), once or always |
| Something else arrives | Nothing in it. One character more. The wrong type. A page to sign in, as in a hotel, from the same website or another one |

That happens to the code that opens the page, to code that comes later, and to data. The page itself can only
stop in the middle, because with everything else the browser shows a page of its own.

Thirteen more cases are a page in a frame with `sandbox`, and rules of the server (`Content-Security-Policy`):

- those that the guide names, `script-src 'self'` with the digests of `page.Policy()`, for both kinds of code,
- the same with [Trusted Types](https://developer.mozilla.org/en-US/docs/Web/API/Trusted_Types_API), and also with
  an error that comes once,
- rules that only trust scripts with a nonce: for a page that has none, and for one whose server sets
  `page.Nonce`, also with `strict-dynamic`, for code that comes later, and with an error that comes once,
- the website's own files without the digests, and no code at all.

In three last cases, the page names an address for mistakes (`page.Report`): its code makes one, code that comes
later makes one, or the code is gone. The first call in what the server hears has to lead to the line with the
mistake in Go. The test looks that up with Node.js's own reader for source maps, and not with the platform's.

Then the program looks at the page as a visitor sees it, every 50 milliseconds. Either the page works, or it
says that something is wrong. If it still says nothing after 25 seconds, that counts as **silent**. After each
accident, everything works again, and the visitor tries it again every two seconds.

**The case that has to come out worse** is the same page without its two messages. When its code is gone, it
has to be silent.

It needs Go 1.26 or newer, Node.js 24, and a browser. Chrome and Firefox need half a minute, because eight of
them share the work. Safari's driver allows only one, so that takes about four minutes. Firefox needs geckodriver. Safari
has to allow its driver, once, with `sudo safaridriver --enable`.

## Result

With commit [6d62660](https://github.com/gav4you/go-web/commit/6d62660), in Chrome:

| | Cases | Works at once | Says so in time | Silent |
|---|---|---|---|---|
| The page itself | 2 | | 2 | 0 |
| The code that opens the page | 15 | 3 | 12 | 0 |
| Code that comes later | 15 | 1 | 14 | 0 |
| Data | 15 | 3 | 12 | 0 |
| Other conditions | 13 | 10 | 3 | 0 |

After each of them, the page works when somebody tries it again. [chrome.txt](chrome.txt), [firefox.txt](firefox.txt)
and [safari.txt](safari.txt) have all cases.

- **After a connection that breaks once**, every browser asks again by itself, if it has used that connection before.
  The page doesn't hear of it. When a new one breaks, Firefox and Safari do the same, and Chrome doesn't. There, the
  page asks again for the code that opens it. For code that comes later and for data, the visitor hears of it and
  presses again.
- **After an error that comes once**, the page asks again by itself for the code that opens it. For everything
  else, the visitor hears of it and presses again.
- **Changed code never runs.** One character more is enough, and the page says that something is missing. Data
  with a space at the end, or with the wrong type, is still the same data.
- **The rules that the guide names work**, also with Trusted Types. Until
  [71cd616](https://github.com/gav4you/go-web/commit/71cd616) the browser refused the page's second try there, so
  one error 500 was enough for the message. That is why this case is in the list.
- **A website whose rules only trust a nonce** can use Go Web since
  [36ab7f7](https://github.com/gav4you/go-web/commit/36ab7f7), when its server sets a new `page.Nonce` for each
  answer. Without one, the page says that something is missing.
- **The maker of a page can hear of it, too,** since the same commit: that the code is gone, and which line of Go a
  mistake comes from. Of the 15 accidents with the code that opens the page, the server hears of nine. Four
  others repair themselves. It hears nothing when the connection stays open and no code comes, or only half of it.

### Safari and a page with few words

In the first version of this shop, the page had only a heading and two buttons before its form. When such a page
stopped there, Safari said nothing for 25 seconds. It wasn't the page's fault: Safari doesn't draw a page with so
few words before it's complete, and reports no first paint. So the visitor still sees the page before, and that
the browser is loading, and no page can say anything then. Since the shop has a paragraph of text, Safari shows
what is there, and with it the message.

### Mistakes of this test

It was wrong four times, and only GitHub's computers showed it:

- One case in Chrome said that something is missing although the page worked. The test had looked before the
  browser had drawn the page, when the style sheet that hides the message wasn't there yet. A style sheet that
  needs half a second does the same on Linux. Now the test waits until something is drawn.
- In 4 of 30 runs, the page's connection broke before the browser had drawn the first half, so the browser showed
  a page of its own in its place. Now the connection breaks after that.
- In Safari, a page in a frame with `sandbox` came out as silent, because Safari doesn't tell such a page when it
  was drawn. There, the test now waits for the style sheet.
- In one run of many, Chrome's visitor heard of a connection that broke once. Chrome asks again by itself only if it
  has used that connection before, and the test hadn't made sure of that. Now it asks for both kinds.

## What this doesn't show

- Whether people understand the messages. The website writes them itself.
- What a website sees that doesn't follow the guide. Without the two messages and the lines in its style
  sheet, its page is silent, as the last case shows.
- Older browsers, phones, and pages inside of apps.

## What follows

This fails when a visitor hears less than in the browser's file. When they hear more, `go run . -update` writes the
new result.

To ask another copy of the platform, one browser, or only some of the accidents:

```sh
go run . -goweb DIR            # DIR has the folder platform
go run . -browser firefox
go run . -only "404"
```
