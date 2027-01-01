# WEB-004 How much ordinary Go does Go Web accept, and is all of that right?

| | |
|---|---|
| **Question** | How much ordinary Go does Go Web accept, and does all of that give the same results as Go? |
| **Answer** | It accepts 228 of 1,054 of Go's own test programs, and about 8 of 100 functions of popular modules. None of the 930 examples that people copy first works as it stands, because they print with `fmt`. When the page shows the results itself, 87 do. All that it accepts is right but for one thing, also with several packages, and in modules for an older Go, whose loops have another meaning. It refuses the rest with a reason, and none of 12,252 functions makes it fail. Of the 10,265 names in Go's library, page code can use exactly the 43 functions that the guide names. The one thing is JSON with `json.Number`, a number that Go keeps as a text: two of the tests that Go has for its own packages found it. Rare mistakes need other tests, too: random programs found six kinds in the version before, and none of these programs had shown them |
| **Evidence** | Level 2: every program ran on Linux, with Go and with Go Web's JavaScript in Node.js. An older version of Go Web had to show four mistakes that we know, and did |
| **Decision** | `json.Number` has to be repaired or refused. Interfaces come next, because they open the most Go code, and `fmt` needs them: it takes values of any type. Then `fmt` itself, for people who copy an example. After that come the rest of `strings`, `strconv`, `sort`, `slices` and `bytes`, generic code and `defer` |
| **Repeat it** | `go run .` on Linux, every week |
| **Date** | 30 December 2026 |
| **Next** | Q-12 |

Page code for Go Web is written in a part of Go. Its guide lists what is missing, but a list doesn't
say how much that matters. So this asks programs that know nothing of Go Web.

