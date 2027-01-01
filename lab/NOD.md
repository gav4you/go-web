# What Nod met

[Nod](https://the-breslov-yeshiva.github.io/Nod/) is a wiki with comments, teams and projects. It is the
first website outside of this repository whose page code runs on Go Web, and it is published on GitHub
Pages. This page lists what was in its way, and what is still open. Everything was tried on 1 January 2027.

| | Commit | |
|---|---|---|
| `main` | [d6fc5fc](https://github.com/gav4you/go-web/commit/d6fc5fc) | What Nod uses |
| Pull request 6 | [e7c5546](https://github.com/gav4you/go-web/commit/e7c5546) | [Ordinary Go in page code](https://github.com/gav4you/go-web/pull/6), not merged |
| `claude/go-web-quick` | [316db03](https://github.com/gav4you/go-web/commit/316db03) | Goes on from there, without a pull request |

## In short

- **Nod works on `main`**, with ways around what is missing. It has no script of its own.
- **Pull request 6 has nearly everything that Nod missed.** Nod builds with it unchanged, and its tests pass.
- **Its checks fail in most browsers**, so Nod can't move to it yet. That is the first thing to repair.

## What to do first

1. **Get the checks of pull request 6 to pass.** See [below](#the-failed-checks-of-pull-request-6).
2. **Tag a version** once it is merged. There is none, so Nod depends on
   `v0.0.0-20270101075004-d6fc5fc92115`, and nothing tells its makers what changed.
3. **Try a real phone** ([Q-07](QUESTIONS.md#next)). Nod's public address can serve for that. So far it was
   only tried in Chromium, in windows as wide as a phone and a computer.

## Missing on `main`

"Builds" means that page code with it was translated. What it does in a browser was not tried here.

| What is missing | What Nod does, or would need | Pull request 6 |
|---|---|---|
| News from the server | Comments of other people can't appear by themselves, so Nod keeps them in one browser | `Listen` builds |
| Where somebody tapped | A comment belongs to a section, not to a place in it | `Event.X` and `Event.Y` build |
| Taking one element out, or moving it | Lists are emptied and built again. That takes the focus away, so Nod compares what it drew last and only draws changes | `Remove` and `MoveBefore` build |
| Lists that change by key | The same | Only on `claude/go-web-quick`: `Arrange` builds |
| Scrolling to an element | `Focus` on the section, then `Focus` on the title of the comment, because the first one scrolls | `Reveal` builds |
| How wide the window is | The menu is open at first on a computer and closed on a phone. Nod keeps one state for each, and style sheets choose | `Match` builds |
| Files and pasted text | No screenshots in comments | `Event.Files` builds, and `Event.Value` has pasted text, as its comment says |
| Selecting the text of a field | The name of a new project has to be deleted by hand | Only on `claude/go-web-quick`: `Select` builds |

## Go that `main` refuses

All of these build with pull request 6.

| Refused | What Nod does |
|---|---|
| `strings.Cut`, `TrimPrefix`, `TrimRight`, `EqualFold`, `strings.Builder` | `Index`, slices of strings, `ToLower` and `+` |
| `fmt.Sprintf` | `+` and `strconv.Itoa` |
| `slices.Sort`, `sort.Slice` | Nothing in Nod is sorted |
| `strconv.ParseFloat` | Only whole numbers |
| `time.UnixMilli`, and so every date | "3 h ago", calculated by hand |
| Generic functions | One function for each type |

Two messages say what to write instead: those for `fmt.Sprintf` and `time.UnixMilli`. The others only say
that page code can't use the function. `go vet` and `go test` accept all of this code, so a mistake shows only
when `goweb build` runs.

## The failed checks of pull request 6

[This run](https://github.com/gav4you/go-web/actions/runs/53121652984) is from 1 January 2027, for commit e7c5546.
Chromium 83 and 86, Firefox 79 and Go on Linux passed.

| Where | Failed at least once |
|---|---|
| Chromium, Linux | `same-library` |
| Chrome, Windows | `jobs-left`, `jobs-rules`, `offline-off`, `same-library`, `same-logged`, `zones` |
| Edge, Windows | `jobs-left`, `offline-off`, `same-library`, `same-logged`, `zones` |
| Firefox, Linux | `address`, `events`, `news`, `offline-tabs`, `requests`, `swap-back-turbo`, `unheard` |
| Firefox, Windows | `address`, `events`, `news`, `offline-rules`, `requests`, `same-library`, `same-logged`, `swap-back-turbo`, `unheard`, `zones` |
| WebKit, Linux | `early`, `offline-beside`, `offline-cached`, `offline-off`, `offline-open`, `offline-tabs`, `offline-through`, `stream`, `swap-back-turbo` |
| WebKit, macOS | `canvas`, `events`, `html`, `offline-beside`, `offline-cached`, `offline-login`, `offline-off`, `offline-tabs`, `offline-through`, `swap-back-turbo` |
| Safari, macOS | `early`, `events`, `fail-opening`, `offline-cached`, `offline-tabs`, `swap-back-turbo` |
| Android 15, emulated | `address`, `canvas`, `clipboard`, `early`, `events`, `html`, `misdrawn`, `offline-open`, `offline-release`, `offline-rules`, `offline-through`, `swap-back-htmx`, `swap-back-turbo`, `swap-late-htmx`, `swap-late-turbo`, `turns-stop` |
| Android 17, emulated | `address`, `canvas`, `clipboard`, `early`, `events`, `html`, `landing`, `misdrawn`, `offline-open`, `offline-release`, `offline-rules`, `offline-through`, `seen`, `swap-back-htmx`, `swap-back-turbo`, `swap-late-htmx`, `swap-late-turbo` |
| Go, Windows | `TestCaptured` in `platform/emit`: it misses variables in `captured.go` |
| Go, macOS on Intel | `platform/emit` takes longer than the limit of 5 minutes |

`same-library` fails in every Chromium, Chrome and Edge on a computer, and `swap-back-turbo` in every Firefox,
WebKit, Safari and Android of the table. Nobody has looked for the causes yet.

## What grows with pull request 6

The same page code of Nod, built with both:

| | `main` | Pull request 6 |
|---|---|---|
| The page's code, compressed | 23,966 bytes | 27,101 bytes, 13% more |
| `index.html`, compressed | 6,961 bytes | 7,281 bytes |
| `goweb build` | 0.2 seconds | 0.6 seconds |
| `go test ./emit`, on the same computer | 6 seconds | 114 seconds |

Nod uses nothing new, so the 3,135 bytes are what every page like it pays. It is worth asking which pieces
could be left out.

## Hard to find in the documentation

- **Buttons in a list that changes.** One action for `click` on the list is enough: `Event.Value` is the `value`
  of the button that was pressed, also when it was added later. All of Nod works this way. It deserves an
  example in the README.
- **`Open` has to be a named function.** A function literal in `web.Page` is refused, also with pull request 6.
  The message is clear, but the README doesn't say so.

## What worked well

- `go test` runs the whole page without a browser. Nod's rules for approvals, undo and projects are tested this way.
- Without JavaScript the page can still be read, because Nod writes its HTML with the same Go code.
- The hints in the console are precise. One said that `Show` has no effect because a style still says
  `display: none`, and named the element and the action.
- Publishing on GitHub Pages under `/Nod/` only took the right prefix in `pages.Read`.

## How we looked

- Each function and field of the tables was put into a page of a few lines, and built with all three commits.
- Nod was built with all three. Its Go tests ran, and a program used it in Chromium at 390 and 1280 pixels:
  comments, replies, approvals, projects, pages, and loading it again.
- The failed checks come from the logs of the run above.

Not tried: Nod in Firefox or Safari, with a screen reader, or on a real phone.
