# The Go that page code can use

This package turns page code into JavaScript modules. It is a translator for a typed part of Go,
not a general Go compiler. It reads your packages with Go's own parser and type checker, translates
what it can translate exactly, and refuses everything else with the file, the line and usually a way
around it. When anything is refused, no file is written.

## What works

| | |
|---|---|
| Types | `bool`, `string`, every type of numbers, structs, slices, arrays, pointers to all of these and to each other, maps with every type of key that Go can compare, functions, channels, interfaces, such as `any`, `error` and `fmt.Stringer` |
| Statements | assignments, `if`, `for`, `range` over integers, slices, arrays, maps, strings, channels and functions, `switch`, type switches, `select`, `break`, `continue` and `goto`, with labels where needed, `return`, `defer`, `go`, and sending to a channel |
| Functions | functions, methods, closures, several results, variadic arguments, functions and methods as values |
| Generic code | functions, types, methods and aliases with type parameters, also what is new in Go 1.27: type parameters for methods |
| Built in | `append`, `cap`, `clear`, `close`, `complex`, `copy`, `delete`, `imag`, `len`, `make`, `max`, `min`, `new`, `panic`, `real`, `recover`, and `print` and `println`, which write to the browser's console, but only the address of what is behind a pointer or in an interface |
| Packages | your own packages and other modules, their variables, and `init` functions, one package after the other as Go starts them |
| `strings`, `bytes`, `slices`, `maps`, `sort`, `cmp`, `unicode`, `unicode/utf8`, `unicode/utf16`, `math/bits`, `container/heap`, `container/list`, `container/ring`, `context`, `encoding/base64`, `io`, `io/fs`, `bufio`, `path`, `html`, `net/url`, `net/netip`, `unique`, `regexp/syntax` | everything except for `Cap` of a `strings.Builder` and `WriteString` of a `strings.Replacer` |
| `time` | everything. The name for `LoadLocation` has to stand in the code |
| `regexp` | everything except for `MatchReader`, `LiteralPrefix` and the methods that read from an `io.RuneReader` |
| `math/big` | everything except for `Bits` and `SetBits` of an `Int`, `GobEncode` and `GobDecode` of a `Float`, and `Scan` |
| `encoding`, `encoding/ascii85`, `encoding/base32`, `encoding/binary`, `encoding/csv`, `encoding/hex`, `encoding/pem`, `hash`, `hash/adler32`, `hash/crc32`, `hash/crc64`, `hash/fnv`, `index/suffixarray`, `mime`, `mime/quotedprintable`, `net/mail`, `net/textproto`, `text/scanner`, `text/tabwriter`, `uuid` | everything except for `FindAllIndex` of a `suffixarray.Index` and `textproto.Dial` |
| `compress/bzip2`, `compress/flate`, `compress/gzip`, `compress/lzw`, `compress/zlib`, `image`, `image/color`, `image/color/palette`, `image/draw`, `image/gif`, `image/jpeg`, `image/png` | everything |
| `crypto`, `crypto/hkdf`, `crypto/hmac`, `crypto/md5`, `crypto/pbkdf2`, `crypto/rand`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512`, `crypto/subtle` | everything |
| `log/slog` | everything except for `Source` of a `Record` and the option `AddSource` |
| `path/filepath`, `io/ioutil` | what needs no files |
| `net` | addresses, such as `ParseIP`, `ParseCIDR`, `ParseMAC`, `SplitHostPort`, `JoinHostPort`, `IPNet` and `TCPAddr`, and the types of the errors |
| `fmt` | `Print`, `Sprint`, `Fprint` and `Append`, each also with `f` and `ln` at the end, `Errorf`, `FormatString`, `Stringer`, `GoStringer`, `Formatter`, `State`. What `Print` writes goes to the browser's console |
| `log` | everything. A logger writes to the browser's console, or to any `io.Writer` |
| `os` | `Args`, `Exit`, the environment, `Expand`, `ExpandEnv`, `Stdout` and `Stderr`, which are both the browser's console, `File` for these two, the errors, and functions such as `IsNotExist`. A page has no files |
| `strconv`, `math`, `math/cmplx`, `math/rand`, `math/rand/v2` | everything |
| `encoding/json` | everything except for `UnmarshalFieldError` and what belongs to the new packages behind it in Go 1.27: their options, the methods `MarshalJSONTo` and `UnmarshalJSONFrom`, and `Kind`, `IsValid`, `Format`, `Compact`, `Indent` and `Canonicalize` of a `RawMessage`. The errors have no field `Type` |
| `errors` | `New`, `Is`, `As`, `AsType`, `Join`, `Unwrap`, `ErrUnsupported` |
| `iter`, `sync` | everything |
| `runtime` | `Error`, the types `PanicNilError` and `TypeAssertionError`, `Gosched`, `Goexit`, `NumGoroutine`, `GOMAXPROCS`, `NumCPU`, `GC` and `KeepAlive` |
| `sync/atomic` | everything except for the functions with `unsafe.Pointer` |
| `embed` | `//go:embed` for one file in a `string` or `[]byte`. For a picture, its address in an element `img` is better: in page code it is two to three times as large |

