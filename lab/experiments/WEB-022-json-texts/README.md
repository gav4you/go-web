# WEB-022 Does Go Web read every JSON text like Go, also the wrong ones?

| | |
|---|---|
| **Question** | A page gets JSON from a server that somebody else may have written. For every text, right or wrong, does `json.Unmarshal` in Go Web leave the same values behind as in Go, and does `json.Marshal` write the same text? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -json` on Linux |
| **Date** | 30 December 2026 |

Go and JavaScript read the same JSON with different rules. Go takes `{"NAME": 1}` for a field called `name`, reads both
values if a name comes twice, says no to `1.0` where an integer belongs, and still reads the rest after a mistake.
JavaScript does none of that, so Go Web has code of its own for it. The random pages have few texts in JSON, and still
found a mistake there: a text that goes into a list which is in its own element.

## Prediction

Written on 29 December 2026 at 19:29 UTC, before the first run. It is about `a7727b1`, the newest Go Web:

- **At least one new kind of mistake shows up:** 40 of 100. The code has many tests already, but each of them has a few
  texts that somebody thought of.
- **If there is one, it is about what stays behind after an error:** 60 of 100. Whether there is an error is easy to
  test, and what the struct has afterwards is easy to forget.
- **Go Web refuses none of the pages:** 90 of 100. Its guide allows all these types.
- **Go never disagrees with itself:** 97 of 100, because its library does all the work here.
- **The case that has to fail does:** `50db315` gets more than 100 pages wrong: 90 of 100.

## Test

`go run ../WEB-001-random-pages -json` puts together the tables in [json](../WEB-001-random-pages/json):

- **337 values,** such as `-0`, `1e400`, `"\ud800"`, `[1,"a"]`, `{"x":1,"X":2}` and `nul`. 61 of them aren't JSON at
  all.
- **15 places** around a value, such as `{"A":[1,@]}`, and 36 more for 18 of the values: other names, two values for one
  name, letters before and after the text, and texts that end too early.
- **57 kinds of fields,** each with a value that is there before: integers of all sizes, numbers, texts, structs,
  pointers, lists, arrays and maps, one in the other, and a struct with 21 fields and all kinds of names.

That gives 5,663 texts for each of the 57 kinds, 322,791 pairs on 1,930 pages. Each text goes into three structs with
two such fields: a new one, one whose fields share a value, and one that keeps what the texts before left in it. The
page shows whether there was an error, all fields, and what `json.Marshal` makes of them.

**The case that has to fail** is an old version, `50db315`.

## Result

On 29 December 2026, with [6d62660](https://github.com/gav4you/go-web/commit/6d62660):

| | Pages |
|---|---:|
| The same as in Go | 1,930 |
| **Another answer, a crash, or a stop where Go goes on** | **0** |
| All | **1,930** |

They write down 13,280,529 results.

**The old version failed,** as it had to: of every twentieth page, 97 in all, `50db315` got 70 wrong, and its translator
crashed on four more. It says that there is no error where Go finds one and the other way round, or leaves something
else in a list or a map.

**What went wrong on the way:** The first run, with [a7727b1](https://github.com/gav4you/go-web/commit/a7727b1), looked
the same, but it proved less than half of that. The program kept only the first 3,000 results of a page, and 57 of 100
came after them. So nobody compared the texts on the second half of most pages, and the old version seemed to
get only 47 pages wrong. Now the program compares all of them, and says so if a page ever has too many.

Then the program couldn't tell half a letter from U+FFFD, which Go puts in its place, see
[WEB-001](../WEB-001-random-pages/README.md#what-went-wrong-on-the-way). Nine of the 337 values have half letters. So
all 1,930 pages ran again on 30 December, with a program that can, and all of them are right.

### What the prediction was worth

- **No new kind of mistake showed up.** I had given that 60 of 100.
- **Go Web refused none of the pages.** I had given that 90 of 100.
- **Go never disagreed with itself.** I had given that 97 of 100.
- **The old version got more than 100 pages wrong,** if the others are like every twentieth one, where it was 70 of
  97. I had given that 90 of 100.

The mistakes with JSON that the [random pages](../WEB-001-random-pages#20000-numbers-with-better-pages) found need a
list that is in its own element, and none of the fields here starts with one.

## What this doesn't show

- **What Go Web refuses:** embedded fields, the option `string`, own methods for JSON, `[]byte` and `float32`.
- **The words of an error.** They differ, and Go Web's guide says so.
- **Texts with thousands of levels, and very long ones.** Go Web's own tests have some.
- **Other engines.** Go Web leaves the first step to the browser's `JSON.parse`. This ran in Node.js, which has the one
  of Chrome. [WEB-030](../WEB-030-random-pages-in-browsers) ran the same pages in Firefox and in the engine of Safari,
  and they were right there, too.
