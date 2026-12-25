# Status of the first version

This is the evidence for the v0.1 build brief,
[`research/implementation/CLAUDE-public.md`](../../research/implementation/CLAUDE-public.md).

| Stage | State |
| --- | --- |
| Baseline | Passed. The check that came with the plan's v0.1 kit gave the recorded result again on 24 December 2026, in a cloud container |
| App working locally | Yes, as plain files and with the Go server |
| Other browsers and systems | Tested on GitHub's computers, results below |
| Test computer or phone connected | **Not yet.** Nothing here was measured on a real computer, phone or graphics card |
| Deployment verified | **Not yet.** The files for GitHub Pages are built and checked in every run, but nobody has published them |

## Results

<!-- run -->
[Run 51705719232](https://github.com/gav4you/Golang-Development-Project/actions/runs/51705719232) on 2026-12-25, commit `cb18eb78636e`, go1.27.5.
<!-- end -->

<!-- browsers -->
| Browser | Version | System | Passed | Of these on the second try | Not tested | Failed |
| --- | --- | --- | --- | --- | --- | --- |
| Chromium Linux | 153.0.8010.12 | Linux 7.0.0-1024-azure x64, 4 x AMD EPYC 7763 64-Core Processor | 68 | 0 | 0 | 0 |
| Chrome Windows | 159.0.8154.59 | Windows_NT 10.0.26100 x64, 4 x AMD EPYC 7763 64-Core Processor | 68 | 0 | 0 | 0 |
| Edge Windows | 159.0.4402.55 | Windows_NT 10.0.26100 x64, 4 x AMD EPYC 7763 64-Core Processor | 68 | 0 | 0 | 0 |
| Firefox Linux | 155.0 | Linux 7.0.0-1024-azure x64, 4 x INTEL(R) XEON(R) PLATINUM 8573C | 66 | 0 | 2 | 0 |
| Firefox Windows | 155.0 | Windows_NT 10.0.26100 x64, 4 x AMD EPYC 9V74 80-Core Processor | 68 | 0 | 0 | 0 |
| WebKit Linux | 26.6 | Linux 7.0.0-1024-azure x64, 4 x AMD EPYC 9V74 80-Core Processor | 68 | 0 | 0 | 0 |
<!-- end -->

WebKit is the engine of Safari, in the build that comes with Playwright. Safari is the real one.
Chrome and Edge are the released browsers, Chromium and Firefox come from Playwright. All of these
computers are virtual, and draw 3D in software or on a shared graphics card.

A virtual computer can stand still for seconds. A check that fails gets a second try when nothing
else runs, and counts as failed if that fails, too. What happened on the first try:

<!-- second -->
None.
<!-- end -->

What failed:

<!-- failed -->
None.
<!-- end -->

What could not be tested in a browser, and why:

<!-- untested -->
- Firefox Linux, scene: this browser has no WebGL 2 here. WebGL creation failed: * tryNativeGL () * Exhausted GL driver options. (FEATURE_FAILURE_WEBGL_EXHAUSTED_DRIVERS)
- Firefox Linux, scene-lost: this browser has no WebGL 2 here
<!-- end -->

### By area of the brief

<!-- areas -->
| Area | Chromium Linux | Chrome Windows | Edge Windows | Firefox Linux | Firefox Windows | WebKit Linux |
| --- | --- | --- | --- | --- | --- | --- |
| Native and static | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 |
| Experience | 16 of 16 | 16 of 16 | 16 of 16 | 14 of 16 | 16 of 16 | 16 of 16 |
| Portability | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| Delivery | 23 of 23 | 23 of 23 | 23 of 23 | 23 of 23 | 23 of 23 | 23 of 23 |
| Correctness | 19 of 19 | 19 of 19 | 19 of 19 | 19 of 19 | 19 of 19 | 19 of 19 |
| Release | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
<!-- end -->

<details>
<summary>Every check in every browser</summary>

<!-- checks -->
| Area | Check | Chromium Linux | Chrome Windows | Edge Windows | Firefox Linux | Firefox Windows | WebKit Linux |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Native and static | Plain files under /: open a nested address, play, load it again and go on, with no other server and no WebAssembly | yes | yes | yes | yes | yes | yes |
| Native and static | Plain files under /repo/: open a nested address, play, load it again and go on, with no other server and no WebAssembly | yes | yes | yes | yes | yes | yes |
| Native and static | Links between pages, an address without its last slash, and one that doesn't exist | yes | yes | yes | yes | yes | yes |
| Native and static | Everything works in a browser whose WebAssembly is switched off, and a page that needs it does not (control) | yes | yes | yes | yes | yes | yes |
| Native and static | Control: the count of WebAssembly uses notices a page that uses it | yes | yes | yes | yes | yes | yes |
| Experience | Everything with the keyboard: reach Play, see the focus, skip in the video, open, turn and close the 3D model | yes | yes | yes | yes | yes | yes |
| Experience | Captions: choose a language, change it and switch them off. Only the chosen language is downloaded | yes | yes | yes | yes | yes | yes |
| Experience | A line of the transcript starts the video there, and the current line is marked | yes | yes | yes | yes | yes | yes |
| Experience | The Hebrew course runs from right to left, plays, and goes on after the page is loaded again | yes | yes | yes | yes | yes | yes |
| Experience | The 3D model draws the right phase of the Moon, and frees the graphics card when it is closed | yes | yes | yes | not tested | yes | yes |
| Experience | Without WebGL 2 a picture takes the place of the 3D model, and the text still follows the day | yes | yes | yes | yes | yes | yes |
| Experience | The graphics card stops while the 3D model is open: the picture takes over, and the model can be opened again | yes | yes | yes | not tested | yes | yes |
| Portability | Simulated phones and a tablet: nothing is wider than the screen, buttons are large enough, and a tap plays inside the page | yes | yes | yes | yes | yes | yes |
| Delivery | Automatic loading, 1 course: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes |
| Delivery | Automatic loading, 100 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes |
| Delivery | Automatic loading, 10,000 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes |
| Delivery | One bundle, 1 course: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes |
| Delivery | One bundle, 100 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes |
| Delivery | One bundle, 10,000 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes |
| Delivery | The home page of 10,000 courses fetches their list on the first search, and once | yes | yes | yes | yes | yes | yes |
| Delivery | A new release that adds a course: someone who visits another course downloads nothing again | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code gets an error 500: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code is gone: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The connection breaks before the player's code arrives: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The connection breaks in the middle of the player's code: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code was changed on the way: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The lesson's data gets an error 500: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The connection breaks before the lesson's data arrives: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The lesson's data is not what it should be: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The lesson's data doesn't arrive in 8 seconds: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code doesn't arrive in 20 seconds: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Delivery | Cancel while the player's code is on its way: nothing happens when it arrives, and the next Play uses it | yes | yes | yes | yes | yes | yes |
| Delivery | Cancel while the lesson's data is on its way, then Play twice in a row | yes | yes | yes | yes | yes | yes |
| Experience | The video's files are missing: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes |
| Experience | The connection breaks for good in the middle of the video: the place is kept, and a new visit goes on | yes | yes | yes | yes | yes | yes |
| Correctness | Play without a connection: the page says so, and pressing again works once it is back | yes | yes | yes | yes | yes | yes |
| Delivery | The page's own code doesn't load, or JavaScript is off: the text can be read, and without JavaScript there is a link to the video | yes | yes | yes | yes | yes | yes |
| Delivery | The search or the list of courses doesn't load: the page says so, and typing again works | yes | yes | yes | yes | yes | yes |
| Experience | The 3D model doesn't load: the lesson still plays, and the model can be opened again | yes | yes | yes | yes | yes | yes |
| Correctness | What the browser stored is damaged, old or changed by hand: the lesson starts from the beginning | yes | yes | yes | yes | yes | yes |
| Correctness | The browser stores nothing, or its storage is full: the page says so, and the lesson plays | yes | yes | yes | yes | yes | yes |
| Correctness | The same lesson in two tabs: a tab that waits follows, and a tab that plays keeps its own place | yes | yes | yes | yes | yes | yes |
| Native and static | With the Go server another browser goes on from the same place, and the place is kept when the page is left while the video plays | yes | yes | yes | yes | yes | yes |
| Native and static | The Go server and the plain files give the same page code and the same lesson | yes | yes | yes | yes | yes | yes |
| Correctness | Saving the place gets lost on the way to the server: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes |
| Correctness | The server saves the place, but its answer gets lost: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes |
| Correctness | Saving the place gets an error 500: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes |
| Correctness | The server doesn't answer in 8 seconds: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes |
| Correctness | Pressing "Send again" several times before the answer comes sends one change | yes | yes | yes | yes | yes | yes |
| Correctness | Two browsers save different places: the second is asked, and chooses its own | yes | yes | yes | yes | yes | yes |
| Correctness | Two browsers save different places: the second is asked, and chooses the other one | yes | yes | yes | yes | yes | yes |
| Delivery | The code that saves the place on the server doesn't load: the page says so, and "Send again" gets it | yes | yes | yes | yes | yes | yes |
| Release | A page of the old release that is still open works after the new release, and after going back, a page of the new one works, too | yes | yes | yes | yes | yes | yes |
| Release | A page that stayed open longer than its files are kept says that it can't load, and loading it again helps | yes | yes | yes | yes | yes | yes |
| Correctness | Translated code gives the same results as native Go, divided into modules | yes | yes | yes | yes | yes | yes |
| Correctness | Translated code gives the same results as native Go, in one module | yes | yes | yes | yes | yes | yes |
| Correctness | Translated code gives the same results as native Go, with readable names | yes | yes | yes | yes | yes | yes |
| Correctness | 30 cases that can't be exact stop the page instead of giving a wrong answer, divided into modules | yes | yes | yes | yes | yes | yes |
| Correctness | 30 cases that can't be exact stop the page instead of giving a wrong answer, in one module | yes | yes | yes | yes | yes | yes |
| Correctness | Every step of a lesson from plain files gives the same state and requests in native Go | yes | yes | yes | yes | yes | yes |
| Correctness | Every step of a lesson with the Go server gives the same state and requests in native Go | yes | yes | yes | yes | yes | yes |
| Correctness | Control: the comparison fails when one value in a recording is changed | yes | yes | yes | yes | yes | yes |
| Experience | Time with no network in between, automatic loading | yes | yes | yes | yes | yes | yes |
| Experience | Time with no network in between, one bundle | yes | yes | yes | yes | yes | yes |
| Experience | Time with 165 ms and 9 Mbit/s, automatic loading | yes | yes | yes | yes | yes | yes |
| Experience | Time with 165 ms and 9 Mbit/s, one bundle | yes | yes | yes | yes | yes | yes |
| Experience | Time with 560 ms and 1.6 Mbit/s, automatic loading | yes | yes | yes | yes | yes | yes |
| Experience | Time with 560 ms and 1.6 Mbit/s, one bundle | yes | yes | yes | yes | yes | yes |
<!-- end -->

</details>

The Go tests also pass on Linux, Windows and macOS, on Linux with the previous Go version, too.
They cover the translator, the server's API, damaged and hostile input, the export (unsafe paths,
an interrupted export, the previous version stays) and the rollback.