Assigning a struct or an array copies it, two slices can share their elements, a missing map key
gives the zero value, and an index out of range is an error: what you know from Go stays true.

That goes for the order inside of a line, too. Go's compiler makes the calls in a line first, and
reads most of the other values after them. This shows when a function changes something that stands
next to its call: if `double` writes into the list, `fmt.Println(list[0], double(list))` prints what it
has written. Go doesn't promise this, but page code reads each value at the same moment as Go's
compiler does. In the first value of a package variable, that means one element of a list, an array
or a struct after the other. When a line fails in the middle, the same parts of it have been done.

The key of a map can be a struct, an array, a float or what is in an interface, too. A `map[any]int`
tells `1`, `int8(1)` and `1.0` apart, each NaN is an entry of its own, and a key that can't be compared
stops the page with Go's message. The first such map adds about 250 bytes to a page after
compression. With two integers as its key, such as a place in a grid, it is as fast as in native Go.
With other keys it takes two to five times as long, which is a quarter of a microsecond at most.

A pointer can lead to everything that has a place in Go: to a variable, a field, an element of a slice
or an array, and to another pointer. A slice can look into an array, can go on behind its length,
and can have less room than its list (`s[:n:n]`). A pointer to a struct can become one for another type
with the same fields. So your own `UnmarshalJSON` can read into a second type that has no methods, as
usual: `type plain Options`, and then `json.Unmarshal(data, (*plain)(o))`.

The same goes for interfaces. A value keeps its type in one, a nil pointer in an interface isn't nil,
and an assertion that fails stops the page with Go's message, or gives `false`. A page downloads the
methods of a type for this only if it puts such a value into an interface and also calls the method,
or asks for it, somewhere.

In a module that asks for Go 1.21 or older, or names no version, all rounds of a loop share its
variables, as they did in Go before 1.22. That is so in page code, too, and a file with a line such
as `//go:build go1.21` at its top has the rules of that version.

What can never run isn't part of a page, as in a native program: what stands behind `if debug` where
`debug` is a constant that is false, the other cases of `switch runtime.GOOS`, and what follows a
`return`. It costs a page nothing, and it may use anything that Go has. In a page, `runtime.GOOS` is
`"js"`.

Generic code is translated once for each set of types that a page uses it with, and the page gets
only these. So `Sum[int8]` wraps around like an `int8`, and `Sum[float32]` rounds like a `float32`.
Something in it can work for one type and not for another. The message then says for which one, and
which line of your code needs it.

`defer`, `panic` and `recover` do what they do in Go. The last deferred call runs first, also when a
panic ends the function, and it can change results that have names. `recover` works in the function
that was deferred, and nowhere else. It returns what went into `panic`, and for Go's own mistakes a
`runtime.Error` of the same type and with the same words. So a parser that gives up with a panic
works as it stands, and so does a function that turns every panic into an error. A page's first
`defer` adds about 200 bytes after compression, and `recover` 300 more. A deferred call takes less
than a tenth of a microsecond, and a panic with its `recover` about 3.

A loop can go over a function, such as an `iter.Seq`, and every way out of it works as in Go, also
`return` and `continue` with a label from several such loops inside of each other. If the function
goes on after the loop has ended, the page stops with Go's message.

`strings`, `slices`, `sort`, the others in their row and `time` are translated from the source code
of the Go that builds your page. So `slices.SortFunc` calls your function in the same order as there,
and equal elements end up at the same places. A page downloads only the functions that it calls: less
than 200 bytes after compression for `strings.Fields` or `slices.Sort`, 2 KB for `slices.SortFunc`,
`sort.Slice` or a `bytes.Buffer`, and 3 KB for `unicode.IsLetter`, which knows the letters of all
languages.

`time.Now` asks the visitor's clock, and `time.Local` is the visitor's time zone. So a page can show
each visitor when something begins for them:

```go
b.SetText("begins", time.UnixMilli(s.Begins).Format("Monday, 2 January at 15:04"))
```

An event knows when it happened: `time.UnixMilli(int64(e.Time))`. Use this rather than `time.Now`
where you can, because a test can then compare the page with native Go. The first date that a page
writes adds 2 KB to it after compression if the layout stands in the call, and 6 KB if not. Reading
one with `time.Parse` adds 3 to 4 KB if the layout stands in the call, and 8 KB if not, and the text
for a `time.Duration` half a KB. The first
`time.LoadLocation` adds 6 KB, and each further one less than 1 KB, because what Go knows about a time
zone comes with the page.

`math/rand` and `math/rand/v2` give the same numbers for the same seed as in Go. Without a seed they
begin with a number from the browser that nobody can guess. A dice with `rand.IntN(6) + 1` adds 1 KB
to a page after compression. With a seed, `rand.NewPCG` takes about as much and `rand.NewSource`
8 KB, because it begins with a list of 607 numbers. A test can compare a page with native Go only if its
numbers come from a seed. The time of the event makes a good one:

```go
s.Dice = rand.New(rand.NewPCG(uint64(e.Time), 0)).IntN(6) + 1
```

Go's own code in package `math` decides about the last digit of `math.Sin`, `math.Pow` and the others,
because browsers don't agree about it. These add 1 to 2 KB each, and `math.Sqrt`, `math.Floor` and
`math.Round` nearly nothing.

`net/url` reads and writes addresses as Go does, and that takes a lot of code: 11 KB for `url.Parse`,
4 KB for `url.ParseQuery` or `Encode` of `url.Values`, and 2 KB for `url.QueryEscape`. `web.Path`,
`web.Query` and `web.Fragment` add nearly nothing. `html.UnescapeString` knows the names of all
characters, which takes 16 KB, and `html.EscapeString` needs half a KB.

`regexp` finds what it finds in Go, also of several possible matches, and the time that it takes only
grows with the length of the text, whatever the pattern and the text are. goweb takes a pattern that
stands in the call apart when it builds the page, and refuses a wrong one. So the page only gets the
search: 0.9 KB after compression for `MatchString`, a little more than 1 KB for finding, splitting and
replacing, and 2 KB for places, because Go counts them in bytes and a browser doesn't. Each further
pattern is about as long as in Go. In a list of bytes, the search takes 2.2 KB. A pattern that only the
running page knows brings along the part of Go that reads patterns, 36 KB, and a template for
`ReplaceAllString` that only the running page knows takes 5.6 KB. So a list that a visitor filters by
some words has a smaller page with `strings.Contains` and `strings.ToLower`.

What Go has for data comes from its source code, too, and a page downloads the parts that it calls.
After compression, a hash of `hash/fnv` adds 0.3 KB, `hash/crc32` and `encoding/hex` a little more
than 1 KB, a checksum such as `sha256.Sum256` 3 to 5 KB, and reading CSV 7 KB. Unpacking what `gzip`
has packed takes 9 KB, and packing 21 KB. A PNG takes 37 KB to make. `web/canvas` makes files of
drawings with much less.

`math/big` calculates with the browser's own large integers: 2.7 KB for an `Int`, 4.3 KB for a `Rat`
and 8.6 KB for a `Float`. Numbers with up to 15 digits take twice as long as an `int`, and less time
than in native Go. So a page can calculate with exact prices and fractions.

`log.Println` and its like add 2.3 KB. `log/slog` adds 22 KB for a line of text, and 29 KB as JSON,
because a value in it can have any type. For a line in the browser's console, `fmt.Println` takes
nearly nothing.

JSON follows the rules of Go 1.27, with every option in a tag, embedded fields, the methods of your
own types, and errors with the same words and places. A page downloads the code for its own types:
1 KB after compression for writing a list of structs, 2.4 KB for reading it, and 3.2 KB for both. The
words of the errors need 2.3 KB more, if the page asks for them. A `json.Decoder` adds 9 KB, because
it reads from any `io.Reader`, step by step. What comes with an event is there as a whole, and
`json.Unmarshal` is enough for that.

Functions of a page can wait: for a channel, for a lock, or for the clock. Meanwhile the page hears
everything else, and its other actions run. So a question and its answer can stand in one function:

```go
func remove(s *State, b *web.Browser, e web.Event) {
	b.SetText("question", "Delete it?")
	if <-s.Answers {
		b.Post("deleted", "/delete", "", 5000)
	}
	b.SetText("question", "")
}

func yes(s *State, b *web.Browser, e web.Event) { s.Answers <- true }
```

The goroutines of a page take turns, as in a Go program with one processor (`GOMAXPROCS=1`), and in the
same order: who was started or woken last goes on next, and the others follow one after the other. One
goes on until it waits or ends. As on a server, others can have changed something in the meantime, so
a function that waits may need a lock. What it asks the `Browser` for is done as soon as all of them
wait. When they work for longer, the browser hears clicks and draws every 10 milliseconds, but only
if they wait for each other now and then or call `runtime.Gosched`. Nobody interrupts a loop without
that, and one that waits for another goroutine in such a way never ends.

A goroutine that waits for good is no mistake in a page, because the next event can wake it. A panic
in one stops the page, as in every goroutine of Go. A `web.Job` can have goroutines, too. The browser
ends all of them when its function returns, and if all of them wait for good, the page stops with
Go's words.

`go` adds half a KB to a page after compression, a channel 1 KB together with it, `time.Sleep` 1 KB, a
`sync.WaitGroup` 2 KB, a `time.Ticker` 3 KB, and a `context` with a time limit 7 KB. A page that has none
of these stays as it is, and a lock takes 200 bytes there instead of 1.3 KB. To start a goroutine
takes less than a microsecond, and to hand a value to another one a third of that. A function that can
wait takes 50 nanoseconds more for each call, and all others are as fast as before.

