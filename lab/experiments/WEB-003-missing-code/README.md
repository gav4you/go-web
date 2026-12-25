# WEB-003 Does a visitor hear about it when something gets lost on the way?

| | |
|---|---|
| **Question** | If a page, its code or its data doesn't arrive, or arrives damaged, does the visitor hear about it within five seconds, and does it work when they try again? |
| **Answer** | Yes, in all 54 cases and in all three browsers |
| **Evidence** | Level 3: a small website with these accidents in Chrome 159 and Firefox 162 on Linux, and in Safari 27.2 on a Mac. A page without its messages had to come out as silent, and did |
| **Decision** | Nothing to repair. This runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 25 December 2026 |
| **Next** | Q-27 |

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

## Test

`go run .` builds a small shop with the platform's own command, `goweb build`, in the way that its guide
describes. The page has a button, a form whose code comes later, and a button that asks for a price. A server
then lets one file after the other get lost, in 14 ways:

| What happens to a file | |
|---|---|
| It arrives late or not at all | The connection breaks, once or always. No answer comes. It needs 7 seconds |
| Only half of it arrives | And then nothing more, or the connection breaks |
| The server says no | It's gone (404), or an error (500), once or always |
| Something else arrives | Nothing in it. One character more. The wrong type. A page to sign in, as in a hotel, from the same website or another one |

That happens to the code that opens the page, to code that comes later, and to data. The page itself can only
stop in the middle, because with everything else the browser shows a page of its own.

Ten more cases are a page in a frame with `sandbox`, and rules of the server (`Content-Security-Policy`):

- those that the guide names, `script-src 'self'` with the digests of `page.Policy()`, for both kinds of code,
- the same with [Trusted Types](https://developer.mozilla.org/en-US/docs/Web/API/Trusted_Types_API), and also with
  an error that comes once,
- rules that only trust scripts with a nonce, without and with `strict-dynamic`,
- the website's own files without the digests, and no code at all.

Then the program looks at the page as a visitor sees it, every 50 milliseconds. Either the page works, or it
says that something is wrong. If it still says nothing after 25 seconds, that counts as **silent**. After each
accident, everything works again, and the visitor tries it again every two seconds.

**The case that has to come out worse** is the same page without its two messages. When its code is gone, it
has to be silent.

It needs Go 1.26 or newer, Node.js 24, and a browser. Chrome and Firefox need half a minute, because eight of
them share the work. Safari's driver allows only one, so that takes SAFARITIME. Firefox needs geckodriver. Safari
has to allow its driver, once, with `sudo safaridriver --enable`.

## Result

| | Cases | Works at once | Says so in time | Silent |
|---|---|---|---|---|
| The page itself | 2 | | 2 | 0 |
| The code that opens the page | 14 | 2 | 12 | 0 |
| Code that comes later | 14 | 1 | 13 | 0 |
| Data | 14 | 3 | 11 | 0 |
| Other conditions | 10 | 7 | 3 | 0 |

After each of them, the page works when somebody tries it again. [result.txt](result.txt) has all cases.

- **After a connection that breaks once**, every browser asks again by itself, and the page doesn't hear of it.
- **After an error that comes once**, the page asks again by itself for the code that opens it. For everything
  else, the visitor hears of it and presses again.
- **Changed code never runs.** One character more is enough, and the page says that something is missing. Data
  with a space at the end, or with the wrong type, is still the same data.
- **The rules that the guide names work**, also with Trusted Types. Until
  [71cd616](https://github.com/gav4you/go-web/commit/71cd616) the browser refused the page's second try there, so
  one error 500 was enough for the message. That is why this case is in the list.
- **A website whose rules only trust a nonce** can't use Go Web, because the tags that the platform writes have
  none. With `strict-dynamic` it works by chance: the browser refuses the code at first, and lets the second try
  through.

### Safari and a page with few words

In the first version of this shop, the page had only a heading and two buttons before its form. When such a page
stopped there, Safari said nothing for 25 seconds. It wasn't the page's fault: Safari doesn't draw a page with so
few words before it's complete, and reports no first paint. So the visitor still sees the page before, and that
the browser is loading, and no page can say anything then. Since the shop has a paragraph of text, Safari shows
what is there, and with it the message.

### A mistake of this test

On GitHub's Mac, which is slow, one case in Chrome said that something is missing although the page worked. The
test had looked before the browser had drawn the page. The style sheet that hides the message wasn't there yet,
and nobody could see any of it. A style sheet that needs half a second does the same on Linux. Now the test waits
until something is drawn.

## What this doesn't show

- Whether people understand the messages. The website writes them itself.
- What a website sees that doesn't follow the guide. Without the two messages and the lines in its style
  sheet, its page is silent, as the last case shows.
- Older browsers, phones, and pages inside of apps.

## What follows

This fails when a visitor hears less than in [result.txt](result.txt). When they hear more, `go run . -update`
writes the new result.

To ask another copy of the platform, one browser, or only some of the accidents:

```sh
go run . -goweb DIR            # DIR has the folder platform
go run . -browser firefox
go run . -only "404"
```
