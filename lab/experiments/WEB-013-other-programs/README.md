# WEB-013 What do other programs do to a page?

| | |
|---|---|
| **Question** | Between a website and its visitors stand programs that change its pages, and people have extensions that do that, too. Does page code still do the same? |
| **Answer** | Yes, or the visitor is told. Of the 50 most used extensions of Firefox, 49 change nothing that page code does. The last one, NoScript, blocks scripts, and then the page says so. Of five changes on the way, four make no difference. The one that touches the JavaScript is noticed, and the page says so. Until [6d62660](https://github.com/gav4you/go-web/commit/6d62660), a form was lost and nobody was told |
| **Evidence** | Level 2: 24 ways through a small shop with each of five changes, in Chrome 159 and Firefox 162, and one page with the real extensions in Firefox 162, all on Linux |
| **Decision** | Nothing to repair any more. The silent one was gap 20 of the [coverage page](../../COVERAGE.md#what-has-closed). This runs whenever the platform changes |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
| **Next** | Q-29 |

Nobody asks the maker of a website before they do this. A host makes its pages smaller, a network puts a bar on top,
an extension blocks advertisements or colours everything dark. A page made with Go Web is more careful than most: the
browser compares its code with a digest, and page code stops when an element is missing. So each of these programs could
stop a page that would go on if it were made by hand.

[ordinary.yml](../../../.github/workflows/ordinary.yml) repeats this whenever the platform changes, and it fails if
less is the same than before.

## Prediction

Written on 25 December 2026 at 17:08 UTC, after reading `start.js`, `web.js` and `first.js` of
[097766d](https://github.com/gav4you/go-web/commit/097766d), and before the first run. One result was known by then: the
form that is lost when the scripts come from another address. Nobody had written down anything about Cloudflare's Rocket
Loader.

| Prediction | What came out |
|---|---|
| Smaller HTML makes no difference | Yes |
| Smaller JavaScript doesn't run, because its digest is another one. The visitor is told within five seconds | Yes |
| Somebody else's bar and scripts make no difference | Yes |
| Dark Reader, uBlock Origin and other extensions make no difference. If one does, then because it takes the place of something that page code writes | Yes. None goes wrong like that |
| An extension that translates makes no difference | Not tested: nobody pressed its button. When Chrome translates a page itself, it works ([WEB-002](../WEB-002-ordinary-pages)) |
| Paper shows what the page shows | Yes, measured once |
| A copy of a running page that a server gives out says that the page stopped | Yes, measured once |

## Test

**On the way.** [A small program](_between/main.go) stands between the shop of
[WEB-011](../WEB-011-pages-in-one-document) and its visitors. It changes each page in one of five ways:

| | What it does | Who does that |
|---|---|---|
| HTML | Makes the HTML smaller, with [tdewolff/minify](https://github.com/tdewolff/minify) | Servers and hosts. Go people use this one, and so does Hugo |
| code | Makes the JavaScript smaller, too | The same |
| address | Lets the scripts come from another address | Services that give out a website's files from computers of their own |
| bar | Puts a bar on top, and scripts of its own at the start and at the end | Free hosts, and the networks of hotels and companies |
| Rocket | Keeps all scripts back, and lets Cloudflare's own [Rocket Loader](https://developers.cloudflare.com/speed/optimization/content/rocket-loader/) start them | Cloudflare, if somebody switches that on |

The 24 visitors of WEB-011 take their ways through the shop, once directly and once through each of these. What they
see, keep and send has to be the same. **told** means that the page says that it stopped or that a part of it is
missing, and **SILENT** that nobody hears of it.

**Extensions.** Firefox gets the real files of the 50 extensions that most people used on 25 December 2026, one at a
time ([extensions.txt](extensions.txt)). [The page](_site) of a running club has what they look for: a question about
cookies, an advertisement, a form with e-mail and password, a long text, a search field, and buttons to share the page.
Somebody opens it twice, joins the club, looks for a member, shares the page, and comes back on another day. The page
has the address of a website, because many extensions leave the own computer alone.

**The cases that have to come out worse** are a program that takes out all scripts, and [an extension](_remove) that
takes away an element that page code needs. The page has to say so. If it doesn't, the test notices nothing, and stops.

It needs Go 1.26 or newer, Node.js 24, Chrome or Firefox, and the network, and takes about two minutes for each
browser, and five for the extensions. Firefox needs [geckodriver](https://github.com/mozilla/geckodriver/releases).

## Result

With commit [6d62660](https://github.com/gav4you/go-web/commit/6d62660), the same in Chrome and in Firefox:

| The change | 24 ways through the shop |
|---|---|
| HTML | All are the same |
| code | The browser refuses the changed code, and the page says every time that a part of it is missing |
| address | All are the same |
| bar | All are the same |
| Rocket | All are the same |

[chrome.txt](chrome.txt) and [firefox.txt](firefox.txt) name them.

**One was silent until then,** when the scripts come from another address: somebody fills in a form and presses Enter
before the page's code is there. Usually, a small script in the page keeps that, and the code gets it when it comes. But
the script asked whether the address of the code starts as the page says, and with another address it didn't. So the
browser sent the form to the page itself and loaded it again, and the text was gone. Now the page itself says which
forms these are.

**With 49 of the 50 extensions, page code does the same** as without one: [extended.txt](extended.txt). Nine of them
change the page meanwhile. Dark Reader gives it other colours, and DuckDuckGo and I don't care about cookies hide the
advertisement or the question about cookies. Password managers, spelling checkers and others put elements of their own
next to the fields. NoScript doesn't let any script run, and the page says that a part of it is missing.

**Measured once,** in Chrome with the same commit:

- The printed page has the same text as the screen. If the page's code is missing, the paper says that, too.
- Some services keep a copy of a page as it stood in a browser, and give that out instead of the page. Such a copy has
  no variables, so page code can't go on in it. It shows its text, and says that it stopped.

## What this doesn't show

- What extensions do with the network. In this test they had none, so those that ask a server of their own, such as
  Grammarly, did less than at home.
- What happens when somebody presses an extension's own button, such as one that translates or fills in a password.
- Extensions of Chrome, Edge and Safari. Many of the 50 exist there, too, but not all work in the same way.
- The reader's view. Firefox's driver doesn't open it.
- Apps that show websites in a window of their own, and programs of companies that open encrypted connections: Q-29.

## What follows

This fails when less is the same than in these files, or when the visitor hears of less. When it's more,
`go run . -update` writes the new results. The extensions keep their versions, so that only a change of the platform can
change the result. To ask newer ones, put their addresses and digests into [extensions.txt](extensions.txt). If Mozilla
doesn't give out an old one any more, the test says so and goes on.

```sh
go run . -browser chrome -only "a form"
go run . -extensions -only "Dark Reader"
go run . -goweb DIR            # DIR has the folder platform
```