`fmt` prints what it prints in Go, with every verb, flag, width and precision, also when a verb
doesn't fit the value. A page downloads only what its calls need. That is little for strings and
integers in a format that stands in the call, such as `fmt.Sprintf("%d of %s", n, name)`. Values
with a `String` or `Error` method need about 600 bytes after compression, structs, lists, maps and
values in interfaces up to 2 KB, and other verbs than `%v` and `%s` for these 7 KB. A format that
only the running page knows needs all of `fmt`, 9 KB. In the browser's tools, each line in the
console leads to the line of Go that wrote it, unless some code of the page writes half a line with
`Print` or `Printf`.

`log` puts the visitor's date and time in front of a line, and with `log.Lshortfile` the file and the
line of the call. A page's first `log.Println` adds a third of a KB to it after compression.
`log.Fatal` and `os.Exit` end the page's code at once, without its deferred calls, and a visitor sees
the same as after a panic. `os.Getenv` finds only what the page's own code has set with `os.Setenv`,
and `os.Args` is `["js"]`, as for Go's own programs in a browser. So a package that a page shares with
its server can read settings from the environment, as long as it has a value for each one that is
missing.

A `bufio.Scanner` adds 2.5 KB, because it reads from any `io.Reader`. For a text that is there as a
whole, `strings.Split(text, "\n")` adds a tenth of that.

Go computes the variables of all packages when a program starts, also those that a page never uses.
Page code leaves such a variable out if nobody can miss it: its value is made of literals, of operators
that can't fail, and of functions that only make something, such as `errors.New`, `sync.OnceValue`,
`slog.New`, or `regexp.MustCompile` with a constant. So a page and its server can share a package that has
more in it than a page can use. A package of Go's library that is only imported adds nothing to a page.

## What is refused

* **What a job would share:** a package variable that a `web.Job` uses, if the page, a job, or a
  goroutine or timer that start-up code leaves behind can change it or what it holds, or if its first
  value comes from the clock or from chance. The program of a job has package variables of its own, and
  new ones each time. Constants, variables that stay as start-up code leaves them, and errors from
  `errors.New` work. Where goweb can't follow a value, such as one that a function in a variable
  returns, that counts as a change. The standard logger of package `log`, the default one of `log/slog`,
  the environment and `os.Args` are such variables, too. An `init` function can set them for the page and
  its jobs.
* **Types:** `unsafe.Pointer`, and types from the standard library, except interfaces, plain numbers
  such as `time.Duration`, and those in the table.
  A slice can be converted to an array, but not to a pointer to one.
* **Interfaces:** a value whose type has a method that page code lacks, where the page asks for it: a
  `token.Token` of `go/token` in an interface, if something calls `String` on such an interface.
* **What a page doesn't have:** `os.Stdin`, `fmt.Scan` and the functions like it, because a page has no
  standard input: what a visitor types comes with an `Event`. It has no files and no connections of its
  own either, so `os.Open`, `os.ReadFile` and `net.Dial` are refused. `Browser.Fetch` asks the server
  for one, and `//go:embed` makes it a part of the page.
* **Start-up code:** a package variable that a method can come to when Go has only a part of its first
  value ready, such as the length of a list whose elements are computed. Go orders these variables by
  the names in their values, and doesn't see a method that is called through an interface, as
  `fmt.Sprint(x)` does with `String`. Declaring the variable first helps.
* **Calls:** a call in the place for what a loop over a map gives, as in
  `for k, list[next()] = range m`. If `next` changed the map, Go's answer would depend on where the
  entry was in memory.
* **JSON:** structs of the standard library whose fields page code doesn't have, such as a
  `json.UnmarshalTypeError`, the methods `MarshalJSONTo` and `UnmarshalJSONFrom`, the option `embed`
  for a map or a `json.RawMessage`, and the option `format`, which is an error in Go 1.27, too.
* **Constants:** lists that leave out more than 65,536 elements (`[]int{1 << 17: 1}`). A field
  called `_` can only get a constant, and none can be called `__proto__`.
* **Libraries:** every standard function that is not in the table, pointers to variables of the
  standard library, such as `&os.Args`, cgo and assembly.
* **Names:** those with the letter U+2E2F (ⸯ), the only one that Go allows in names and JavaScript
  doesn't. A page whose names have letters that Unicode has got since 2020 doesn't start in browsers
  from that year.
* **Values from outside of the source:** `embed.FS`, `//go:embed` with several files or with `*`, `?`
  or `[`, functions without a body, and variables with `//go:linkname`.
* **Sending twice:** an action for `input` or `change` that sends something to the server, unless its
  code looks at `Restored` in the `web.Event`. When someone comes back to a page, the browser fills in
  the fields again, and page code hears about that without anybody choosing anything.
* **What can't be meant:** names of events, keys and attributes that no browser knows, such as `clik`,
  `Esc` or `className`, an attribute like `disabled` with the value `false`, a time limit below 100
  milliseconds, text for `Post` and `Put` that isn't JSON, and a `web.Request` that no browser sends
  as it stands there, such as one with a `Body` for `GET` or with the header `Cookie`, as far as these
  are constants. Also `Keys` that a browser keeps for itself, such as `Ctrl+n`, `Prevent` where nothing
  can be prevented, a condition for `Match` without brackets, `PushAddress` without an action for
  `popstate`, the address of another website for `PushAddress`, `ReplaceAddress` or `OpenPage`, that of
  a WebSocket for `Listen`, `middle` for the `TextAlign` of a drawing, and the like. An event that
  another script sends needs `Custom: true` in its action.