It goes on from
[EXP-053](https://github.com/gav4you/Golang-Development-Project/tree/claude/project-thread-1i5e5x/lab/experiments/EXP-053-ordinary-go),
which asked the same about an older version, on Linux, Windows and Mac. This one tests the platform in this
repository. [ordinary.yml](../../../.github/workflows/ordinary.yml) repeats it whenever the platform changes,
and it fails if something else is wrong than here, or if page code can do less than before.

## Prediction

Those of EXP-053, from before its first run: fewer than 2 in 10 of Go's tests are accepted, more than 95 in
100 of these are right and at least one isn't, and page code can use fewer than 1 in 20 functions of popular
modules.

For the examples, written on 29 December, before their first run: none works as it stands. With `println` for
`fmt.Println`, fewer than 1 in 10 of those in the documentation work, and 1 in 5 of the Tour's. When the page shows
the results itself, 15, 40 and 30 in 100 do, of the documentation, the Tour and Go by Example. At most one gives
another result than Go.

For the tests that Go has for its own packages, from the same day, before their first run: those that use a package from
outside are 600 to 900 functions and about 800 lines. Page code can run fewer than 3 in 100 of the functions and none of
the lines, and all that it can run pass. Most of the others need more functions of the package itself, then interfaces
and generic code.

Nobody wrote one down for the other parts that are new here: a module for an older Go, programs with several packages,
every name in the library, and naming every function.

## Test

`go run .` asks the platform for ten things:

1. **The language:** a small program for each of 97 features, following the chapters of
   [Go's specification](https://go.dev/ref/spec). They are in [language.txt](language.txt).
2. **The library:** a call of each of the 150 standard functions that most of the 64 modules below
   call. They are in [library.txt](library.txt).
3. **Every name in the library:** the functions, methods, variables, types and constants of 177 packages, as a browser
   would get them. A page for each name uses it, and for a function, one more page takes it as a value. The answers have to
   fit the table in the [translator's guide](../../../platform/emit/README.md). Then a page prints all constants that
   page code can use, and Go does the same in Node.js. And each type that page code can use is written as JSON and read
   from it, because Go treats some of them in a way of their own.
4. **Examples that people copy first:** those in the documentation of Go's packages that are complete programs and say
   what they print, and the programs of [A Tour of Go](https://go.dev/tour/) and
   [Go by Example](https://gobyexample.com/). Nearly all show their results with `fmt`. As long as page code doesn't
   have that, the test lets `println` show numbers, texts and truth values, takes lists and structs apart, and only
   calculates the rest. Nothing else is changed. With a version that has `fmt.Println`, they run as they stand.
5. **Go's own tests:** all programs in the folder `test` of Go's source that start with `// run`. They
   check themselves and stop with an error if Go does something wrong. The statements that print are taken out. What
   they would have printed is still calculated.
6. **The same programs in a module for Go 1.21.** Before Go 1.22, all rounds of a loop shared one variable.
   37 of the 64 modules ask for such an old Go, so page code that uses them needs the old meaning.
7. **Go's tests with several packages:** 120 folders whose programs import packages of their own.
8. **The tests that Go has for its own packages,** such as `TestIndex` for `strings`. Many of them look at hundreds of
   results. This takes 1,231 functions that need nothing but what every program can use, from 39 packages, and 760
   lines of the table with which Go tests `fmt.Sprintf`. They get a small stand-in for Go's package `testing`, which
   only remembers whether a test has found a mistake. What it would say about it is taken out, because that needs `fmt`.
9. **Popular modules:** 64 modules that a page could want, for dates, texts, money, Markdown, colours,
   geometry and so on, in fixed versions. For each exported function and method, a page that only
   names it says whether page code could use it. Generic ones get types that fit.
10. **Every function by name:** all functions in 2,148 of Go's own test files, also in those that only have to
    build, and in 65 packages of the standard library. The translator may refuse them, but it has to know why.
    Generic ones are among them where the test finds types that fit.

Programs that are accepted run twice, with Go and with Node.js, and have to give the same result, also in what
`println` writes. If one is refused, the reasons say which features it needs. From those the program works out in which
order the missing features help most.

**The case that has to come out worse** is an older version of the platform,
[bc87d23](https://github.com/gav4you/go-web/commit/bc87d23), whose mistakes we know. The program asks it about
the language again, every time, and has to find them.

It needs Go 1.26 or newer, Git, Node.js and the network, and takes about 9 minutes.

## Result

With commit [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | How many | Right | Refused | Stops at a known limit | Wrong |
|---|---|---|---|---|---|
| Features of the language | 97 | 52 | 40 | 5 | 0 |
| The same, with the older version | 97 | 49 | 39 | 5 | **3**, and 1 crashes the translator |
| Examples that people copy first, when the page shows the results itself | 930 | 87 | 843 | 0 | 0 |
| Go's own tests that a browser could run | 1,054 | 228 | 824 | 2 | 0 |
| Both in a module for Go 1.21 | 1,129 | 274 | 848 | 7 | 0 |
| Go's tests with several packages | 116 | 22 | 94 | 0 | 0 |
| The tests that Go has for its own packages | 1,991 | 26 | 1,962 | 1 | **2** |

Of the 150 most used standard functions, page code can use 31. The first that are missing are
`fmt.Sprintf`, `fmt.Errorf`, `regexp.MustCompile`, `strconv.ParseUint`, `time.Now`, `fmt.Fprintf` and
`strconv.ParseFloat`. So a page can't read or show a price like 2.50.

Of all names in the library, page code can use:

| | In 177 packages | Page code can use |
|---|---|---|
| Functions | 1,889 | 43, and 38 of them also as values |
| Methods | 3,686 | 0 |
| Variables, such as `io.EOF` | 483 | 0 |
| Types | 1,131 | 203 |
| Constants | 3,076 | 3,076 |

The 43 functions are exactly those that the guide names. All constants have the same value as in Go. Of the types, the
guide promises only the plain numbers. Those are 128, and 75 others work as well: texts, lists, functions, tables and one
truth value. With 200 of them, JSON is the same as in Go for 153, refused for 46, and wrong for one, `json.Number`. So
the mistake that [Go's own tests](#the-tests-that-go-has-for-its-own-packages) found is the only one of its kind.

Of 6,222 functions of popular modules, it can use 444. They belong to 21 of the 64 modules. In the version before,
[d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf), it was 285. The exact functions of `math` made the difference.

Of the 12,252 functions that the last part names, the translator accepts 2,898 and refuses 9,354. A version from
25 December, [539437f](https://github.com/gav4you/go-web/commit/539437f), failed with 11 of them and asked to
report that, for two reasons: a label that is called `_`, and functions without a body, as assembly needs them.
Both are repaired in [5c6e7d6](https://github.com/gav4you/go-web/commit/5c6e7d6) and
[71cd616](https://github.com/gav4you/go-web/commit/71cd616).

[result.txt](result.txt) has everything, with the names, and [programs.txt](programs.txt) what became of each
program.

### What people copy first

| | Programs | Work as they stand | With `println` instead of `fmt.Println` | When the page shows the results itself |
|---|---|---|---|---|
| The documentation of Go's packages | 768 | 0 | 12 | 31 |
| A Tour of Go | 79 | 0 | 14 | 42 |
| Go by Example | 83 | 0 | 9 | 14 |

So the first thing that somebody tries is refused, also "Hello, World". The message says what to use:
`println writes to the browser's console`. That is enough for 35 of the 930 examples. The others print with a format, or
print a list, a struct or a map, and `println` can't do that. With `fmt.Print`, `Println` and `Printf`, 87 would work as
they stand.

The Tour's first chapter works then, but for two programs. In its later chapters, interfaces, goroutines, `cap`, slices
of arrays and `math.Pow` are in the way. In the documentation it is the package that each example is about: 12 of the 57
examples for `strings` work, 2 of the 31 for `strconv`, and none for `bytes` (67), `slices` (41), `time` (39), `sort` (19)
and `maps` (10). With the rest of `strings`, `strconv`, `unicode`, `bytes`, `sort` and `slices`, 33 in 100 of them would
work.

Two of the predictions were wrong: only 4 in 100 of the documentation's examples work, not 15, and 17 in 100 of Go by
Example, not 30.

### The tests that Go has for its own packages

| | Tests | Right now | Wait only for more of the package itself |
|---|---|---|---|
| The table for `fmt.Sprintf`, line by line | 760 | 0 | 753 |
| `fmt`, the other tests | 48 | 0 | 23 |
| `strings` | 60 | 3 | 23 |
| `strconv` | 34 | 0 | 7 |
| `bytes` | 84 | 0 | 45 |
| `unicode`, `utf8` and `utf16` | 47 | 1 | 33 |
| `sort`, `slices`, `maps` and `cmp` | 104 | 0 | 49 |
| `math`, `math/bits` and `math/cmplx` | 120 | 17 | 68 |
| `math/big` | 117 | 1 | 78 |
| `math/rand` and its `v2` | 26 | 0 | 7 |
| `time` | 98 | 0 | 54 |
| `regexp` | 35 | 0 | 11 |
| `net/url` and `path` | 33 | 0 | 23 |
| `bufio` and `io` | 118 | 0 | 32 |
| `html`, both templates, `text/tabwriter` and `text/scanner` | 122 | 0 | 37 |
| `encoding/json`, `base64`, `hex`, `csv` and `binary` | 132 | 2, and **2 are wrong** | 27 |
| `errors`, `iter`, `container/heap` and `list`, `hash/crc32` and `fnv` | 53 | 2 | 9 |

Both wrong ones are about `json.Number`. That is a text for Go's language, but its JSON is a number. Go Web takes it for
an ordinary text:

| | Go | Page code |
|---|---|---|
| The price `json.Number("12.50")`, sent as JSON | `12.50` | `"12.50"` |
| No price yet, sent as JSON | `0` | `""` |
| `json.Number("twelve")`, sent as JSON | an error | `"twelve"` |
| `12.50`, read from JSON | the text `12.50` | an error |

It was the same in the version before. Nothing else in this lab had shown it. It's gap 23 of
[the coverage page](../../COVERAGE.md#what-to-close-first).

Hardly any of the others can say something about today's version. But they are ready for the next one: as soon as page
code has a function, Go's own tests for it run here, too, and one mistake in it is enough to stop this experiment. To see
that they notice mistakes, we put four into a copy: `math.Ceil` rounded down, `math.Mod` lost its sign, `math.Max` forgot
that infinity is more than something that isn't a number, and `math.RoundToEven` rounded 2.5 up. All four were found, each
by the test for that function.

The one that stops, `TestSignbit`, asks for the sign of something that isn't a number. JavaScript doesn't keep that, and the
[translator's guide](../../../platform/emit/README.md) says so.

Two of the predictions were wrong. The first run took only the tests that use a package from outside, and page code
accepted 24 of these 762 functions. That is 3 in 100, and not fewer. All 24 passed or stopped at the known limit. But
among the 469 functions that test a package from inside, which came next, were the two wrong ones.

### What would open the most

The numbers are the share that is accepted when a feature is there, together with those before it. In
the modules, every module counts the same.

| Go's own tests, 22% now | | Popular modules, 8% now | |
|---|---|---|---|
| Interfaces, with type switches and own error types | 29% | Interfaces, with type switches and own error types | 15% |
| Generic types and functions | 37% | The rest of `strings`, `strconv`, `unicode`, `bytes`, `sort`, `slices` | 20% |
| `defer` and `recover` | 44% | `regexp` | 25% |
| Pointers to other things than structs | 50% | Generic types and functions | 30% |
| `fmt` | 56% | `fmt` | 34% |
| `panic` with a value that isn't a text | 62% | `time` | 39% |
| Goroutines and channels | 67% | Files, network and system | 43% |
| Files, network and system | 73% | Pointers to other things than structs | 47% |

Go's tests are about the language and hardly use the library. The modules show what people call. Both
say interfaces first: 50% of the modules' functions need them, if every module counts the same. Goroutines
matter for Go's tests, and only for 3% of the modules' functions.

## What this doesn't show

- What is rarely wrong. In the version before, [d62ddaf](https://github.com/gav4you/go-web/commit/d62ddaf), random
  programs found six kinds of code that gave another answer than Go, and none of the programs here had shown them. In
  this one, four other rare kinds are left: gap 19 of
  [the coverage page](../../COVERAGE.md#what-to-close-first). One of Go's own tests found the fourth, when a later
  version could run it. EXP-053 asked a still older version, in which reading the code had found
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
- All that Go tests in its packages. Of their 1,569 functions, 320 need something that only Go itself may use, and 18
  more skip themselves or don't pass here.
- Browsers. The JavaScript runs in Node.js, and Go Web's own checks compare that with browsers.

## What follows

When the platform accepts more, `go run . -update` writes the new results. To ask another copy of the
platform, or only one part:

```sh
go run . -goweb DIR           # DIR has the folder platform
go run . -only tests -v       # name every program and what is in its way
```
