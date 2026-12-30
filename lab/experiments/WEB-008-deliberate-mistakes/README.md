# WEB-008 Would our tests notice a small mistake?

| | |
|---|---|
| **Question** | If somebody makes a small mistake in the JavaScript that connects page code with the page, does a test fail? |
| **Answer** | Not always. The tests that we had noticed 701 of 851 mistakes. 73 of the others would have broken a promise of the guide, and no test would have said so. They have checks now, so 774 are noticed. The 77 that are left make no difference, or only in browsers that these tests don't use |
| **Evidence** | Level 2: 851 mistakes that a program makes, one at a time, in Chrome on Linux |
| **Decision** | [WEB-017](../WEB-017-promises) keeps the new checks, and runs whenever the platform changes. A mistake that no test notices is worth reading, because the code can be wrong there already |
| **Repeat it** | `go run .` on Linux tries a hundredth of them in some minutes. All of them took 51 hours, on 16 of GitHub's computers at once |
| **Date** | 30 December 2026 |
| **Next** | Q-39 |

Go Web translates page code, but a part of what a page gets is JavaScript that people write:
[`web.js`](../../../platform/web/web.js) carries out what page code asks for,
[`first.js`](../../../platform/pages/first.js) waits for the code, and
[`start.js`](../../../platform/emit/start.js) starts it. No comparison with Go covers them. Only tests
in browsers do, and a test that never fails says little about them.

## Prediction

Written on 25 December at 15:02, after a sample of two mistakes, which a test noticed both:

- The tests notice 85 to 90 of 100 mistakes. In the part that calculates, it was
  [88 of 100](https://github.com/gav4you/Golang-Development-Project/blob/13ea66d59b2831c6bc03db0542b65753c5cb5c21/lab/experiments/EXP-055-deliberate-mistakes).
- Most of the others make no difference for a visitor: a time limit that is a thousandth longer, a condition that
  is only there to save work, or the words of a message.
- Between 5 and 15 places have no test, and most of them are for something that other scripts, extensions or a
  slow connection do.

## Test

`go run .` lists the small mistakes that somebody could make in the three files: a condition turned round, always true
or never true, a step or a result left out, `<` in place of `<=`, `&&` in place of `||`, a number that is one too
high, `true` in place of `false`. It puts one after the other into a copy of this repository, and runs these tests
in Chrome until one of them fails:

1. 19 quick checks of the platform, 9 seconds,
2. the lab's 78 [ordinary pages](../WEB-002-ordinary-pages), 31 seconds,
3. the lab's 400 [random forms](../WEB-005-random-forms), 29 seconds,
4. the platform's 78 other checks, without the 8 that measure how long something takes, 2 minutes,
5. the lab's 60 ways to [lose a file](../WEB-003-missing-code), 32 seconds,
6. the 59 [promises](../WEB-017-promises) that came out of this experiment, 40 seconds.

First it runs all of them without a mistake, and then none may fail. A test can also fail for a reason of its own, so
it has only noticed a mistake when it fails twice.

## Result

With [6d62660](https://github.com/gav4you/go-web/commit/6d62660). [result.txt](result.txt) has every mistake with the
first test that noticed it:

| The first test that noticed it | Mistakes |
|---|---|
| One of the platform's own checks | 667 |
| WEB-002, ordinary pages | 30 |
| WEB-005, random forms | 4 |
| WEB-003, lost files | 0 |
| None of these, but WEB-017 | 73 |
| None | 77 |

So the tests that we had noticed 82 of 100 mistakes. With the version of 25 December it was 84 of 100, 496 of 588.

### What nobody would have heard

The 73 mistakes stand at 53 places, and not at 5 to 15. With one of them, for example:

- a form is lost when its code can't be loaded, although the browser could send it,
- a form is lost that somebody sends while the end of the page is still on its way,
- a connection that breaks counts as an answer,
- a long text is lost that a page sends while it closes, if it has sent another one before,
- a form of the next page isn't sent when Turbo puts that page there before the code of the last one has come.

Go Web does all of this right today. But whoever had broken it by accident would have heard nothing. Each of these
places has a check in WEB-017 now, and `go run . -mistakes` there shows that the check can fail.

**Where no test notices a mistake, the code can be wrong already.** That was so at three of the places. Reading the
code around them, and then the adapter for films in the same way, found ten things that a page does wrong today: gaps
25 and 26 of [the coverage page](../../COVERAGE.md#what-to-close-first).

### The 77 that are left

[why.txt](why.txt) has a reason for each. A test sees to it that none is forgotten when this runs with another version.

| Why no test notices it | Mistakes |
|---|---|
| Nobody can see a difference: a time limit that is a thousandth longer, a timer that nobody stops, the same in another way | 39 |
| Only in a case that hardly anybody has, such as Shift together with F5 | 4 |
| The place was wrong without the mistake, too: gaps 24 and 25 | 3 |
| Only browsers from before 2023 need the line | 10 |
| Only Safari needs the line | 21 |

### What went wrong

At first, a test only had to fail once. One of the platform's checks, `delivery-search`, fails now and then for a
reason of its own, and had "noticed" eight mistakes in this way. That showed when nothing noticed them in the next run.

## What this doesn't show

- Mistakes of another kind: a case that nobody thought of, or two mistakes at once. The program only changes what stands
  there.
- Whether the platform's checks in Safari notice the 21 mistakes that only Safari can show. Nobody has tried it.
- The adapters for films, sound and 3D, and the file with the hints for whoever builds a page. They have been read, and
  the program hasn't changed them.
- How fast something is. The checks that measure time don't take part.