* **HTML that nobody has checked:** `HTML: true` in a `web.Event` that page code makes itself, any other
  change of this field, and, on a page with `SetHTML`, changes of `Body`. So only what your own server
  has sent as HTML can become a part of the page.

`testdata/refused/page.go` shows each of these with its message, and a test keeps the list true.

## Where a browser differs from Go

A JavaScript number is exact for integers up to 2⁵³ − 1. Where a 64-bit integer goes beyond that,
page code goes on with a `BigInt`. So `int`, `int64`, `uint` and `uint64` give the same results as in
Go, also when they wrap around. But such large numbers are slow: one operation takes about 50
nanoseconds, where others take less than 3.

Where the source shows that an integer stays small, page code calculates as if somebody had written the
JavaScript by hand. That is so for the length of a list, an index in `range`, a variable that counts to
a limit, a letter of a text, what is left of a division, and what a function makes of these with other
small numbers. For parameters, fields, elements of a list, and variables that something points to, only
the type counts. There, one with at most 32 bits is quicker than `int`.

What runs often gets a longer form that takes less time: code in loops in loops, what is called from
there, and the loops of a job. There, page code asks once for a whole formula whether all of its numbers
are small, finds the elements of lists without a call, and keeps a `uint32` in the form that engines
like best. So most calculations take one to three times as long there as JavaScript that somebody wrote
by hand. A hash with 64 bits is an exception, because its numbers are as large as those above.

A JavaScript string has no bytes, so page code works them out and remembers them for the last eight
long texts. A loop over the bytes of a text takes time in proportion to its length, as in Go. Only a
loop that goes back and forth between more than eight long texts reads them again and again.

Nor can it have a byte that is no part of a character, such as the one that `s[:20]` leaves at the
end when an `é` stands there. Page code keeps such bytes in a form of their own, and everything that
Go does with strings does the same with them: two halves that meet again are a character, `==` and
maps tell the bytes apart, and `range` gives U+FFFD. Only what leaves page code has whole characters.
So a visitor sees a � for each of these bytes, and the server and the console get one, as with Go's
JSON. A page whose code can make such a string downloads about 400 bytes more for this. Among others,
`s[:20]` and `"\xff"` do that, and `string(bytes)` if something in the page can cut a character in two,
such as `bytes[:20]`.

There are things that JavaScript doesn't keep, and a browser has less room than Go. Page code stops
with an error in these cases, also where a `recover` waits for it. It never goes on with a different
answer:

* the capacity of a slice, and a slice that goes on behind everything that was written to its list, if
  `append`, `encoding/json` or a conversion such as `[]byte(s)` has made this list, because Go doesn't
  promise how much room there is. After `make`, for arrays and for lists like `[]int{1, 2}`, both work,
* a float that doesn't fit the integer type it is converted to, where Go doesn't say what comes out,
* the bits or the sign of a NaN, which JavaScript doesn't keep,
* a list with more than 110 million elements. A string can have about 500 million letters. What gets
  longer than that step by step stops the page with the browser's own words, and so does a whole
  number of `math/big` with more than a million bits in Firefox and Safari, or a billion in Chrome. A
  million bits are about 315,000 decimal digits,
* calls inside of calls that fill the browser's stack, where Go goes on for millions. How many fit
  depends on the function, because each of its variables takes room. In Chrome, a page has room for
  about 7,500 calls of a function without variables, for 3,300 of one with ten and for 1,500 of one
  with thirty, and a job for half as many. A loop over a function takes the room of four calls, and a
  function that can wait up to twice as much as another one,
* waiting where the browser or JavaScript itself needs an answer at once: in the first value of a
  package variable and in `init`, in the methods for JSON, and in `Error` or `String` of a value that
  somebody has panicked with, when that ends the page. A lock that is free is fine there,
* the file and line that `log.Lshortfile` asks for, if the call of package `log` isn't a direct one:
  when it stands behind `defer` or `go`, or goes through a variable or an interface. The same goes for
  `Output(2, …)`, which asks for the line of the call before,
* code with more inside of each other than a browser can read. Of brackets, calls, `if` and the parts
  of a long sum, 500 work in every browser, of loops and array types 200, and of functions 150. A
  chain of `else if` and a `switch` can have 1,000 conditions, and a function 300 `goto`. One after
  the other, code can have as much of everything as Go's compiler takes.

These differences remain:

* `range` over a map gives the keys in the order in which they were added. Go gives them in a
  different order each time. When `fmt` prints a map with keys of several types in interfaces, one
  type comes after the other, and which one is first can differ from Go, which promises nothing here.
* `append` makes the same room as Go 1.27, which shows when two slices share their elements. Go
  promises none of it, and sometimes chooses otherwise for slices of up to 32 bytes, and for
  `[]rune(s)` with up to 32 letters.
