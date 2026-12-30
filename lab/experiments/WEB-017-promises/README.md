# WEB-017 Does a page keep its promises in moments that no test looked at?

| | |
|---|---|
| **Question** | The guide and package `web` promise what happens when a request fails, when the code for a form can't be loaded, or when the browser's storage is full. Does a page keep that where no test had looked? |
| **Answer** | In 38 of 42 cases in Chrome, and in 37 in Firefox. One of the others is silent: when code didn't come, a page that asks for it once more by itself waits forever |
| **Evidence** | Level 3: Chrome 159 and Firefox 162 on Linux. 50 deliberate mistakes in the platform show that the checks can fail |
| **Decision** | These places stay tested. The five that are broken are [gap 25](../../COVERAGE.md#what-to-close-first). With a repair of about ten lines, all 42 are kept |
| **Repeat it** | `go run .` on Linux, every week, and in Safari on GitHub |
| **Date** | 30 December 2026 |
| **Next** | Q-10 |

[WEB-008](../WEB-008-deliberate-mistakes) puts small mistakes into the JavaScript that connects page code with the
page. Of the first 601, the tests missed 107. About half of these would make no difference to anybody. The others name
places where something can break and nobody hears of it. This experiment asks whether these places are right today, and
notices from now on when one breaks.

That was worth it: at two of these places, no test had noticed the mistake because the code was already wrong.

## Prediction

Written on 30 December 2026 at 00:28 UTC, before the first run:

- All promises are kept in Chrome and Firefox. In Safari, up to three could differ: the full storage, the long text
  of a page that closes, and the press while a page is still on its way.
- Each deliberate mistake is noticed by its check. The least certain is the one with the long text of a page that
  closes, because a quick server can get it all the same.

That was about 37 promises, and one was broken. So at 00:42 UTC I read the part of `web.js` that loads code again, and
added five more. I expected two of them to be broken: the page that asks once more by itself, and the error that is left
over. The other three were for places that still had no test, and I expected these to be kept. Two of them were broken,
too: the page without its hints, and in Firefox what the server hears of a field that another script has broken.

## Test

[promises.mjs](promises.mjs) has the 42 promises: what a visitor does, what goes wrong meanwhile, and what has to come
out. They all use [one page](_site/page/page.go), which `goweb build` makes as the guide says, with nearly everything
that package `web` offers and an adapter of its own.

A small server does what real ones do now and then. It breaks a connection, says nothing for 20 seconds, answers with
an error once or always, or sends the page in two halves. It writes down what arrives, because some promises are about
the server: that `Cancel` ends a request, or that a form still comes when its code doesn't.

**All but two promises have a mistake that must make a difference.** `go run .` also puts these 50 into a copy of the
platform, one at a time, builds the page again, and compares what comes out with and without the mistake.

It needs Go 1.26 or newer, Node.js 24, and a browser. The promises take half a minute in Chrome or Firefox, and the
mistakes two minutes. Four of the checks wait for 20 seconds.

## Result

With [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Promises | Kept in Chrome | Kept in Firefox |
|---|---|---|---|
| What a page asks the server for | 7 | 7 | 7 |
| Forms | 8 | 8 | 8 |
| Code that comes later | 5 | 2 | 2 |
| While a page opens | 9 | 8 | 8 |
| What a page does | 7 | 7 | 7 |
| When another script takes the page away | 2 | 2 | 2 |
| What the server hears | 4 | 4 | 3 |

[chrome.txt](chrome.txt) and [firefox.txt](firefox.txt) name them. Safari comes with the next run on GitHub.

The five that are broken:

- **A page that asks once more by itself waits forever.** The guide says about `Failed`: "The next event that needs the
  code tries again". Page code can make such an event at once, with `Fire` in `Loading`. But `web.js` tells the page
  that the first attempt has failed before it has put it away. So it takes the first attempt for one that still goes on,
  and starts none. The page says that it is loading, and nobody hears that it isn't. When somebody presses again, both
  events arrive.
- **After a slow attempt, the next one counts as slow at once.** `Loading` tells a page after four seconds that a
  download is `Slow`. When it then fails, and somebody presses once more, `Loading` hears `Slow` at the start. The
  visitor reads "This takes longer than usual" too early. Nothing gets lost.
- **On its maker's own computer, a page stops when the file with the hints doesn't come.** This file names usual
  mistakes, and visitors never get it. `pages.go` says that the pages work without it. When the server doesn't have it,
  or just starts again, the first event stops the page with "steps?.push is not a function". The page says that it
  stopped.
- **An error is left over when a server says nothing for 20 seconds.** Then `web.js` tells the page, and also asks the
  server something whose answer it doesn't need. When that fails, nobody handles the error. The page goes on, but
  programs that collect errors hear of it.
- **In Firefox, the server doesn't hear of a mistake that began in another script.** With `Report`, the browser sends
  one request when page code stops the page. When another script has changed a field so that nobody can read it, the
  page stops and says so. But for an error that is thrown twice, Firefox names the script that made it, and Chrome the
  one that threw it last. The small script in the page only tells of errors from files with page code.

In a copy without these mistakes, all 42 promises are kept in both browsers. There, `web.js` puts an attempt away before
it tells the page, asks the server only what it needs, forgets the hints when they don't come, and leaves a note about
the error that stopped the page.

The checks notice 48 of the 50 mistakes. The other two are at places that are broken without the mistake, too, so they
make no difference yet.

### What went wrong

Five mistakes were in the test, and all showed in its first runs:

- One promise was mine and not the guide's: that a server which has said nothing for 20 seconds isn't asked again. It
  is, but the visitor doesn't wait for that. The check now looks at the time.
- An action of a form that waits for `click` doesn't exist. `goweb build` said so, and what to use instead.
- The server got the long text in time also with the mistake, as predicted. The check now looks at what the page asks
  the browser for, too.
- A check counted changes with a variable of the page that Firefox's driver can't see.
- One of the mistakes stood at two places, so it wasn't clear which one was meant.

## What this doesn't show

- Promises that neither the mistakes nor I thought of. The list comes from the places that no test had noticed.
- Phones, and a real connection. The server is on the same computer.
- What `web.js` does for browsers from before 2023. Nothing tests that here.
- Coming back to a page that the browser has kept in its memory, for real. The check sends the event that the browser
  sends then.
