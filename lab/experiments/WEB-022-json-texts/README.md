# WEB-022 Does Go Web read every JSON text like Go, also the wrong ones?

| | |
|---|---|
| **Question** | A page gets JSON from a server that somebody else may have written. For every text, right or wrong, does `json.Unmarshal` in Go Web leave the same values behind as in Go, and does `json.Marshal` write the same text? |
| **Answer** | Open |
| **Repeat it** | `go run ../WEB-001-random-pages -json` on Linux |
| **Date** | 29 December 2026 |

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

That gives 5,663 texts for each of the 57 kinds, 322,791 pairs on 1,930 pages. Each text goes into three structs with two
such fields: a new one, one whose fields share a value, and one that keeps what the texts before left in it. The page
shows whether there was an error, all fields, and what `json.Marshal` makes of them.

**The case that has to fail** is an old version, `50db315`.

## Result

RESULT22

### What the prediction was worth

PREDICTION22

## What this doesn't show

- **What Go Web refuses:** embedded fields, the option `string`, own methods for JSON, `[]byte` and `float32`.
- **The words of an error.** They differ, and Go Web's guide says so.
- **Texts with thousands of levels, and very long ones.** Go Web's own tests have some.
- **Other browsers.** Go Web leaves the first step to the browser's `JSON.parse`, and this ran in Node, which has the
  one of Chrome.