* JSON can go into a struct that is an element of its own list. Then the text of one element changes
  the list that is being read. Page code does what Go 1.27 does, which can also mean to panic. Go 1.26
  gives other results.
* Go may round `x*y + z` once instead of twice on computers with ARM processors, also in a product of
  complex numbers. Browsers always round twice, as Go does on Intel and AMD.
* Go has `math.Exp`, `math.Log` and `math.Hypot` in machine code for some processors. There, the last
  digit of these and of what builds on them, such as `math.Pow` and `math.Sinh`, is sometimes another
  one. Page code gives the same digits as Go does when it is compiled to WebAssembly.
* When a complex number is divided by one with a NaN and an infinite part, a zero in the result can have
  the sign of this NaN, and so can one from `cmplx.Exp`, `Tan` and a few others of `math/cmplx`. In Go,
  the processor decides which sign a NaN from `0/0` has. In page code, every NaN counts as positive
  here, as `math.NaN()` is in Go.
* Go's compiler can put the code of a small function into the line that calls it, and in a few kinds of
  lines this changes the order. These are a map of `any` in which a call stands next to what it changes,
  such as `map[string]any{"a": n, "b": next(&n)}`, a method that is called through an interface with a
  pointer in it, `make` with two calls, and a call with two arguments that both fail, where Go can stop
  at the other one. It can also change the words for a nil pointer in an interface. Page code does what
  Go does without this (`go build -gcflags=-l`).
* `encoding/json` does what it does in Go 1.27, also if an older Go builds the page. Go 1.26 has other
  words for some errors. When a text belongs into a `json.Number` and is no number, it stops there,
  and Go 1.27 reads the rest. Nor does it know some of the options and types.
* Go hands parts of the whole text to `UnmarshalJSON`, and takes the same variable for all keys of a
  map and another one for all its elements. In page code, the method gets a list of its own, and each
  key and element a variable of its own. Only a method that keeps its argument or its receiver can
  notice.
* The verb `%p`, `%v` for a pointer inside of something else, and `println` for a pointer print an
  address. JavaScript has none, so page code makes one up for each thing and keeps it as long as the
  page is open. As in Go, a list has that of its first element, and a struct that of its first field,
  but not if this element or field is a struct or an array itself.
* `fmt` can't print the fields of a `strings.Builder`, a `strings.Replacer`, a `sync.Map`, a
  `sync.Pool`, an `atomic.Pointer`, a `unique.Handle`, or of what `encoding/json` has, because these
  have other fields in page code. The page stops there with a message that names the type. The text of
  an error isn't one of its fields.
* Go 1.27 knows more letters than Go 1.26. If `goweb` itself was built with a newer Go than the one
  that builds the page, it refuses a page that would notice. `go tool goweb` always fits.
* A browser doesn't say what people call their time, so the visitor's time zone gets names such as
  `UTC+1`, as in Go's own programs for browsers. For the same reason, `IsDST` says there whether the
  clock is ahead of the one in winter. In Ireland and Morocco the law sees it the other way round, and
  so does Go. In 38 of about 600 zones, `IsDST` gives another answer for some days since 2010. Date
  and clock are the same as in Go for all times since 1970, as far as the browser knows the newest
  rules. Before 1970, browsers know fewer changes in 104 zones.
* `time.LoadLocation` gives what the Go that builds the page knows about a time zone. Go itself looks
  at the computer that it runs on first, and that can have newer rules.
* `GCD` of a `big.Int` can set one of its results to a zero that Go 1.27 prints as `-0`. In page code,
  it is `0`.
* When a `LogValue` method panics, `log/slog` writes the calls that led there into its line. Page code
  writes `(no stack)` in their place.
* `mime.TypeByExtension` knows the types on Go's own list. On a server, Go also reads the lists of the
  computer that it runs on.
* Settings in `GODEBUG` or in `//go:debug` lines change nothing. Page code does what Go does without
  them.
* The console only has whole lines. What `fmt.Print` leaves without an end shows when the line
  ends, and as a line of its own when the page's code has ended or waits.
* After `os.Stderr.Close()`, `print`, `println` and the message of a panic still show in the console.
* Each start of a `web.Job` runs the `init` functions of its packages once more, in a program of its
  own. What they print shows in the console once, but what a goroutine prints that they start shows
  each time.
* An adapter gets `Effect.Num` as a JavaScript number, rounded if it is beyond 2⁵³ − 1.
* Pointers to two variables or elements of a type without a size, such as `struct{}`, are never equal
  in page code. Go promises nothing about them, and often gives both the same address.
* Go takes the turn away from a goroutine after 10 milliseconds, and page code never does. So a loop
  such as `for !ready.Load() {}` never ends in a page where another goroutine has to set `ready`, and
  nobody can use the page any more. It needs a `runtime.Gosched()` in it.
* After `runtime.Gosched`, Go sometimes lets one of the others go on earlier than page code does. The
  order of goroutines that neither wait for each other nor for a lock isn't promised in Go.
