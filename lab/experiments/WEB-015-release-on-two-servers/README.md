# WEB-015 What do visitors see while a new version reaches one server after the other?

| | |
|---|---|
| **Question** | A website runs on several servers, and a new version reaches one after the other. So a page can come from a server that has the new version, and its code from one that doesn't have it yet. What does the visitor see? And what if a service in front of the servers remembers that a file wasn't there? |
| **Answer** | That a part of the page is missing, and it works when they try again. That is what 48 of 900 visitors read when they opened the page during such a release, and 152 when they pressed a button whose code comes later. Nobody is left without a word. The same page made by hand gave 193 of 900 visitors buttons that do nothing, and nobody told them. With such a service in front, it goes on after the release: until the service forgets, every visitor reads it at the first press, and with some settings the page doesn't open for anybody |
| **Evidence** | Level 2: 900 visitors in Chrome 159 and 300 in Firefox 162, on Linux, with two servers that this test imitates. 20 more behind a real nginx 1.24, and four behind Varnish 7.1 |
| **Decision** | Nothing goes wrong without a message. But the server doesn't tell the services in front that a missing file can be there in a moment. One line for that is enough, and then only the first visitor is told. And page code gives up early: it asks three times within 2.25 seconds for the code with which it opens, and once for code that comes later. A copy of the platform that asks for longer told 23 and 12 of 897 visitors. Both are gap 22 of the [coverage page](../../COVERAGE.md#what-to-close-first) |
| **Repeat it** | `go run .` on Linux, whenever the platform changes |
| **Date** | 30 December 2026 |
| **Next** | Q-06 |

A Go server often carries the files of its website inside of itself. When it runs on several computers, a new version
replaces one after the other, and for some seconds or minutes both versions answer. The names of the files change with
their content, so the old servers don't know the new names.

