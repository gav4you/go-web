# WEB-008 Would our tests notice a small mistake?

| | |
|---|---|
| **Question** | If somebody makes a small mistake in the JavaScript that connects page code with the page, does a test fail? |
| **Answer** | Open |
| **Evidence** | Level 2: 672 mistakes that a program makes, in Chrome on Linux |
| **Decision** | Open |
| **Repeat it** | `go run .` on Linux |
| **Date** | 25 December 2026 |
| **Next** | Q-19 |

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

`go run .` lists the small mistakes that somebody could make in both files: a condition turned round, always true or
never true, a step or a result left out, `<` in place of `<=`, `&&` in place of `||`, a number that is one too
high, `true` in place of `false`. It puts one after the other into a copy of this repository, and runs these tests
in Chrome until one of them fails:

1. 19 quick checks of the platform, 9 seconds,
2. the lab's 78 [ordinary pages](../WEB-002-ordinary-pages), 31 seconds,
3. the lab's 400 [random forms](../WEB-005-random-forms), 29 seconds,
4. the platform's other checks, without those that measure how long something takes, 2 minutes,
5. the lab's 57 ways to [lose a file](../WEB-003-missing-code), 32 seconds.

First it runs all of them without a mistake, and then none may fail.

