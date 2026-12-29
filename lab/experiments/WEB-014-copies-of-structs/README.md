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
([WEB-018](../WEB-018-value-next-to-a-call)). Copies are in nearly all Go code, and in WEB-018 a program that wrote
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

## Test

`go run ../WEB-001-random-pages -copies` puts together all rows of the tables in
[copies](../WEB-001-random-pages/copies):

- **What is copied**, in 82 forms, such as `p`, `list[0]`, `*q`, `m["a"]`, `e.P`, or what a function gives back. There
  are nine types: structs, arrays, arrays of structs, and structs with something embedded.
- **Where the copy goes**, in 44 forms, such as `w := p`, an argument, a result, a list, a map, a `range`
  loop, or a function that keeps it.
- **Which of the two changes**, the original or the copy.
- **How it changes**, in 85 forms, such as `p.x = 7`, `p = P{7, 8}`, a method, or a pointer that somebody took before
  the copy.

After each change, the page shows both. What Go doesn't compile is left out. That gives 6,968 pages. Each has all
the changes for one original and one place, about 12 of them, and each change has types of its own. That matters,
because Go Web leaves out some copies when nothing on a whole page points to a type.

**The case that has to fail** is the version before the last repairs, `097766d`. It loses a pointer to an embedded
struct when that struct is replaced.

## Result

On 29 December 2026, with [a7727b1](https://github.com/gav4you/go-web/commit/a7727b1) and
[two more repairs](../WEB-016-embedded-structs#result):

| | Pages |
|---|---:|
| The same as in Go | 6,968 |
| **Another answer, a crash, or a stop where Go goes on** | **0** |
| All | **6,968** |

Go Web refused fewer than 1 in 1,000 of their lines. **The old version failed,** as it had to: of every fifth page, 1,394
in all, `097766d` got 82 wrong. All of them are about the embedded struct.

**What went wrong on the way:** 1,008 of the pages weren't compared at first. When the program put several changes into
one page, two of them used the same name, and Go didn't accept the page. The program took that for a page without a
mistake. Now it stops when Go doesn't accept a page of these tables.

### What the prediction was worth

- **No new kind of mistake showed up.** 35 of 100 had been for one, so the likelier side came true.
- **Fewer than 5 of 100 lines were refused.** It was nearly none. I had expected a message for pointers to arrays, but
  the tables have only pointers to structs, because Go Web's guide allows no other ones.
- **The old version got more than ten pages wrong,** 82 of every fifth one.

## What this doesn't show

- **Two changes after another, or two copies.** Each page makes one copy and one change.
- **Structs that embed others in more than one step,** or a pointer in one of these steps. The tables have only two
  such types, and both mistakes of this kind that anybody has found so far had to do with embedding.
- **Slices and maps.** Their copies share what is in them, in Go, too. Whether Go Web gets that right, the
  [random pages](../WEB-001-random-pages) ask.