### The same results as native Go

Each browser gave the same results as native Go for all of these:

<!-- same -->
<!-- end -->

The recorded steps are in [`traces/`](traces). Native Go repeats all of them with one command, see
below.

## What a page downloads

Measured by the test server, compressed, with HTTP headers left out. The brief's goals are at most
50,000 bytes of JavaScript and 150,000 bytes in total for the opening.

<!-- sizes -->
| Course page | Opening, bytes in requests | Of these JavaScript | First Play, without the video | Playing again | Second visit |
| --- | --- | --- | --- | --- | --- |
| Divided, 1 course | 17,393 in 4 | 6,829 | 2,241 in 2 | 0 | 0 in 0 |
| Divided, 100 courses | 17,393 in 4 | 6,829 | 2,241 in 2 | 0 | 0 in 0 |
| Divided, 10,000 courses | 17,393 in 4 | 6,829 | 2,241 in 2 | 0 | 0 in 0 |
| One bundle, 1 course | 21,397 in 4 | 11,087 | 217 in 1 | 0 | 0 in 0 |
| One bundle, 100 courses | 21,397 in 4 | 11,087 | 217 in 1 | 0 | 0 in 0 |
| One bundle, 10,000 courses | 21,397 in 4 | 11,087 | 217 in 1 | 0 | 0 in 0 |
<!-- end -->