Tools for JavaScript know this problem. [Next.js](https://nextjs.org/docs/pages/api-reference/config/next-config-js/deploymentId)
says: "Without a deployment ID, users might receive a mix of old and new assets, causing errors." And
[Vite](https://vite.dev/guide/build) has an event for the moment when a part can't be loaded any more.

## Prediction

Written on 29 December 2026 at 21:00 UTC, after reading how a page asks for its code, and before the first run:

| When 25, 50 and 75 of 100 requests go to the server with the new version | What came out |
|---|---|
| 10.5, 6.3 and 1.2 of 100 visitors read that a part is missing when they open the page. All three attempts have to meet the old server for that | 7, 7 and 1 |
| On a page of the new version, 75, 50 and 25 of 100 presses find no code that comes later, and say so. We worked out afterwards that this makes 12, 23 and 19 of 100 visitors | 13, 20 and 17 |
| Nobody is left without a word | Yes |
| Made by hand, 18.8, 25 and 18.8 of 100 visitors get a page whose buttons do nothing, and nobody tells them | 16, 24 and 24 |

The visitors behind nginx came a day later. They began as a try by hand, so nobody had written down what to expect.

## Test

`go run .` builds the small shop of [WEB-003](../WEB-003-missing-code) twice with the platform's own command, as somebody
does who publishes a new version: some texts change, and `goweb build` keeps the files of the version before. Then two
servers give it out, one with the old version and one with the new one. The new one also has the old files.

300 visitors come while 25 of 100 requests go to the new server, 300 with 50, and 300 with 75. Which server answers is
decided for each request by itself, but in the same way in every run. Each visitor opens the page and presses a button.
Whoever reads that a part is missing loads the page again. Then they press a button whose code comes later, and again if
the page asks for that.

**told** means that the page says that a part is missing, and **SILENT** that nothing happens and nobody hears why.

**Behind a service that remembers.** Many websites have a service in front that keeps copies of their files. More
visitors come when the release is over and every server has the new version. But while it went on, somebody was the
first to ask for each new file, and an old server answered. nginx stands in front, with
[the example from its manual](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_cache_valid): it keeps
files for ten minutes, and for one minute that a file is missing, unless the server says something else. What the server
says is what the platform's own says. Ten visitors come while nginx remembers whole addresses, as it usually does. For
ten others it leaves out what stands behind the `?`, as CloudFront does with its policy
[CachingOptimized](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html).

**Some cases have to come out as we know.** With only one version on both servers, everything has to work at once. And
the same page made by hand, with two small scripts whose names have the version in them, has to fail, also behind nginx.

It fails if somebody with a page of Go Web isn't told, if it doesn't work after 30 attempts, or if a tenth more visitors
are told than in one of the tables of [result.txt](result.txt). It needs Go 1.26 or newer, Node.js 24 and Chrome, and
takes three minutes. Where nginx isn't installed, nobody comes behind it. GitHub's computers have it.
[ordinary.yml](../../../.github/workflows/ordinary.yml) repeats it whenever the platform changes.

## Result

With [6d62660](https://github.com/gav4you/go-web/commit/6d62660) in Chrome 159:

| Requests that go to the new server | Visitors | Told when they opened the page | Told when they pressed the button | By hand: the page does nothing | By hand: the button does nothing |
|---|---|---|---|---|---|
| 0 of 100 | 5 | 0 | 0 | 0 | 0 |
| 25 of 100 | 300 | 22 | 39 | 49 | 19 |
| 50 of 100 | 300 | 22 | 61 | 71 | 40 |
| 75 of 100 | 300 | 4 | 52 | 73 | 43 |
| 100 of 100 | 5 | 0 | 0 | 0 | 0 |

- **Whoever has the old page open notices nothing**, because the new server still has its files.
- **Everybody who tried again got there.**
- **Firefox 162 gives the same picture.** Of the first 100 of these visitors at each step, 7, 0 and 0 were told when they
  opened the page, and 11, 5 and 0 in Chrome. Now and then, Firefox asks once more by itself. For the button, it was 15,
  24 and 16, and 14, 22 and 16 in Chrome.

One run before this one ended without a result: the test's own program stopped before it had written everything.

### Behind a service that remembers

| Ten visitors each, after the release | Told when they opened the page | Told when they pressed the button |
|---|---|---|
| nginx remembers whole addresses | 0 | 10 |
| It leaves out what stands behind the `?` | 10 | Nobody gets there |
| Made by hand | 0, but the page does nothing for all ten | Nobody gets there |

One question at the wrong moment is enough. The old server says that the file isn't there, but not for how long that is
true. So nginx gives everybody the same answer for a minute. When a page doesn't get its code, it asks again with `?retry=`
and the time behind the address, and that goes through to the servers. So the page opens, 0.3 seconds later than usual.
But for code that comes later there is no second attempt, and every visitor reads "Sorry, this can't be sent now".
Pressing again works. If nginx leaves out what stands behind the `?`, no attempt gets through.

This is not only nginx. [Varnish](https://varnish-cache.org/) did the same to four visitors in a row, without any
settings. By their own manuals, [Cloudflare](https://developers.cloudflare.com/cache/concepts/default-cache-behavior/)
remembers for three minutes that a file is missing, and
[CloudFront](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/custom-error-pages-expiration.html) for
ten seconds. **All of them forget it when the server says `Cache-Control: no-store`.** In a copy of the platform,
`Set.ServeHTTP` said that with each missing file. Then only the first visitor was told, in all these cases, behind nginx
and behind Varnish.

### What asking for longer would change

The page asks for its opening code at once, after a quarter of a second, and two seconds later. For code that comes later
it asks once, and then waits for the next press. In a copy of the platform it asked again each second instead, up to ten
times for the opening code and up to four times for the other, and 299 visitors came each time:

| Requests that go to the new server | Told when they opened the page | Told when they pressed the button |
|---|---|---|
| 25 of 100 | 15 instead of 22 | 11 instead of 39 |
| 50 of 100 | 8 instead of 22 | 1 instead of 61 |
| 75 of 100 | 0 instead of 4 | 0 instead of 52 |

Whoever is told when they open the page also gets a page that starts by itself a moment later. The same would help with
a connection that breaks for a moment.

Without any change to the platform, a balancer that keeps each visitor on one server avoids all of it. So does a release
that brings the new files to all servers before the first new page.

## What this doesn't show

- Real servers and a real balancer. Here the share stays the same while somebody visits. During a real release it grows,
  so trying again helps more.
- Cloudflare, CloudFront and others themselves. What they do is from their manuals.
- What becomes of a text that somebody has typed. [WEB-003](../WEB-003-missing-code) asks that when code gets lost.
- Safari.
