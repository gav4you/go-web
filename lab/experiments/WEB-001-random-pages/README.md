# WEB-001 Does Go Web give the same answers as Go on pages that nobody wrote?

| | |
|---|---|
| **Question** | Does the Go Web in this repository ever give another answer than Go on random pages? |
| **Answer** | Open |
| **Repeat it** | `go run .` on Linux, Windows and Mac |
| **Date** | 25 December 2026 |

This goes on from
[EXP-052](https://github.com/gav4you/Golang-Development-Project/blob/9f463ff728a7d1515ae77073bf426c35a55ec0eb/lab/experiments/EXP-052-random-pages/README.md),
which found 16 kinds of mistakes in Go Web on 25 December 2026. All of them are repaired in
[d8710c3](https://github.com/gav4you/go-web/commit/d8710c3). EXP-052 keeps its versions and its result. This one
always tests the Go Web in this repository, so it can say after every change whether something broke.

## Prediction

Written on 25 December 2026, before the first of 30,000 new numbers runs with `d8710c3`. They make about 26,000
pages.

In 25,202 pages, the version before showed one kind of mistake, and that one only once. A rule of statistics
(Good and Turing) says that the next page then has a chance of about one in 25,202 to show a kind that nobody has
seen. So:

- More likely than not, about 64 of 100, at least one more kind shows up.
- If there are more than three, the rule doesn't fit, most likely because what Go Web learned in the meantime
  brought new mistakes.
- If there is none, that's good news, but it still allows one wrong page in 8,700.

## Test

`go run .` compares three things. Each page runs with Go and, translated by Go Web, with Node.js, and both write
down what they see on the way:

1. **The case that has to fail:** the small pages with an old version of Go Web, `3d8921d`, which has two of these
   mistakes. If the program doesn't notice exactly these two, it stops, because then it proves nothing.
2. The 24 small pages in [testdata](testdata): one for every mistake that was ever found, and one that has to stop
   while it starts. None of them may be refused.
3. 500 random pages. Go Web may refuse one with a reason, or stop it with a message that its guide lists. Anything
   else that isn't like in Go is a mistake.

The same number always gives the same page, so other numbers are other pages:

```sh
go run . -seed 5000 -pages 1000           # other pages, about 700 in a minute
go run . -seed 5000 -pages 1000 -shrink   # and makes those that fail as small as possible
go run . -page testdata/left-replaced.go  # only this one
go run . -goweb DIR                       # with the Go Web in another folder
```

A new mistake gets its smallest page into `testdata`, so that it can't come back.