The code of the same page, built with Go's own WebAssembly target. It answers all recorded steps in
the same way. The program is [`platform/internal/compare`](../platform/internal/compare/main.go), and
the JavaScript that it would need on top is not counted:

<!-- wasm -->
| The code of the course page | Bytes | Compressed |
| --- | --- | --- |
| This platform, before the page can be used | 17,355 | 6,829 |
| This platform, more with the first Play | 4,895 | 2,024 |
| This platform, more with the 3D model | 7,362 | 3,215 |
| Go's WebAssembly | 4,566,616 | 1,254,796 |
| Go's WebAssembly, with the older and smaller JSON package | 3,292,997 | 919,093 |
<!-- end -->

Nothing was requested in 30 seconds without a click. The film is counted apart, because the browser
decides how much of it to fetch. All requests of these visits, with their times and ranges, are in
[`results/`](results) under `delivery-…`, `log`.

Every file of the demo, what makes a browser download it, and its size:

<!-- files -->
| File | Downloaded when | Bytes | Compressed |
| --- | --- | --- | --- |
| `(home page)` | the site opens | 3,809 | 1,699 |
| `404.html` | an address does not exist | 911 | 534 |
| `assets/catalog-bb2e7e3442b95ac0.json` | first search | 546 | 360 |
| `assets/home-8868ebc314167c53.js` | the home page opens | 9,317 | 3,996 |
| `assets/home-search-bc54b117aeac5add.js` | first input on query or change on lang | 3,675 | 1,800 |
| `assets/icon-12afcc7e8156d847.svg` | any page opens | 160 | 154 |
| `assets/lesson-d687be611dada7cf.js` | a course page opens | 17,355 | 6,816 |
| `assets/lesson-player-dc629ec78af58827.js` | first click on play or keydown on video or change on captions or click on transcript | 4,895 | 2,019 |
| `assets/lesson-scene-b5f0fddafb88d7c2.js` | first click on open-scene or click on earlier or click on later or input on day or keydown on scene or click on close-scene | 7,362 | 3,208 |
| `assets/style-519b29595a5c2ddd.css` | any page opens | 2,912 | 1,163 |
| `course/1/` | the course opens | 7,054 | 2,769 |
| `course/2/` | the course opens | 7,437 | 2,942 |
| `course/3/` | the course opens | 6,777 | 2,745 |
| `data/course-1-9423f8971f1912c5.json` | Play | 490 | 247 |
| `data/course-2-a74f6dc95cc6b25b.json` | Play | 498 | 249 |
| `data/course-3-3a730054125a04c1.json` | Play | 494 | 250 |
| `media/bridge-28bd6ba711d68cdc.mp4` | Play | 413,490 | 413,490 |
| `media/bridge-560cd681a95f3c4b.webp` | a page that shows it opens | 7,108 | 7,108 |
| `media/bridge-95feab857fa0b7cf.webm` | Play | 300,010 | 300,010 |
| `media/bridge-en-c6fcec5399b108b7.vtt` | Play | 426 | 253 |
| `media/bridge-he-32fd3a4e124fd403.vtt` | Play | 473 | 255 |
| `media/moon-24c79357a6271c00.mp4` | Play | 638,351 | 638,351 |
| `media/moon-cd6619d582c0aae6.webm` | Play | 472,767 | 472,767 |
| `media/moon-e3a5e05d9f281f45.webp` | a page that shows it opens | 6,664 | 6,664 |
| `media/moon-en-60adeb5412edbc3d.vtt` | Play | 587 | 314 |
| `media/moon-he-abba3e8e569664e3.vtt` | Play | 734 | 332 |
| `media/moon-phases-77f8a118ccfda441.webp` | the 3D model opens and the browser can't draw it | 2,994 | 2,994 |
| `media/sound-1b3ae785c56e22dd.webp` | a page that shows it opens | 15,350 | 15,350 |
| `media/sound-5639d36970bcb459.mp4` | Play | 1,483,043 | 1,483,043 |
| `media/sound-en-a63c6de886bc102d.vtt` | Play | 456 | 270 |
| `media/sound-faa32b0273f0c582.webm` | Play | 1,167,504 | 1,167,504 |
| `media/sound-he-853798a1e21e5cda.vtt` | Play | 541 | 277 |
<!-- end -->

