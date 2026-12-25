# WEB-014 Does a copy of a struct or an array keep its own values?

| | |
|---|---|
| **Question** | In Go, `b := a` copies a struct or an array, so a change of one never shows in the other. Is that always so in Go Web? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -copies` on Linux |
| **Date** | 25 December 2026 |

In JavaScript, `b = a` gives a second name to the same object. So Go Web has to make a copy itself wherever Go does,
and it leaves that out where it can tell that nobody would notice. Two of the eleven mistakes that showed up on
25 December 2026 were of this kind: a method that was stored as a value had one copy of its receiver for all calls
([WEB-001](../WEB-001-random-pages)), and a pointer to an embedded struct lost its struct when somebody replaced it
([WEB-012](../WEB-012-value-next-to-a-call)). Copies are in nearly all Go code, and in WEB-012 a program that wrote
all forms of one thing found mistakes that thousands of random pages had missed. So here it does the same with copies.

## Prediction

Written on 25 December 2026 at 16:50 UTC, before the first run:

- **At least one more kind of mistake shows up:** 35 of 100. The random pages copy structs all the time, and nearly
  all of that was right.
- **If there is one, it has to do with an embedded struct, or with a pointer that somebody took before the copy:** 70
  of 100. For everything else, Go Web only has to look at the line itself.
- **Fewer than 5 of 100 lines are refused,** most of them because of pointers to arrays, which its guide rules out.
- **The case that has to fail does:** `097766d`, which still has the mistake with the embedded struct, gets at least
  ten pages wrong.
