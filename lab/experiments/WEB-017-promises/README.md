# WEB-017 Does a page keep its promises in moments that no test looked at?

| | |
|---|---|
| **Question** | The guide and the packages `web` and `media` promise what happens when a request fails, when the code for a form can't be loaded, or when a film isn't there. Does a page keep that where no test had looked? |
| **Answer** | In 49 of 59 cases in Chrome, and in 48 in Firefox. Two of the others are silent: when code didn't come, a page that asks for it once more by itself waits forever. And a place that somebody chose in one film moves the next one, too |
| **Evidence** | Level 3: Chrome 159 and Firefox 162 on Linux, and Safari 27.2 on a Mac for the first 42. 63 deliberate mistakes in the platform show that the checks can fail |
| **Decision** | These places stay tested. Those that are broken are [gaps 25 and 26](../../COVERAGE.md#what-to-close-first). With a repair of about 60 lines, all 59 are kept |
| **Repeat it** | `go run .` on Linux, every week, and in Safari on GitHub |
| **Date** | 30 December 2026 |
| **Next** | Q-10 |

[WEB-008](../WEB-008-deliberate-mistakes) puts small mistakes into the JavaScript that connects page code with the
page. Of 851, the tests missed 150. 73 of these stood at places where something can break and nobody hears of it. This
experiment asks whether these places are right today, and notices from now on when one breaks.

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

At 00:57 UTC I read the adapter for films and sound, `media.js`, in the same way, and added ten promises about a film.
I expected four of them to be broken, and they were. Two more showed when I ran them: a film that isn't there when
nobody has called `Load`, and one whose address stands in the element itself.

At about 02:20 UTC, WEB-008 had put in all of its mistakes, and the last ones named seven more places without a test,
such as a form that somebody sends while the page is still on its way. I expected Go Web to keep all seven promises, and
it does.

## Test

[promises.mjs](promises.mjs) has the 59 promises: what a visitor does, what goes wrong meanwhile, and what has to come
out. Most use [one page](_site/page/page.go), which `goweb build` makes as the guide says, with nearly everything that
package `web` offers and an adapter of its own. [Another one](_site/film/film.go) plays a film of six seconds and writes
down what it hears.

A small server does what real ones do now and then. It breaks a connection, says nothing for 20 seconds, answers with
an error once or always, or sends the page in two halves. It writes down what arrives, because some promises are about
the server: that `Cancel` ends a request, or that a form still comes when its code doesn't.

**Nearly all promises have a mistake that must make a difference.** `go run .` also puts these 63 into a copy of the
platform, one at a time, builds the pages again, and compares what comes out with and without the mistake. Seven of the
broken promises have none yet.

It needs Go 1.26 or newer, Node.js 24, and a browser. The promises take half a minute in Chrome or Firefox, and the
mistakes two minutes. Four of the checks wait for 20 seconds.

## Result

With [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Promises | Kept in Chrome | Kept in Firefox |
|---|---|---|---|
| What a page asks the server for | 8 | 8 | 8 |
| Forms | 9 | 9 | 9 |
| Code that comes later | 6 | 3 | 3 |
| While a page opens | 11 | 10 | 10 |
| What a page does | 7 | 7 | 7 |
| When another script takes the page away | 4 | 4 | 4 |
| What the server hears | 4 | 4 | 3 |
| A film | 10 | 4 | 4 |

[chrome.txt](chrome.txt) and [firefox.txt](firefox.txt) name them. Safari 27.2 was asked for the first 42 of them, and
kept 38: all but the four that Chrome breaks, too ([safari.txt](safari.txt)). The other 17 come with the next run on
GitHub.

### What is broken in the part that connects code and page

This is gap 25:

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

### What is broken in the adapter for films and sound

This is gap 26, and the same in both browsers:

- **A place from before moves the next film.** `Load` "starts over with the files that the element has now". But when
  somebody has chosen a place before the browser knew anything of the film, `media.js` waits for the film's length with
  it, and `Load` doesn't take that back. So the next film starts there. Nobody is told. A page with a list of films does
  this: it goes to the place where somebody stopped last time, and then they choose another film.
- **The page hears more than once that a film isn't there.** With `Load` at each attempt, "broken" comes once, then
  twice, then three times, because each `Load` listens once more. With the address in the element `<video>` itself, it
  always comes twice. Page code that counts its attempts gives up too early.
- **Without `Load`, the page doesn't hear why.** Nobody has to call it for a film that already stands in the page. When
  its file isn't there, the page hears "waiting", and after 15 seconds "nothing arrives".
- **"refused" doesn't say where the film stands.** Each of these events has the place, says the package. This one always
  says 0. A page that writes the place down forgets where somebody was.
- **After `Load`, nobody hears that somebody switched the captions off.** They still show, but `media.js` has forgotten
  that.

### With a repair

In a copy, all 59 promises are kept in both browsers. There, `web.js` puts an attempt away before it tells the page,
asks the server only what it needs, forgets the hints when they don't come, and leaves a note about the error that
stopped the page. `media.js` listens for errors once, keeps the chosen place where `Load` finds it, and tells each
failure once.

The checks notice 61 of the 63 mistakes. The other two are at places that are broken without the mistake, too, so they
make no difference yet.

### What went wrong

Seven mistakes were in the test, and all but the last showed in its first runs:

- One promise was mine and not the guide's: that a server which has said nothing for 20 seconds isn't asked again. It
  is, but the visitor doesn't wait for that. The check now looks at the time.
- An action of a form that waits for `click` doesn't exist. `goweb build` said so, and what to use instead.
- The server got the long text in time also with the mistake, as predicted. The check now looks at what the page asks
  the browser for, too.
- A check counted changes with a variable of the page that Firefox's driver can't see.
- One of the mistakes stood at two places, so it wasn't clear which one was meant.
- A check for `Cancel` waited for less time than the server took to answer. So it passed with the mistake, too.
- One of the mistakes was noticed only now and then. It let a film that is over start at its end, and then browsers
  themselves go back to the beginning. Another one stands there now.

## What this doesn't show

- Promises that neither the mistakes nor I thought of. The list comes from the places that no test had noticed.
- Phones, and a real connection. The server is on the same computer.
- What `web.js` does for browsers from before 2023. Nothing tests that here.
- Coming back to a page that the browser has kept in its memory, for real. The check sends the event that the browser
  sends then.