<!-- release -->
Release `1c5b3a296fbfbf46` has 32 files with 4,584,190 bytes. This run opened them in chromium 153.0.8010.12
under the address that GitHub Pages will use, with WebAssembly removed from the browser: every file as
the manifest says (passed), an address that doesn't exist (passed), the search with the same
results as native Go (passed), and a lesson with nothing else requested (passed).
<!-- end -->

[`manifest.json`](manifest.json) has the same list with the digests.

## How long it takes

Milliseconds, the middle one of five tries on an otherwise idle computer. The test server delays its
answers and shares its line, so this is a simulation and not a real network. "Click to answer" is the
time until the page shows a reaction, "Click to first picture" the time until the film's first
picture is on the screen. In Safari and WebKit there are 2.5 seconds between two tries, see the
known limits.

<!-- times -->
| Browser | Network | Text visible | Play can be pressed | Click to answer | Click to first picture | The same with one bundle |
| --- | --- | --- | --- | --- | --- | --- |
| Chromium Linux | none | 52 | 30 | 14 | 31 | 31 |
| Chromium Linux | 165 ms, 9 Mbit/s | 376 | 362 | 14 | 380 | 380 |
| Chromium Linux | 560 ms, 1.6 Mbit/s | 1176 | 1193 | 14 | 1313 | 1314 |
| Chrome Windows | none | 68 | 64 | 14 | 52 | 51 |
| Chrome Windows | 165 ms, 9 Mbit/s | 400 | 389 | 12 | 397 | 380 |
| Chrome Windows | 560 ms, 1.6 Mbit/s | 1208 | 1204 | 13 | 1330 | 1313 |
| Edge Windows | none | 68 | 62 | 13 | 53 | 54 |
| Edge Windows | 165 ms, 9 Mbit/s | 412 | 395 | 11 | 394 | 395 |
| Edge Windows | 560 ms, 1.6 Mbit/s | 1220 | 1211 | 11 | 1327 | 1312 |
| Firefox Linux | none | 83 | 72 | 7 | 39 | 40 |
| Firefox Linux | 165 ms, 9 Mbit/s | 388 | 385 | 7 | 422 | 422 |
| Firefox Linux | 560 ms, 1.6 Mbit/s | 1190 | 1211 | 7 | 1489 | 1488 |
| Firefox Windows | none | 82 | 54 | 3 | 39 | 39 |
| Firefox Windows | 165 ms, 9 Mbit/s | 394 | 381 | 3 | 451 | 449 |
| Firefox Windows | 560 ms, 1.6 Mbit/s | 1197 | 1218 | 3 | 1524 | 1522 |
| WebKit Linux | none | 57 | 73 | 40 | 110 | 113 |
| WebKit Linux | 165 ms, 9 Mbit/s | 388 | 393 | 13 | 495 | 494 |
| WebKit Linux | 560 ms, 1.6 Mbit/s | 1194 | 1198 | 13 | 1589 | 1588 |
<!-- end -->