* Browsers let the timers of a page that nobody looks at wait, usually for up to a second, and some of
  them after a few minutes for up to a minute. A ticker then leaves out ticks, as it does in Go when
  nobody takes them.
* When a deferred call fails on the way of another panic, the message names both mistakes, but the
  calls that led there only for the last one.

Two tests look for more of these. `../internal/grid` tries every operation and every function of the
library that page code can use, with every type, at every place and with the values that are most
likely to go wrong. `../internal/conform` has longer page code, in the style of ordinary programs.
Both compare what the browser gives with native Go, and with Go as WebAssembly where native Go gives
several answers. A difference that is not in the lists above is a
mistake in this package.

## What is written in JavaScript by hand

Page code is only Go. These pieces connect it to the browser, and each page downloads only the parts
that it uses:

| File | What it does |
|---|---|
| `start.js` | Starts the page's code, and starts it anew with new variables when another script, such as Turbo, puts the same page into the document again. Tells the code before that its page is gone, also when that is in another file. Keeps what people had written into the fields of a page that such a script takes away, and puts it back after Back. With HTMX, it also remembers how far down that page was, and sees to answers that come too late or not at all. Loads a page again whose old copy shows. Stops when there are two pages at once. |
| `../web/web.js` | Opens the page, once somebody looks at it if the browser has only prepared it. Turns browser events into `web.Event`, finds an element again that another script has replaced, runs one handler at a time, and carries out what the handler asked for: text, attributes, elements, focus, timers, stored data, requests, sizes, conditions of a style sheet, and the question before somebody leaves. Starts jobs, as many at once as there are processors, and ends them. Reads the fields of a form, and tells the page what the browser filled in by itself. Downloads the modules that come later, with their digests and a time limit. When one doesn't come, it asks the server whether the file is still there, and lets the browser send a form that says `Native`. Lets a page save something when the next one takes its place. Stops the page after a mistake, shows the element `goweb-stopped`, and names the action that asked for something impossible. |
| `job.js` | Runs a job of the page in its own program, which browsers call a worker. Hands over its input, and says what it tells, what it returns, and what it panics with. Notices when all of its goroutines wait for good. |
| `../pages/first.js` | Stands in the page itself. Keeps what people click, type, choose and send, and the keys they press, before the code that opens the page is there, also for a page that another script puts into the document. The browser may only send forms that say `Native` in that time. Asks for the code twice more when it doesn't arrive. Sends the first thing that goes wrong to the page's `Report`, if it has one. |
| `../internal/build/hints.js` | Names usual mistakes in the console, on the computer of whoever makes the page. Visitors never download it. |
| `../web/media/media.js` | Plays, pauses and seeks a video, switches captions, and tells page code what the video does and when the browser switched captions itself. Tells the end of a video from a jump over a damaged part, which browsers also report as the end. Says after four seconds that a video waits, and reports it as broken after 15 seconds without anything new. Makes Safari, and WebKit on Linux, wait for data that comes late. |
| `../web/canvas/canvas.js` | Carries out the steps of a drawing. Gives a canvas as many pixels as the screen has in its place, without a change of the page's layout. Draws once more when the size, the screen, the colors of the style sheet, a font or a picture changes. Makes files of drawings, and asks how wide a text is. |
| `../web/rich/rich.js` | Lets people write into an element, turns what each browser makes of it into the same short HTML, cleans what they paste, and tells the looks at the cursor. Shows such a text without letting the browser read HTML. |
| `../web/device/device.js` | Asks the browser for places, notifications, sharing, the clipboard, printing, the whole screen and a screen that stays on, saves files, and talks with other tabs. |
| `../web/socket/socket.js` | Keeps a WebSocket open, and opens it again when it breaks. |
| `../web/gl/gl.js` | Opens a canvas for WebGL 2, runs one shader, and cleans up. |
| `runtime.go` | Small functions for what JavaScript does differently: exact integers, slices, maps, bytes of strings, order of strings, and the digits of numbers. |
| `texts.go` | Searches, splits, joins and trims strings with what the browser has for this. |
| `patterns.go` | Takes the patterns of package `regexp` apart when it builds the page, and searches with them. |
| `numbers.go` | Reads numbers and quoted texts. The browser reads the digits of decimal numbers. |
| `whole.go` | Whole numbers of any size, for package `math/big`. |
| `layout.go` | Reads and writes the records of package `encoding/binary`, with code that is made for each type. |
| `advice.go` | What a page has in place of something in Go's library, for the end of a message. |
| `letters.go` | Upper and lower case, and which letters can be printed, from tables that Go has made. |
| `random.go` | Numbers by chance, from the browser's own. |
| `heat.go` | Quicker forms of some pieces, for jobs, and for pages that have loops in loops. |
| `inline.go` | Whole formulas and elements of lists without calls, where code runs often. |
| `signed.go` | Variables of the type `uint32` as signed numbers, which are quicker in Safari. |
| `pointers.go` | Pointers to variables, fields and elements that aren't structs or arrays. |
| `turns.go` | Lets the goroutines of a page take turns, gives the browser its own turn every 10 milliseconds, and keeps timers and those who wait for a lock. |
| `channels.go` | Channels: sending, receiving, `select` and `close`. |
| `console.go` | The date and time that `log` puts in front of a line, and the end of the page's code with `os.Exit`. |
| `pause.go` | Forms of a few other pieces for functions that can wait, such as `defer` and loops over functions. |
| `jsonread.go`, `jsonwrite.go` | Read and write JSON with Go's rules. `json.go` puts these pieces together for each type. |
| `interfaces.go` | Gives each type that goes into an interface a class in JavaScript, with the methods that the page asks for. |
| `../web/webtest/record.js` | Records the steps of a page for tests. No site contains it. |
| `../internal/grid/grid.js` | Runs the cases of the first test above. No site contains it. |

