# WEB-004 How much ordinary Go does Go Web accept, and is all of that right?

| | |
|---|---|
| **Question** | How much ordinary Go does Go Web accept, and does all of that give the same results as Go? |
| **Answer** | It accepts 223 of 1,054 of Go's own test programs, and about 6 of 100 functions of popular modules. None of the 930 examples that people copy first works as it stands, because they print with `fmt`. When the page shows the results itself, 81 do. All that it accepts is right, also with several packages, and in modules for an older Go, whose loops have another meaning. It refuses the rest with a reason, and none of 11,592 functions makes it fail. Rare mistakes need other tests: random programs found six kinds that none of these programs shows |
| **Evidence** | Level 2: every program ran on Linux, with Go and with Go Web's JavaScript in Node.js. An older version of Go Web had to show four mistakes that we know, and did |
| **Decision** | Interfaces come next, because they open the most Go code. After that come the rest of `strings` and `strconv`, `regexp`, generic code and `fmt`. For people who copy an example, `fmt.Println` that writes to the browser's console comes first |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 29 December 2026 |
| **Next** | Q-12 |

Page code for Go Web is written in a part of Go. Its guide lists what is missing, but a list doesn't
say how much that matters. So this asks programs that know nothing of Go Web.

It goes on from
[EXP-053](https://github.com/gav4you/Golang-Development-Project/tree/claude/project-thread-1i5e5x/lab/experiments/EXP-053-ordinary-go),
which asked the same about an older version, on Linux, Windows and Mac. This one tests the platform in this
repository. [ordinary.yml](../../../.github/workflows/ordinary.yml) repeats it whenever the platform changes,
and it fails if anything is wrong, or if page code can do less than before.

## Prediction

Those of EXP-053, from before its first run: fewer than 2 in 10 of Go's tests are accepted, more than 95 in
100 of these are right and at least one isn't, and page code can use fewer than 1 in 20 functions of popular
modules.

For the examples, written on 29 December, before their first run: none works as it stands. With `println` for
`fmt.Println`, fewer than 1 in 10 of those in the documentation work, and 1 in 5 of the Tour's. When the page shows
the results itself, 15, 40 and 30 in 100 do, of the documentation, the Tour and Go by Example. At most one gives
another result than Go.

Nobody wrote one down for the other parts that are new here: a module for an older Go, programs with several packages,
and naming every function.

## Test

`go run .` asks the platform for eight things:

1. **The language:** a small program for each of 97 features, following the chapters of
   [Go's specification](https://go.dev/ref/spec). They are in [language.txt](language.txt).
2. **The library:** a call of each of the 150 standard functions that most of the 64 modules below
   call. They are in [library.txt](library.txt).
3. **Examples that people copy first:** those in the documentation of Go's packages that are complete programs and say
   what they print, and the programs of [A Tour of Go](https://go.dev/tour/) and
   [Go by Example](https://gobyexample.com/). Nearly all show their results with `fmt`, which page code doesn't have.
   So the test lets `println` show numbers, texts and truth values, takes lists and structs apart, and only
   calculates the rest. Nothing else is changed.
4. **Go's own tests:** all programs in the folder `test` of Go's source that start with `// run`. They
   check themselves and stop with an error if Go does something wrong. The statements that print are taken out. What
   they would have printed is still calculated.
5. **The same programs in a module for Go 1.21.** Before Go 1.22, all rounds of a loop shared one variable.
   37 of the 64 modules ask for such an old Go, so page code that uses them needs the old meaning.
6. **Go's tests with several packages:** 120 folders whose programs import packages of their own.
7. **Popular modules:** 64 modules that a page could want, for dates, texts, money, Markdown, colours,
   geometry and so on, in fixed versions. For each exported function and method, a page that only
   names it says whether page code could use it.
8. **Every function by name:** all functions in 2,128 of Go's own test files, also in those that only have to
   build, and in 64 packages of the standard library. The translator may refuse them, but it has to know why.

Programs that are accepted run twice, with Go and with Node.js, and have to give the same result, also in what
`println` writes. If one is refused, the reasons say which features it needs. From those the program works out in which
order the missing features help most.

**The case that has to come out worse** is an older version of the platform,
[bc87d23](https://github.com/gav4you/go-web/commit/bc87d23), whose mistakes we know. The program asks it about
the language again, every time, and has to find them.

It needs Go 1.26 or newer, Git, Node.js and the network, and takes about 12 minutes.

## Result

With commit [d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf):

| | How many | Right | Refused | Stops at a known limit | Wrong |
|---|---|---|---|---|---|
| Features of the language | 97 | 52 | 40 | 5 | 0 |
| The same, with the older version | 97 | 49 | 39 | 5 | **3**, and 1 crashes the translator |
| Examples that people copy first, when the page shows the results itself | 930 | 81 | 849 | 0 | 0 |
| Go's own tests that a browser could run | 1,054 | 223 | 829 | 2 | 0 |
| Both in a module for Go 1.21 | 1,129 | 269 | 853 | 7 | 0 |
| Go's tests with several packages | 116 | 22 | 94 | 0 | 0 |

Of the 150 most used standard functions, page code can use 21. The first that are missing are
`fmt.Sprintf`, `fmt.Errorf`, `regexp.MustCompile`, `strconv.ParseUint`, `time.Now`, `fmt.Fprintf` and
`strconv.ParseFloat`. So a page can't read or show a price like 2.50.

Of 6,222 functions of popular modules, it can use 285. They belong to 17 of the 64 modules.

Of the 11,592 functions that the last part names, the translator accepts 2,794 and refuses 8,798. A version from
25 December, [539437f](https://github.com/gav4you/go-web/commit/539437f), failed with 11 of them and asked to
report that, for two reasons: a label that is called `_`, and functions without a body, as assembly needs them.
Both are repaired in [5c6e7d6](https://github.com/gav4you/go-web/commit/5c6e7d6) and
[71cd616](https://github.com/gav4you/go-web/commit/71cd616).

[result.txt](result.txt) has everything, with the names, and [programs.txt](programs.txt) what became of each
program.

### What people copy first

| | Programs | Work as they stand | With `println` instead of `fmt.Println` | When the page shows the results itself |
|---|---|---|---|---|
| The documentation of Go's packages | 768 | 0 | 12 | 25 |
| A Tour of Go | 79 | 0 | 14 | 42 |
| Go by Example | 83 | 0 | 9 | 14 |

So the first thing that somebody tries is refused, also "Hello, World". The message says what to use:
`println writes to the browser's console`. That is enough for 35 of the 930 examples. The others print with a format, or
print a list, a struct or a map, and `println` can't do that. With `fmt.Print`, `Println` and `Printf`, 81 would work as
they stand.

The Tour's first chapter works then, but for two programs. In its later chapters, interfaces, goroutines, `cap`, slices
of arrays and `math.Pow` are in the way. In the documentation it is the package that each example is about: 12 of the 57
examples for `strings` work, 2 of the 31 for `strconv`, and none for `bytes` (67), `slices` (41), `time` (39), `sort` (19)
and `maps` (10). With the rest of `strings`, `strconv`, `unicode`, `bytes`, `sort` and `slices`, 31 in 100 of them would
work.

Two of the predictions were wrong: only 3 in 100 of the documentation's examples work, not 15, and 17 in 100 of Go by
Example, not 30.

### What would open the most

The numbers are the share that is accepted when a feature is there, together with those before it. In
the modules, every module counts the same.

| Go's own tests, 21% now | | Popular modules, 6% now | |
|---|---|---|---|
| Interfaces, with type switches and own error types | 28% | Interfaces, with type switches and own error types | 12% |
| Generic types and functions | 35% | The rest of `strings`, `strconv`, `unicode`, `bytes`, `sort`, `slices` | 17% |
| `defer` and `recover` | 41% | `regexp` | 23% |
| Pointers to other things than structs | 46% | Generic types and functions | 28% |
| Goroutines and channels | 50% | `fmt` | 33% |
| Files, network and system | 55% | `time` | 37% |
| `unsafe` and assembly | 60% | Files, network and system | 41% |
| `fmt` | 66% | The rest of `math` | 44% |

Go's tests are about the language and hardly use the library. The modules show what people call. Both
say interfaces first: 49% of the modules' functions need them, if every module counts the same. Goroutines
matter for Go's tests, and only for 3% of the modules' functions.

## What this doesn't show

- What is rarely wrong. In the same version, random programs found six kinds of code that give another answer than
  Go. They are gap 19 of [the coverage page](../../COVERAGE.md#what-to-close-first), and none of the programs here
  shows them. EXP-053 asked a still older version, in which reading the code had found
  [25 kinds of mistakes](https://github.com/gav4you/Golang-Development-Project/commit/abb6956f9dafba37f9061b055d7ce28ccc7ce358),
  and found none of them. Programs from elsewhere show well what is missing. For rare mistakes there are
  random pages.
- That a function works, if page code can use it. In the last two parts, the program only asks the translator,
  and doesn't call them.
- How often people write each of these things in the code of a page. No list of such code exists, so
  Go's tests, examples and popular modules stand in for it.
- The two programs about generic code that the Tour has had since 2022. Its own small module, which this test loads, is
  from May 2021. Two others are left out: one never ends, as it should, and one says on which system it runs.
- The modules that people didn't write for pages, such as servers and databases. They are left out.
- Browsers. The JavaScript runs in Node.js, and Go Web's own checks compare that with browsers.

## What follows

When the platform accepts more, `go run . -update` writes the new results. To ask another copy of the
platform, or only one part:

```sh
go run . -goweb DIR           # DIR has the folder platform
go run . -only tests -v       # name every program and what is in its way
```