## Run it again

From `go-web-platform/platform`, with Go 1.26 or newer:

```sh
go vet ./...
go test ./...
go run ./cmd/goweb export --base /repo/ --out ./out/repo
go run ./cmd/goweb preview --out ./out/repo          # then open http://127.0.0.1:8081/repo/course/1/
go run ./cmd/goweb serve --addr 127.0.0.1:8080       # then open http://127.0.0.1:8080/course/1/
go run ./cmd/goweb report                            # what each page downloads, when and why
go run ./internal/replay check ../evidence/traces/*/*.json
```

From `go-web-platform/qa`, with Node 22 or newer. Only these tests need it:

```sh
npm ci
npx playwright install chromium firefox webkit
node run.mjs                                         # or --browser firefox, webkit, chrome, msedge,
                                                     # safari (Mac) or android (a phone at adb)
node run.mjs --only delivery                         # a part of the checks
```

The same runs on GitHub: [`go-web-platform.yml`](../../.github/workflows/go-web-platform.yml).

## Open: what only a real computer can show

| What | Where | What to do |
| --- | --- | --- |
| The checks on a real graphics card | The Windows test computer | `node run.mjs --browser chrome`, then `--browser msedge` and `--browser firefox`. The report names the graphics card |
| Safari on a real Mac | Any Mac | `sudo safaridriver --enable`, then `node run.mjs --browser safari` |
| Touch, sound, screen lock, battery | An Android phone and an iPhone | Once the demo is published: open it, press Play, lock and unlock the screen, load the page again, choose captions, open the Hebrew course |
| 3D in 4K for 10 minutes | A computer with a 4K screen | Not part of this version. The plan's tests G1, V1 and X1 describe it |
| Film in 8K for 30 minutes, alone and with 3D | The same | Not part of this version, as above |

