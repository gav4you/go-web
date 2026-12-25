# WEB-012 Does Go Web notice when a call changes the value next to it?

| | |
|---|---|
| **Question** | In `f(n, next())`, Go doesn't say whether it reads `n` before or after the call. Does Go Web refuse every such line in which that matters? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -forms` on Linux |
| **Date** | 25 December 2026 |

Go's compiler reads a plain variable after the call, and JavaScript reads it before. If the call changes the
variable, the two give different answers. Go Web's guide promises a message for such a line. The better random pages
of [WEB-001](../WEB-001-random-pages) found a case without one, and a few more forms that were written by hand found
another. So here a program writes all of them.

## Prediction

The first 14,613 forms ran without a prediction, because they started as a few pages by hand. They are described
under "Result". The rest of the values ran from 16:08 UTC on. This was written on 25 December 2026 at 16:10 UTC,
after the first 4,500 of those and before the other ways to change something and to call:

- **Other ways to change something:** The 14,613 forms change a value with a plain assignment, or with `delete`. Of
  8,525 pages that do it in other ways, such as `copy`, JSON, a loop, or through a function in a list, at least one
  shows a new kind of mistake: 40 of 100. JSON is the likeliest, because it writes through a pointer.
- **Other ways to call:** When the same forms get their call through a function that is handed on, or change
  variables of the function that they are in, there is no new kind: 80 of 100. To Go Web's check, all functions that
  are values are the same.
- **It refuses too much rather than too little.** More than 60 of 100 forms are refused.

At 16:30 UTC, twelve more places joined the table, and this was written before their first run:

- **Lists, arrays and maps with keys** (`[]int{2: next(), 0: n}`): A random page of WEB-001 had just shown that Go
  Web reads `n` too early there. With that repaired, no other mistake shows: 85 of 100.
- **Start-up code** (`var g1, g2 = n, next()`): Go runs it before anything else, in an order of its own. At least one
  form shows a new kind of mistake: 25 of 100.
