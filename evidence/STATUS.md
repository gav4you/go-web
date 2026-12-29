# Status

This is the evidence for the v0.1 build brief,
[`research/implementation/CLAUDE-public.md`](https://github.com/gav4you/Golang-Development-Project/blob/main/research/implementation/CLAUDE-public.md),
and for what came after it: other Go projects can use the platform for their own pages.

| Stage | State |
| --- | --- |
| Baseline | Passed. The check that came with the plan's v0.1 kit gave the recorded result again on 24 December 2026, in a cloud container |
| App working locally | Yes, as plain files and with the Go server |
| Used by another project | Yes, by [`examples/landing`](../examples/landing), a project of its own with a form. Nobody outside has tried it yet |
| Other browsers and systems | Tested on GitHub's computers, results below |
| Test computer or phone connected | **Not yet.** Nothing here was measured on a real computer, phone or graphics card |
| Deployment verified | **Not yet.** The files for GitHub Pages are built and checked in every run, but nobody has published them |

## Results

<!-- run -->
[Run 52077666737](https://github.com/gav4you/go-web/actions/runs/52077666737) on 2026-12-27, commit `d62ddafe55d2`, go1.27.5.
<!-- end -->

<!-- browsers -->
| Browser | Version | System | Each check ran | Passed every time | Failed once or more | Not tested |
| --- | --- | --- | --- | --- | --- | --- |
| Chromium Linux | 153.0.8010.12 | Linux 7.0.0-1024-azure x64, 4 x AMD EPYC 9V45 96-Core Processor | once | 113 | 0 | 0 |
| Chrome Windows | 159.0.8154.59 | Windows_NT 10.0.26100 x64, 4 x AMD EPYC 7763 64-Core Processor | once | 113 | 0 | 0 |
| Edge Windows | 159.0.4402.55 | Windows_NT 10.0.26100 x64, 4 x AMD EPYC 7763 64-Core Processor | once | 113 | 0 | 0 |
| Firefox Linux | 155.0 | Linux 7.0.0-1024-azure x64, 4 x AMD EPYC 9V74 80-Core Processor | once | 111 | 0 | 2 |
| Firefox Windows | 155.0 | Windows_NT 10.0.26100 x64, 4 x AMD EPYC 9V45 96-Core Processor | once | 113 | 0 | 0 |
| WebKit macOS | 26.6 | Darwin 25.6.0 x64, 4 x Intel(R) Core(TM) i7-8700B CPU @ 3.20GHz | once | 110 | 0 | 3 |
| WebKit Linux | 26.6 | Linux 7.0.0-1024-azure x64, 4 x INTEL(R) XEON(R) PLATINUM 8573C | once | 113 | 0 | 0 |
| Safari macOS | 27.2 | Darwin 24.6.0 x64, 4 x Intel(R) Core(TM) i7-8700B CPU @ 3.20GHz | once | 100 | 0 | 13 |
| Chrome Android 15, emulated | 124.0.6367.219 | Android 15, emulated sdk_gphone64_x86_64, 4 x AMD EPYC 9V45 96-Core Processor | once | 94 | 0 | 19 |
| Chrome Android 17, emulated | 149.0.7827.5 | Android 17, emulated sdk_gphone64_x86_64, 4 x AMD EPYC 7763 64-Core Processor | once | 94 | 0 | 19 |
| Chromium 83, Linux | 83.0.4103.0 | Linux 7.0.0-1021-aws x64, 4 x Intel(R) Xeon(R) 6975P-C | once | 1 | 0 | 0 |
| Chromium 86, Linux | 86.0.4240.0 | Linux 7.0.0-1021-aws x64, 4 x Intel(R) Xeon(R) 6975P-C | once | 105 | 0 | 8 |
| Firefox 79, Linux | 79.0 | Linux 7.0.0-1024-azure x64, 4 x AMD EPYC 7763 64-Core Processor | once | 104 | 0 | 9 |
<!-- end -->

WebKit is the engine of Safari, in the build that comes with Playwright. Safari is the real one.
Chrome and Edge are the released browsers, Chromium and Firefox come from Playwright. All of these
computers are virtual, and draw 3D in software or on a shared graphics card.

A check that fails once counts as failed, also if it passes every other time. Once each is too little
to find rare failures. After 300 runs without one, a check very likely fails in less than 1 of 100.
That test is still to come.
<!-- rate -->
In all browsers together, checks ran 1,284 times, and 0 of these failed.
<!-- end -->

What failed:

<!-- failed -->
None.
<!-- end -->

What could not be tested in a browser, and why:

<!-- untested -->
- Firefox Linux, scene: this browser has no WebGL 2 here. WebGL creation failed: * tryNativeGL () * Exhausted GL driver options. (FEATURE_FAILURE_WEBGL_EXHAUSTED_DRIVERS)
- Firefox Linux, scene-lost: this browser has no WebGL 2 here
- WebKit macOS, scene: this browser has no WebGL 2 here. 
- WebKit macOS, scene-lost: this browser has no WebGL 2 here
- WebKit macOS, fail-video-skip: this browser doesn't start a file that is damaged later on
- Safari macOS, scene: this browser has no WebGL 2 here. 
- Safari macOS, scene-lost: this browser has no WebGL 2 here
- Safari macOS, mobile: Safari on a Mac can't act as a phone
- Safari macOS, fail-video-skip: this browser doesn't start a file that is damaged later on
- Safari macOS, fail-offline: Safari's driver can't take the network away
- Safari macOS, fail-opening, landing-plain: Safari's driver can't switch JavaScript off
- Safari macOS, fail-hanging, landing-early: Safari's driver waits for the page's code before it does anything
- Safari macOS, fail-disk: only a person can open a file of the disk in this browser
- Safari macOS, native-resume, native-conflict-mine, native-conflict-theirs: Safari's driver has one profile for all windows
- Chrome Android 15, emulated, fail-opening, told, fail-search, storage-blocked, native-resume, native-conflict-mine, native-conflict-theirs, release, release-gone, hints, mistakes, swap-turbo: a phone has one browser
- Chrome Android 15, emulated, fail-disk: only a person can open a file of the disk in this browser
- Chrome Android 15, emulated, time-none-auto, time-none-bundle, time-fast-auto, time-fast-bundle, time-slow-auto, time-slow-bundle: an emulated phone doesn't show how long things take
- Chrome Android 17, emulated, fail-opening, told, fail-search, storage-blocked, native-resume, native-conflict-mine, native-conflict-theirs, release, release-gone, hints, mistakes, swap-turbo: a phone has one browser
- Chrome Android 17, emulated, fail-disk: only a person can open a file of the disk in this browser
- Chrome Android 17, emulated, time-none-auto, time-none-bundle, time-fast-auto, time-fast-bundle, time-slow-auto, time-slow-bundle: an emulated phone doesn't show how long things take
- Chromium 86, Linux, keyboard: without a driver, nobody can press Tab
- Chromium 86, Linux, fail-video-damaged, fail-video-skip: this browser can't play the other format
- Chromium 86, Linux, fail-offline: nobody can take the network away from a browser without a driver
- Chromium 86, Linux, fail-opening, landing-plain: without JavaScript, nobody can tell this browser what to do
- Chromium 86, Linux, fail-disk: only a person can open a file of the disk in this browser
- Chromium 86, Linux, trusted: such a page also refuses the scripts that lead a browser without a driver
- Firefox 79, Linux, keyboard: without a driver, nobody can press Tab
- Firefox 79, Linux, fail-video-damaged, fail-video-skip: this browser can't play the other format
- Firefox 79, Linux, fail-offline: nobody can take the network away from a browser without a driver
- Firefox 79, Linux, fail-opening, landing-plain: without JavaScript, nobody can tell this browser what to do
- Firefox 79, Linux, fail-disk: only a person can open a file of the disk in this browser
- Firefox 79, Linux, trusted: such a page also refuses the scripts that lead a browser without a driver
- Firefox 79, Linux, swap-turbo: this browser is too old for Turbo
- Chromium 86, Linux, a part of mobile: a tap that plays the video
- Firefox 79, Linux, a part of mobile: a tap that plays the video
- Firefox 79, Linux, a part of fields: the page Number: a script can't write "1e" into a field for a number
<!-- end -->

### By area of the brief

<!-- areas -->
| Area | Chromium Linux | Chrome Windows | Edge Windows | Firefox Linux | Firefox Windows | WebKit macOS | WebKit Linux | Safari macOS | Chrome Android 15, emulated | Chrome Android 17, emulated | Chromium 86, Linux | Firefox 79, Linux |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Native and static | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 6 of 7 | 6 of 7 | 6 of 7 | 7 of 7 | 7 of 7 |
| Experience | 28 of 28 | 28 of 28 | 28 of 28 | 26 of 28 | 28 of 28 | 25 of 28 | 28 of 28 | 24 of 28 | 20 of 28 | 20 of 28 | 24 of 28 | 24 of 28 |
| Portability | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 0 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| Delivery | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 | 25 of 27 | 25 of 27 | 25 of 27 | 25 of 27 | 25 of 27 |
| Correctness | 41 of 41 | 41 of 41 | 41 of 41 | 41 of 41 | 41 of 41 | 41 of 41 | 41 of 41 | 38 of 41 | 35 of 41 | 35 of 41 | 40 of 41 | 39 of 41 |
| Another project | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 | 5 of 7 | 7 of 7 | 7 of 7 | 6 of 7 | 6 of 7 |
| Release | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 0 of 2 | 0 of 2 | 2 of 2 | 2 of 2 |
<!-- end -->

<details>
<summary>Every check in every browser</summary>

<!-- checks -->
| Area | Check | Chromium Linux | Chrome Windows | Edge Windows | Firefox Linux | Firefox Windows | WebKit macOS | WebKit Linux | Safari macOS | Chrome Android 15, emulated | Chrome Android 17, emulated | Chromium 86, Linux | Firefox 79, Linux |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Native and static | Plain files under /: open a nested address, play, load it again and go on, with no other server and no WebAssembly | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Native and static | Plain files under /repo/: open a nested address, play, load it again and go on, with no other server and no WebAssembly | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Native and static | Links between pages, an address without its last slash, and one that doesn't exist | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | Leaving a lesson while it plays keeps the exact place: with a link, by loading the page again, and by going back | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Native and static | Everything works in a browser whose WebAssembly is switched off, and a page that needs it does not (control) | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | Each page has its colours, its columns and its pictures in the right shape, and nothing lies on top of a link | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Native and static | Control: the count of WebAssembly uses notices a page that uses it | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | Everything with the keyboard: reach Play, see the focus, skip in the video, open, turn and close the 3D model | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested |
| Experience | Captions: choose a language, change it and switch them off, also with the browser's own controls. Only the chosen language is downloaded | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | A line of the transcript starts the video there, and the current line is marked | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The Hebrew course runs from right to left, plays, and goes on after the page is loaded again | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The 3D model draws the right phase of the Moon, and frees the graphics card when it is closed | yes | yes | yes | not tested | yes | not tested | yes | not tested | yes | yes | yes | yes |
| Experience | Without WebGL 2 a picture takes the place of the 3D model, and the text still follows the day | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The graphics card stops while the 3D model is open: the picture takes over, and the model can be opened again | yes | yes | yes | not tested | yes | not tested | yes | not tested | yes | yes | yes | yes |
| Portability | Simulated phones and a tablet, or a phone: nothing is wider than the screen, buttons are large enough, and a tap plays inside the page | yes | yes | yes | yes | yes | yes | yes | not tested | yes | yes | yes | yes |
| Delivery | Automatic loading, 1 course: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | Automatic loading, 100 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | Automatic loading, 10,000 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | One bundle, 1 course: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | One bundle, 100 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | One bundle, 10,000 courses: opening, 30 s idle, first and second Play, second visit | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The home page of 10,000 courses fetches their list on the first search, and once | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | A new release that adds a course: someone who visits another course downloads nothing again | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code gets an error 500: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code is gone, because there is a new version of the website: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code is gone, and the server sends its first page instead: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The connection breaks before the player's code arrives: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The connection breaks in the middle of the player's code: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code was changed on the way, twice: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The lesson's data gets an error 500: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The connection breaks before the lesson's data arrives: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The lesson's data is not what it should be: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The lesson's data doesn't arrive in 8 seconds: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | The player's code doesn't arrive in 20 seconds: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | Cancel while the player's code is on its way: nothing happens when it arrives, and the next Play uses it | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Delivery | Cancel while the lesson's data is on its way, then Play twice in a row | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The video's files are missing: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The connection breaks for good in the middle of the video: the place is kept, and a new visit goes on | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The rest of the video comes 5 seconds late: the video waits for it and leaves nothing out | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The rest of the video comes 5 seconds late, after someone skipped in it: the video waits for it and leaves nothing out | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | Skipping to a part of the video that hasn't arrived yet: the video goes on there when it comes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | The server stops sending in the middle of the video, but keeps the connection: the page says so, and the next Play goes on from there | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | The server never answers for the video: the page says so, and pressing again works | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | The video is damaged from some place on: the page says that it stopped, and the next Play goes on with the other format | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested |
| Experience | Skipping to where the video is damaged: the lesson isn't called finished, and the next Play starts there with the other format | yes | yes | yes | yes | yes | not tested | yes | not tested | yes | yes | not tested | not tested |
| Experience | The lesson plays again after its end: with the page's button, with the browser's controls, from a line of the transcript, and when the browser says wrong things about the end, or nothing | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Play without a connection: the page says so, and pressing again works once it is back | yes | yes | yes | yes | yes | yes | yes | not tested | yes | yes | not tested | not tested |
| Delivery | The page's own code doesn't load: the page asks for it again by itself, and says that something is missing if that doesn't help. Without JavaScript the text can be read, and there is a link to the video | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | not tested | not tested | not tested |
| Delivery | The server takes the request for the page's code and never answers: it hears of that after 20 seconds, once, also for a page that another script puts into the document. The page still opens when the code comes | yes | yes | yes | yes | yes | yes | yes | not tested | yes | yes | yes | yes |
| Experience | A browser that is too old for the page's code: the page says so within five seconds, the server still gets the form that it understands, and what only page code understands isn't sent | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | A page that is opened from the disk, where most browsers don't run its code: it says so within five seconds, and the console says what it needs | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | not tested | not tested | not tested |
| Delivery | A page that only takes the addresses of scripts from policies with a name (Trusted Types) opens at the second attempt, and gets the code that comes later | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested |
| Delivery | A page whose server only trusts scripts with a nonce opens at the second attempt, and gets the code that comes later | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | Whatever is late, the page says so within five seconds, and works when it comes: its own code, the code of the player, the search and the 3D model, the lesson's data, the list of courses, and the video | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Delivery | The search or the list of courses doesn't load: the page says so, and typing again works | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Experience | The 3D model doesn't load: the lesson still plays, and the model can be opened again | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | What the browser stored is damaged, old or changed by hand: the lesson starts from the beginning | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | The browser stores nothing, or its storage is full: the page says so, and the lesson plays | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Correctness | The same lesson in two tabs: a tab that waits follows, and a tab that plays keeps its own place | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Native and static | With the Go server another browser goes on from the same place, and the place is kept when the page is left while the video plays | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | not tested | yes | yes |
| Native and static | The Go server and the plain files give the same page code and the same lesson | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Saving the place gets lost on the way to the server: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | The server saves the place, but its answer gets lost: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Saving the place gets an error 500: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | The server doesn't answer in 8 seconds: the page says so and doesn't try again by itself, and "Send again" saves it once | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Pressing "Send again" several times before the answer comes sends one change | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Two browsers save different places: the second is asked, and chooses its own | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | not tested | yes | yes |
| Correctness | Two browsers save different places: the second is asked, and chooses the other one | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | not tested | yes | yes |
| Delivery | The code that saves the place on the server doesn't load: the page says so, and "Send again" gets it | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Another project | A landing page of another Go project: three examples to switch, and a form of seven questions that the browser and the server check with the same Go code | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Another project | Page code that goes wrong tells its server, and the visitor can still send the form | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Another project | The same page without JavaScript: the server switches the examples, and gives the form back with its mistakes | yes | yes | yes | yes | yes | yes | yes | not tested | yes | yes | not tested | not tested |
| Another project | The answer to an order gets lost, and so does the code of the form: the page says so, the answers stay, and pressing Send again gives one order | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Another project | A new version of the website comes while someone fills in the form: the page says so, and the browser sends the form itself. Without a connection nothing is sent, and the page says that, too | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Another project | Someone fills in the form and sends it before the page's code is there: the browser sends it itself | yes | yes | yes | yes | yes | yes | yes | not tested | yes | yes | yes | yes |
| Another project | 300 forms with odd answers: the page shows exactly the mistakes that the server finds, with the same price | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Release | A page of the old release that is still open works after the new release, and after going back, a page of the new one works, too | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Release | A page that stayed open longer than its files are kept says that there is a newer version, and loading it again helps | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Correctness | Translated code gives the same results as native Go, divided into modules | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Translated code gives the same results as native Go, in one module | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Translated code gives the same results as native Go, with readable names | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Translated code gives the same results as native Go, beside an old library that changes the browser's own functions | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Every operation that page code can use, with every type and the values that are most likely to go wrong, gives the same as native Go, or stops at a limit that the guide names | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | 44 cases that can't be exact stop the page instead of giving a wrong answer, and the server hears of it, with the same lines as Go's own message, divided into modules | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | 44 cases that can't be exact stop the page instead of giving a wrong answer, and the server hears of it, with the same lines as Go's own message, in one module | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Going through texts with 400,000 bytes takes seconds and not minutes, in every way: byte by byte, from both ends, cutting words off, and with two texts in turn | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | A timer of 30 days runs after 30 days: browsers count up to 24.8 days, and run a longer timer at once | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Every step of a lesson from plain files gives the same state and requests in native Go | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Every step of a lesson with the Go server gives the same state and requests in native Go | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Control: the comparison fails when one value in a recording is changed | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | 27 small pages that each contain one part of the browser adapter do the same as native Go | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Actions run one after the other in the order in which they were asked for, also when an event comes in the middle of one, and Cancel drops one that waits for its turn or for its code | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | Page code that waits for keys takes none away from a field, button, link or choice inside, and none that are pressed together with Shift or Ctrl | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Page code can write into a field while someone types there, change what people typed, ticked or chose, and knows which button sent a form, also in older browsers | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | What people type, tick, choose, click and send before the page's code has arrived counts, and typing goes on | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | On the computer of whoever makes a page, the console names usual mistakes of which browsers tell nobody | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Correctness | Forms, and fields that the browser fills in, work beside an old library that changes the browser's own functions | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Page code goes on when another script replaces its elements or adds them later, hears fields that stand outside of their form, and starts only when somebody opens a page that the browser has prepared | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | When the browser fills in a form again, after Back or after loading the page again, the page knows what is in it | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Page code adds parts to a picture, a picture and a formula to a text, moves the focus to a heading, and hears at which place a video is | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | Three requests of 30 KB at a time arrive, one that is sent when someone leaves the page arrives, and page code hears when the browser has no room to save something | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | 15 mistakes in page code stop the page with a message to the person, one to the server and an error that others can collect, also when the page can't even open. What is being saved goes on | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Correctness | With Turbo, each page starts anew: the same code again, other code, after Back, and while an old copy shows | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | not tested |
| Correctness | With HTMX, with its extension for the head, each page starts anew: the same code again, other code, and after Back | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | With HTMX, with all elements of the page's code in the body, each page starts anew: the same code again, other code, and after Back | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | HTMX puts a page with code into a part of another one, again and again | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Correctness | A page goes on when a script writes its elements anew, and saves when the next one takes its place. Two at once, and an old copy, stop it with a message | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes | yes |
| Experience | Time with no network in between, automatic loading | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Experience | Time with no network in between, one bundle | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Experience | Time with 165 ms and 9 Mbit/s, automatic loading | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Experience | Time with 165 ms and 9 Mbit/s, one bundle | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Experience | Time with 560 ms and 1.6 Mbit/s, automatic loading | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
| Experience | Time with 560 ms and 1.6 Mbit/s, one bundle | yes | yes | yes | yes | yes | yes | yes | yes | not tested | not tested | yes | yes |
<!-- end -->

</details>

The Go tests also pass on Linux, Windows and macOS, on Linux with the previous Go version, too.
They cover the translator, the server's API, damaged and hostile input, the export (unsafe paths,
an interrupted export, the previous version stays) and the rollback.

### The same results as native Go

Each browser gave the same results as native Go for all of these:

<!-- same -->
* 32,741 values from page code in the style of ordinary programs, in three forms of the build.
* 478,473 cases of 1,407 small functions, one for each operation, type and kind of place, with the
  values that are most likely to go wrong. In 22,944 cases Go stops, and so does the page. In
  1,526 cases the page stops at one of the limits that
  [the guide](../platform/emit/README.md#where-a-browser-differs-from-go) names, where Go goes on.
* The other case of every Unicode character.
* The steps of real lessons, recorded in the browser and repeated by native Go: 159 from Chromium Linux; 164 from Chrome Windows; 168 from Edge Windows; 172 from Firefox Linux; 169 from Firefox Windows; 154 from WebKit macOS; 153 from WebKit Linux; 153 from Safari macOS; 170 from Chrome Android 15, emulated; 174 from Chrome Android 17, emulated; 158 from Chromium 86, Linux; 169 from Firefox 79, Linux.
<!-- end -->

The recorded steps are in [`traces/`](traces). Native Go repeats all of them with one command, see
below.

## What a page downloads

Measured by the test server, compressed, with HTTP headers left out. The brief's goals are at most
50,000 bytes of JavaScript and 150,000 bytes in total for the opening.

<!-- sizes -->
| Course page | Opening, bytes in requests | Of these JavaScript | First Play, without the video | Playing again | Second visit |
| --- | --- | --- | --- | --- | --- |
| Divided, 1 course | 24,672 in 4 | 12,726 | 4,549 in 2 | 0 | 0 in 0 |
| Divided, 100 courses | 24,672 in 4 | 12,726 | 4,549 in 2 | 0 | 0 in 0 |
| Divided, 10,000 courses | 24,672 in 4 | 12,726 | 4,549 in 2 | 0 | 0 in 0 |
| One bundle, 1 course | 30,064 in 4 | 18,299 | 217 in 1 | 0 | 0 in 0 |
| One bundle, 100 courses | 30,064 in 4 | 18,299 | 217 in 1 | 0 | 0 in 0 |
| One bundle, 10,000 courses | 30,064 in 4 | 18,299 | 217 in 1 | 0 | 0 in 0 |
<!-- end -->

The code of the same page, built with Go's own WebAssembly target. It answers all recorded steps in
the same way. The program is [`platform/internal/compare`](../platform/internal/compare/main.go), and
the JavaScript that it would need on top is not counted:

<!-- wasm -->
| The code of the course page | Bytes | Compressed |
| --- | --- | --- |
| This platform, before the page can be used | 32,802 | 12,726 |
| This platform, more with the first Play | 13,075 | 4,332 |
| This platform, more with the 3D model | 7,715 | 3,426 |
| Go's WebAssembly | 4,576,291 | 1,256,666 |
| Go's WebAssembly, with the older and smaller JSON package | 3,302,633 | 920,961 |
<!-- end -->

Nothing was requested in 30 seconds without a click. The film is counted apart, because the browser
decides how much of it to fetch. All requests of these visits, with their times and ranges, are in
[`results/`](results) under `delivery-…`, `log`.

Every file of the demo, what makes a browser download it, and its size:

<!-- files -->
| File | Downloaded when | Bytes | Compressed |
| --- | --- | --- | --- |
| `(home page)` | the site opens | 5,240 | 2,602 |
| `404.html` | an address does not exist | 803 | 507 |
| `assets/catalog-bb2e7e3442b95ac0.json` | first search | 546 | 360 |
| `assets/home-72aae06921f4f84c.js` | the home page opens | 18,902 | 7,764 |
| `assets/home-72aae06921f4f84c.js.map` | someone opens the browser's tools for developers | 2,918 | 560 |
| `assets/home-search-74effba6e2b3a13a.js` | first input on query or change on lang | 5,344 | 2,667 |
| `assets/home-search-74effba6e2b3a13a.js.map` | someone opens the browser's tools for developers | 1,002 | 441 |
| `assets/icon-12afcc7e8156d847.svg` | any page opens | 160 | 154 |
| `assets/lesson-4d1f7962cc986c6d.js` | a course page opens | 32,802 | 12,668 |
| `assets/lesson-4d1f7962cc986c6d.js.map` | someone opens the browser's tools for developers | 4,888 | 1,050 |
| `assets/lesson-player-1275389b82a39e0a.js` | first click on play or keydown on screen or change on captions or click on transcript | 13,075 | 4,317 |
| `assets/lesson-player-1275389b82a39e0a.js.map` | someone opens the browser's tools for developers | 3,004 | 738 |
| `assets/lesson-scene-09a601f67567f366.js` | first click on open-scene or click on earlier or click on later or input on day or keydown on scene or click on close-scene | 7,715 | 3,419 |
| `assets/lesson-scene-09a601f67567f366.js.map` | someone opens the browser's tools for developers | 1,241 | 434 |
| `assets/style-878b3797ce4dd523.css` | any page opens | 3,813 | 1,603 |
| `course/1/` | the course opens | 8,507 | 3,671 |
| `course/2/` | the course opens | 8,984 | 3,899 |
| `course/3/` | the course opens | 8,266 | 3,645 |
| `data/course-1-782db62fe2f0582b.json` | Play | 346 | 220 |
| `data/course-2-596c03c6ea1add50.json` | Play | 354 | 221 |
| `data/course-3-8b81916decdc0bfb.json` | Play | 350 | 223 |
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
Release `837a097996b2aadb` has 37 files with 4,638,758 bytes. This run opened them in chromium 153.0.8010.12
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
| Chromium Linux | none | 36 | 30 | 15 | 31 | 32 |
| Chromium Linux | 165 ms, 9 Mbit/s | 364 | 530 | 15 | 381 | 381 |
| Chromium Linux | 560 ms, 1.6 Mbit/s | 1180 | 1791 | 15 | 1331 | 1320 |
| Chrome Windows | none | 84 | 68 | 13 | 47 | 55 |
| Chrome Windows | 165 ms, 9 Mbit/s | 412 | 551 | 12 | 395 | 397 |
| Chrome Windows | 560 ms, 1.6 Mbit/s | 1220 | 1811 | 12 | 1354 | 1311 |
| Edge Windows | none | 68 | 62 | 13 | 56 | 56 |
| Edge Windows | 165 ms, 9 Mbit/s | 404 | 553 | 11 | 394 | 404 |
| Edge Windows | 560 ms, 1.6 Mbit/s | 1216 | 1811 | 11 | 1354 | 1311 |
| Firefox Linux | none | 56 | 53 | 3 | 47 | 44 |
| Firefox Linux | 165 ms, 9 Mbit/s | 378 | 374 | 2 | 431 | 428 |
| Firefox Linux | 560 ms, 1.6 Mbit/s | 1192 | 1242 | 3 | 1512 | 1492 |
| Firefox Windows | none | 45 | 40 | 3 | 56 | 52 |
| Firefox Windows | 165 ms, 9 Mbit/s | 407 | 402 | 7 | 465 | 463 |
| Firefox Windows | 560 ms, 1.6 Mbit/s | 1223 | 1269 | 3 | 1579 | 1533 |
| WebKit macOS | none | 91 | 115 | 18 | 431 | 476 |
| WebKit macOS | 165 ms, 9 Mbit/s | 404 | 421 | 18 | 720 | 713 |
| WebKit macOS | 560 ms, 1.6 Mbit/s | 1214 | 1250 | 19 | 1586 | 1573 |
| WebKit Linux | none | 37 | 49 | 43 | 132 | 133 |
| WebKit Linux | 165 ms, 9 Mbit/s | 363 | 373 | 12 | 494 | 493 |
| WebKit Linux | 560 ms, 1.6 Mbit/s | 1173 | 1226 | 11 | 1604 | 1587 |
| Safari macOS | none | 52 | 68 | 24 | 232 | 266 |
| Safari macOS | 165 ms, 9 Mbit/s | 385 | 399 | 12 | 632 | 614 |
| Safari macOS | 560 ms, 1.6 Mbit/s | 1213 | 1253 | 23 | 1496 | 1524 |
| Chromium 86, Linux | none | 99 | 73 | 5 | 65 | 62 |
| Chromium 86, Linux | 165 ms, 9 Mbit/s | 402 | 385 | 5 | 420 | 417 |
| Chromium 86, Linux | 560 ms, 1.6 Mbit/s | 1219 | 1252 | 4 | 1364 | 1343 |
| Firefox 79, Linux | none |  | 80 | 19 | 138 | 122 |
| Firefox 79, Linux | 165 ms, 9 Mbit/s |  | 428 | 12 | 479 | 476 |
| Firefox 79, Linux | 560 ms, 1.6 Mbit/s |  | 1270 | 10 | 1555 | 1531 |
<!-- end -->

## Run it again

From `platform`, with Go 1.26 or newer:

```sh
go vet ./...
go test ./...
go run ./cmd/goweb export --base /repo/ --out ./out/repo
go run ./cmd/goweb preview --out ./out/repo          # then open http://127.0.0.1:8081/repo/course/1/
go run ./cmd/goweb serve --addr 127.0.0.1:8080       # then open http://127.0.0.1:8080/course/1/
go run ./cmd/goweb report                            # what each page downloads, when and why
go run ./internal/replay check ../evidence/traces/*/*.json
```

From `qa`, with Node 22 or newer. Only these tests need it:

```sh
npm ci
npx playwright install chromium firefox webkit
node run.mjs                                         # or --browser firefox, webkit, chrome, msedge,
                                                     # safari (Mac) or android (a phone at adb)
node run.mjs --only delivery                         # a part of the checks
```

The same runs on GitHub: [`go-web-platform.yml`](../.github/workflows/go-web-platform.yml).

## Open: what only a real computer can show

| What | Where | What to do |
| --- | --- | --- |
| The checks on a real graphics card | The Windows test computer | `node run.mjs --browser chrome`, then `--browser msedge` and `--browser firefox`. The report names the graphics card |
| Safari on a real Mac | Any Mac | `sudo safaridriver --enable`, then `node run.mjs --browser safari` |
| Touch, sound, screen lock, battery | An Android phone and an iPhone | Once the demo is published: open it, press Play, lock and unlock the screen, load the page again, choose captions, open the Hebrew course |
| 3D in 4K for 10 minutes | A computer with a 4K screen | Not part of this version. The plan's tests G1, V1 and X1 describe it |
| Film in 8K for 30 minutes, alone and with 3D | The same | Not part of this version, as above |

## Known limits

- Three rare kinds of page code still give another answer than Go, without a message. JSON goes into a
  list that contains itself. A pointer is converted to another struct type with the same fields. Or a
  value is next to a call that changes it through a pointer to a struct type without a name, which
  stands at two places in the code. The repairs are written, but not a part of this version.
- In new versions of Chrome and Edge, a page can be used one round trip to the server later than in
  Firefox and Safari. "Play can be pressed" above shows it.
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
  and WebKit on Linux leaves out as much as it waited. The platform makes both of them wait.
- The iPhone that comes with Apple's tools shows the pages, but its driver can't press anything in
  them. So there are no results from an iPhone.
- GitHub Pages can't set headers. Its files are kept for ten minutes, the ones that never change, too.

## Next

1. Publish the demo on GitHub Pages: start the workflow by hand on `main` with "Publish the demo"
   ticked. It checks the public address by itself.
2. The checks on the test computer and on two phones.
3. Pages that a program makes at random, compared with Go in every browser and in every run of the tests.
4. Every check 300 times in every browser.