## Known limits

- Page code is a part of Go, not all of it. The translator refuses the rest with file and line.
  [`emit/README.md`](../platform/emit/README.md) lists what works, what is refused, where results
  differ from native Go, and every piece of JavaScript that is written by hand.
- Compilers for all of Go, such as GoESM, GoScript and GopherJS, are not part of this version. The
  plan keeps them for later experiments.
- The three courses are made up, and their films and pictures were generated for this project.
- The Go server is made for one person on their own computer. It keeps the progress in memory, until
  it stops, and has no accounts.
- Safari shows a new film up to 1.7 seconds late if a page with another one was closed just before.
- When the data of a WebM film comes late, Safari goes on with a frozen picture instead of waiting,
  and WebKit on Linux leaves out as much as it waited. The platform makes Safari wait, and sends the
  other one back. That one shows a later picture for a moment.
- The iPhone that comes with Apple's tools shows the pages, but its driver can't press anything in
  them. So there are no results from an iPhone.
- GitHub Pages can't set headers. Its files are kept for ten minutes, the ones that never change, too.

## Next

1. Publish the demo on GitHub Pages: start the workflow by hand on `main` with "Publish the demo"
   ticked. It checks the public address by itself.
2. The checks on the test computer and on two phones.
3. Forms: read a whole form in page code and send it, with the same checks in the browser and on the
   server. This is what the
   [landing page test](../../research/implementation/landing-page-test-2026-12-24.md) needs next.
