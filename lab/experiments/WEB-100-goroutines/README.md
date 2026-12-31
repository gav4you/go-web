# WEB-100 Can page code have goroutines and channels as in Go?

| | |
|---|---|
| **Question** | Can page code use goroutines, channels, `select`, locks and timers, and give the answers that Go gives? |
| **Answer** | Open |
| **Evidence** | None yet |
| **Decision** | None yet |
| **Repeat it** | `go run .` on Linux, Windows and Mac |
| **Date** | 2026-12-31 |
| **Next** | Q-12, Q-14 |

## Prediction

Written on 31 December 2026, before the first run.

JavaScript has one thread, and nothing in it can stop in the middle of a function, apart from a generator. So a
function that can wait becomes a generator, and all others stay what they are. A scheduler of our own then lets one
goroutine run at a time, and another one when the first has to wait. Go does the same when it has only one thread, as it
has in a browser as WebAssembly.

1. **Answers.** Programs whose result doesn't depend on the order of their goroutines give the same as native Go. I
   expect no difference that stays, and between 5 and 20 mistakes on the way. Most of them will be where the
   translator puts a function of its own around a piece of code, because nothing can wait inside of that.
2. **Order.** With the rules of Go's own scheduler (what was woken last runs next, and all others in their turn), even
   the order in which goroutines print is that of Go as WebAssembly. Where `select` can choose, Go takes a
   random case, and so do we.
3. **Everything as a generator.** If every function of a page is translated as one that can wait, all tables of
   the platform still give the answers of Go. That asks each construct in the new form.
4. **Size.** The first goroutine adds 700 to 1,000 bytes to a page, compressed. Pages without one don't change
   by a single byte.
5. **Speed.** A call that can wait takes 3 to 10 times as long as an ordinary one, and sending something through a
   channel 100 to 300 ns.

What would change my mind: if ordinary programs from A Tour of Go, Go by Example or Go's own tests had to be written in
another way to work, or if functions that can wait couldn't call each other 1,000 levels deep.

## Test

…

## Result

…

## What this doesn't show

…