What page code gets of the standard library is written in Go, too, and translated like page code. Most
of it is the source code of the Go that builds the page. The directory `library` has the rest: the
packages that are tied to Go's own runtime, to the memory or to an operating system, such as `sync`,
`fmt` and `os`, and single functions that a browser does much faster in its own way. `library.go` puts
both together. A function without a body in `library` is one of the small functions above. `fmt` and
`strconv` there follow Go's own source, whose licence is in `library/LICENSE`. A call of `fmt` whose
format is known is taken apart when the page is built, in `print.go`.

A package can bring its own adapter: a comment `//goweb:adapter file.js` names a file next to the Go
code. Its default export takes `{ find, fire, text, leaving, attach }` and returns an object that has a
function for each `Effect.Op` that the package sends. `web/media` is an example, and
`internal/conform/echo` a very short one. If a function of the package has a parameter `action`, a
page can only call it with the name of one of its actions, or with a text that isn't a constant.

An adapter can have parts that only some pages need:

```js
//goweb:if fetch put
const request = (e, init) => { /* ... */ };
//goweb:end
```

The lines in between are left out unless the page's code can send one of these operations. For that,
`Op` has to be written as a constant wherever the page's code makes an `Effect`. If one isn't, every
part stays. A name with a capital letter, such as `Drawing.FillText`, stands for a function or a
method of the package itself, and its part stays for a page whose code uses that. In `web.js`, a few
more words stand for what a page can use, such as `on:click` for an action with this event, `form`
for one with a form, `event:Files` for page code that looks at this field of a `web.Event`, and
`late` for code that comes after the opening. Its first lines name them all.

## How functions wait

JavaScript can't stop in the middle of an ordinary function, but it can in a generator. So a function
becomes a generator if it can come to something that waits: a channel, a lock in a page that has
goroutines, the clock, or a call of a function that can. For a call through an interface, that is
every method with this name and signature, and for a function value every one with this signature
that is used as a value anywhere in the page. All other functions stay ordinary ones. `pause.go`
works this out, and translates the page once more whenever it finds a function that nobody knew of.

A goroutine is such a generator, and `turns.go` calls the next one when it stops. When a goroutine
goes on, the browser goes through all of its functions that have begun and not ended. Each of them
takes some 20 to 130 nanoseconds, and 400 in Firefox 79. So a goroutine that waits 1,000 calls deep
needs about a tenth of a millisecond for that.

Two checks keep the translator from forgetting one of these steps. Whoever calls a generator has to
run it, and behind a `yield*` stands nothing but one call. Otherwise `goweb build` stops.

## How a mistake leads to its line

Next to each file of code lies a source map. For each piece of the file, it names the line of Go that
the piece comes from, and the function as Go names it. It leads to the place that Go itself would
name: the parenthesis of a call, the bracket of an index, the operator of a division. A mistake inside
of the standard library belongs to the line of yours that called it. What the translator adds of its
own has no line. The page doesn't download these maps. Browsers do when somebody opens their tools,
and `goweb where` and `pages.Set.Where` use them to turn a message from a browser into lines of Go.

The code itself has two small changes for this. Safari forgets a function whose last step is a call
before that call begins, so `return f(x)` becomes `return f(x)??null` there. And characters that take
two units of UTF-16 are written with their numbers, because not all browsers count the columns behind
them in the same way.

The test page `../internal/conform/stops` makes every mistake that can stop page code. Each browser
has to report the same calls with the same lines as native Go.

## How the code is divided

What the page's own package needs opens with the page. An action whose function is in another
package can wait: its package becomes a module of its own, which the browser gets the first time one
of its events happens. That is only done when both of these are true:

* It can't be noticed. A package with start-up code that others can see stays in the opening
  module, so that everything starts in the order of Go.
* It pays off. The opening gets smaller after compression, also counting what two modules share.

`goweb report` shows the result for each module, with the reason and the chain of uses that brought
each function in. `--delivery bundle` puts everything into one module, for comparison.

The files are chosen as for `GOOS=js` and `GOARCH=wasm`, because the `go` command knows no other
system for browsers. So `page_js.go` is for the browser alone, and the output is the same on every
computer. Nothing is compiled to WebAssembly.
