# Go Web Platform

Websites whose page code is written in Go, delivered like any other website. The browser gets
ordinary HTML, CSS and JavaScript modules, and only the parts that a page needs. There is no
WebAssembly, and building a site takes Go and nothing else.

## Why

Go runs in browsers today as WebAssembly, and the whole program has to arrive before the first click
works. This is what a browser downloads to make the course page of the demo usable, from the same Go
code, compressed:

<!-- sizes -->
|  | Bytes |
| --- | --- |
| Go's own WebAssembly target, Go 1.27 | 1,256,666 |
| This platform | 12,726 |

The rest comes when it is used: 4,332 bytes of code with the first Play, and 3,426 when someone
opens the 3D model.
<!-- end -->

[`evidence/STATUS.md`](evidence/STATUS.md) shows how this was measured, in which browsers it was
tested, and what has not been tested yet.

## Try it

You need Go 1.26 or newer.

```sh
cd platform
go run ./cmd/goweb serve                                  # http://127.0.0.1:8080/ with a Go API
go run ./cmd/goweb export --base /repo/ --out ./out/repo  # plain files for any static host
go run ./cmd/goweb preview --out ./out/repo               # http://127.0.0.1:8081/repo/ from these files
go run ./cmd/goweb report                                 # what each page downloads, when and why
```

The demo is a small site with three made-up courses, one of them in Hebrew. You can search them, play
a film with captions, jump to a line of its text, turn a 3D model of the Moon, close the page and
go on later where you stopped. With `serve`, the place is also kept on the server.

## In your own project

A Go server can use the platform for a single page or for all of them. Everything else about the
server stays as it is. [`examples/landing`](examples/landing) is a small complete project: a landing
page with a form that the browser and the server check with the same Go code.

1. Add the command and the packages to your module:

   ```sh
   go get -tool github.com/gav4you/go-web/platform/cmd/goweb@main
   ```

2. Write the code of a page in a package of its own, here `landing`, in a variable `Page`. The next
   part shows what that looks like.

   Every visitor can read this code, and what it uses from your other packages. Of a struct or a map,
   that is always all of it, also a password that stands beside the name of your shop. The line
   `//go:build !js` at the top of each file of a package keeps it on the server: `goweb build` refuses
   page code that uses it. It also warns when a page gets a private key, an address with a password, or
   a text with a name such as `Password`, `APIKey` or `BotToken`. It can't know others.

3. Write this comment into your server, and run `go generate` after each change of the page code, and
   after an update of Go Web or of another module that page code uses. It puts JavaScript into the
   directory `static`, which you commit like any other generated code:

   ```go
   //go:generate go tool goweb build --out static ./landing
   ```

   If the server has several pages, name the packages of all of them in this one command, as in
   `./landing ./account`, because each run writes the list of pages anew.

   The files that a new version replaces stay there for another 30 days, because a page can be open
   for that long and ask for more of its code. `--keep` changes the number of days.

4. Give the files out, and put two pieces into the template of the page: `.Head` into the head,
   before the style sheets, and `.Body` at the end of the body.

   ```go
   //go:embed static
   var files embed.FS
   ```

   ```go
   static, err := fs.Sub(files, "static") // what is in the directory, without its name in front
   code, err := pages.Read(static, "/static/")
   mux.Handle("GET /static/", code)

   page, err := code.Page("landing")
   head := page.Head()
   body, err := page.Body("landing", data) // data reaches the page's Open function
   ```

   This gives out only what `goweb build` wrote. Another file in the same directory, such as your style
   sheet, needs a line of its own. Without it, the server's log tells you when somebody asks for the file.

   ```go
   mux.Handle("GET /static/app.css", http.StripPrefix("/static/", http.FileServerFS(static)))
   ```

   These files are the same for everybody. So give them out in front of middleware for sessions, or of
   some that limits how many requests a visitor can send.

   The path in `pages.Read` is the one that browsers ask for. If a server in front of yours, such as
   nginx, puts your website into a folder, it begins with the folder, as in `"/shop/static/"`. The line
   of the mux stays as it is if that server takes the folder away again.

   If your server sends a `Content-Security-Policy`, `page.Policy()` is what `script-src` needs
   besides `'self'`. A page also has to reach your server with `connect-src`, for example with
   `'self'`, to ask again when something didn't arrive. If the policy has `trusted-types`, add
   `goweb goweb-first` there. If it only trusts scripts with a nonce, set `page.Nonce` for each
   answer, in a copy of the page.

5. Add two messages for the day when something goes wrong, each with the id that the platform looks
   for:

   ```html
   <p id="goweb-waiting">A part of this page is missing, or this browser is too old for it. <a href="/">Load the page again</a></p>
   <p id="goweb-stopped" role="alert" hidden>This page stopped. Reload the page to continue.</p>
   ```

   The first one is removed as soon as the page's code runs. A few lines in your style sheet show it
   when that takes more than four seconds, as in
   [the example](examples/landing/style.css). It also stays when someone opens a page from the disk,
   because most browsers run its code only when it comes from a web server. The second one appears if
   page code makes a mistake, because then nobody can trust what the page would do next.

6. Think of phones. On many of them, Chrome waits after each tap for a second one, which would mean
   zooming. If someone quickly taps two buttons, it forgets the first. One line in your style sheet
   prevents that, and two fingers still zoom:

   ```css
   html { touch-action: manipulation; }
   ```

When someone forgets step 3, a server that runs beside its source writes into its log which files
and modules have changed, and `go tool goweb build --check` tells a test or a build server. Page
code gives the answers of the Go that translated it, and Go 1.27 knows more letters than Go 1.26,
for example. So with another version of Go, the check only looks whether the sources are the same.
On Windows, git writes other line ends into a text for `//go:embed`, and page code has them, too.
The line `* text=auto eol=lf` in `.gitattributes` keeps it the same on every computer. The
translator is not part of the finished server.

## Page code

A page is a Go variable that connects elements to functions. This is most of the
[home page](platform/internal/home/page/page.go):

```go
var Page = web.Page[home.State]{
	Open:    Open,
	Loading: Loading,
	Actions: []web.Action[home.State]{
		{Name: "query", On: "input", ID: "query", Do: search.Type},
		{Name: "lang", On: "change", ID: "lang", Do: search.Choose},
		{Name: "catalog", Do: search.Arrived},
	},
}

func Open(s *home.State, b *web.Browser, start web.Start) {
	// ...
	b.Enable("query", true)
}
```

`Open` is in the same package and arrives with the page. `search` is another package, so its code
arrives with the first letter that someone types. Nobody has to write that down: the platform works
out what can wait, and lets it wait only if the page starts the same way and gets smaller. So each
function in this variable needs a name: `goweb build` refuses `Open: func(…) {…}`.

A function gets the state of the page and the event, and asks the browser for what should happen.
Because it is ordinary Go, `go test` can run the whole page without a browser. Package
[`web/webtest`](platform/web/webtest) opens a page, fires its events, and says what the page asks for.

What people do before the page's code has arrived waits for it: what they type and choose, clicks,
keys, and a form that they send. If your server also understands a form without page code, say so with
`Native: true` in the form's action for `submit`. The browser then sends the form itself as long as
the page's code isn't there, when the form's code can't be loaded, or when the page has stopped. The
landing page's order form works that way.

### Clicks, keys and dragging

An action can wait for every event that a browser knows. The event tells where on the element it
happened, in which row of a list (`Target`), which keys were down, and what somebody pasted or dropped.

```go
var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "more", On: "click", ID: "more", Prevent: true, Do: More},        // a link
	{Name: "save", On: "keydown", Keys: "Ctrl+s", Do: Save},                 // also Command and S on a Mac
	{Name: "menu", On: "contextmenu", ID: "notes", Prevent: true, Do: Menu}, // the right button of the mouse
	{Name: "done", On: "drop", ID: "done", Do: Done},                        // a card, a text or files
	{Name: "phone", Do: Phone},
}}

func Open(s *State, b *web.Browser, start web.Start) {
	b.Match("phone", "(max-width: 600px)")
}

// Phone runs at once, and each time that the window becomes narrower or wider than that.
func Phone(s *State, b *web.Browser, e web.Event) { b.Show("sidebar", !e.OK) }

func Menu(s *State, b *web.Browser, e web.Event) {
	b.SetAttr("menu", "style", "left: "+strconv.Itoa(e.X)+"px; top: "+strconv.Itoa(e.Y)+"px")
	b.Show("menu", true)
}
```

* A list that changes needs one action and not one for each row. An action for `click` on the list gets
  the `value` of the button that somebody has pressed, also of one that came later:

  ```go
  {Name: "remove", On: "click", ID: "notes", Do: Remove}, // <ul id="notes">… <button value="7">Remove</button>

  func Remove(s *State, b *web.Browser, e web.Event) {
  	if e.Value != "" { // "" is a click beside the buttons
  		b.PostForm("removed", "/notes/remove", web.Form{"id": {e.Value}}, 5000)
  	}
  }
  ```
* `Prevent` switches off what the browser does by itself, such as following a link. Whoever presses
  Ctrl still gets the link in a new tab. The browser also follows it before the page's code is there,
  so give it an address that your server answers, such as `/notes?page=2`.
* An action with `Keys` doesn't take them away from a field that needs them, such as letters or Ctrl+Z.
* To let people pull something, wait for `pointerdown`, `pointermove` and `pointerup` on the same
  element. They come from a mouse, a finger and a pen. With the style `touch-action: none`, a finger
  doesn't scroll the page there.
* Cards that people drag from one list to another need `draggable="true"` and an `id`. The action for
  `drop` finds this `id` in `Value`, and files from the computer in `Files`.
* iPhones send no `contextmenu`, and never ask before somebody leaves. So let people open such a menu
  in another way, too, and keep a long text with `Save`.
* `AskBeforeLeaving(true)` lets the browser ask before somebody leaves something that isn't saved.
* `Measure` asks how large an element is and where it stands. Actions for `resize` and `scroll` with an
  `ID` hear when that element gets another size, and how far it is scrolled.
* `ShowDialog` opens a `<dialog>` in front of the page, and the rest of the page waits until it's closed.
  `SetProblem` says what is wrong in a field, as the browser does with one that is required. `Insert` puts
  a text where the cursor is, such as an emoji, and `Select` selects all that is in a field.

### Requests, files and cookies

`Fetch`, `Post`, `Put` and `PostForm` send the usual requests. `Send` can do the rest: headers, other
methods, and files.

```go
func Save(s *State, b *web.Browser, e web.Event) {
	b.Send(web.Request{Action: "saved", Method: "PATCH", Address: "/notes/7",
		Header: web.Header{"Authorization": "Bearer " + s.Token}, Body: s.Note})
}

func Upload(s *State, b *web.Browser, e web.Event) {
	b.Send(web.Request{Action: "saved", Address: "/photos", Form: e.Form(), Files: e.Files})
}

func Saved(s *State, b *web.Browser, e web.Event) {
	if e.OK {
		b.OpenPage(e.Address) // where http.Redirect led, such as "/notes/7"
	}
}
```

* `Upload` is `Send` for large files. Its action also hears how much is there, as a number up to 100 in
  `Value`, which can go right into a `<progress max="100">`.
* `Files` in the event of a form or of a field has the files that somebody chose. What is in them stays
  in the browser: `ReadText` asks for the text of one, and `SetAttr("photo", "src", file.Address)` shows
  a photo. Your server gets them as if the browser had sent the form, so `r.FormFile` finds them.
* A request that saves something goes on when somebody leaves the page, as long as it is small. One
  with files doesn't, so open the next page when the reply is there.
* `OpenPage` only opens pages of your own website, because an address can come from a stranger.
  `OpenWebsite` opens others.
* `SetCookie` keeps something that your server gets with each request, such as a theme. What says who
  somebody is should be a cookie of your server with `HttpOnly`, which no script can read.
* A page can only read the reply of another website if that allows it, and only those of its headers
  that `Access-Control-Expose-Headers` names.
* Middleware against forged requests, such as gorilla/csrf, wants a token in a header. Give it to the
  page with `data`, and write it into the `Header` of each request that changes something. Go's own
  `http.CrossOriginProtection` needs none.

### The address and Back

A page can show something else without opening another page, and still have an address for that. Then
people can load it again, send a link to it, and go back.

```go
var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "go", On: "click", ID: "sizes", Links: true, Do: Go}, // links in there, such as /shoes?size=42
	{Name: "back", On: "popstate", Do: Back},
}}

func Open(s *State, b *web.Browser, start web.Start) { show(b, start.Address) }

func Go(s *State, b *web.Browser, e web.Event) {
	b.PushAddress(e.Address)
	show(b, e.Address)
}

func Back(s *State, b *web.Browser, e web.Event) { show(b, e.Address) }

func show(b *web.Browser, address string) {
	b.SetText("size", web.Query(address).Get("size"))
}
```

* Your server has to answer each of these addresses with this page. A handler for `/shoes` does that
  for every size, and one for `/shoes/{size}` for addresses such as `/shoes/42`.
* With `Links: true`, page code answers the links in an element, or without an `ID` all links of the
  page. The browser still follows those to other websites, to files, and to a place in the page, such
  as `#prices`, and it opens a link in a new tab if somebody wants that.
* `ReplaceAddress` makes no step for Back. It is for what changes often:
  `b.ReplaceAddress("?" + web.Form{"q": {e.Value}}.Encode())` keeps a search in the address while
  somebody types.
* An address can come from anybody, so `web.Path`, `web.Query` and `web.Fragment` never fail. What makes
  no sense in it stays out.
* Whoever goes back finds the page as far down as it was, also when its list only comes with the answer
  to a request. `GoBack` does the same as the browser's button.
* An address without `/` at the beginning, such as `help.html`, counts from the page's own address. If
  the path of that changes, the link leads somewhere else.
* Who doesn't see the page has to hear that it shows something else now. `b.Focus("title")` does that
  for a heading with `tabindex="-1"`. If the element `<title>` has an `id`, `SetText` gives the page
  another name, too.
* `ScrollTo` takes people to an element, and `Reveal` only as far as it takes to see it, such as the
  newest message in a chat.

### HTML and news from your server

Your server can make a part of a page as it makes the whole one, for example with `html/template` or
templ. `SetHTML` shows it, and `AddHTML` puts it behind what stands there already. With `WhenVisible`,
a list gets its next rows when somebody comes to its end:

```go
var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "end", Do: End},
	{Name: "rows", Do: Rows},
}}

func Open(s *State, b *web.Browser, start web.Start) { b.WhenVisible("end", "more") }

func End(s *State, b *web.Browser, e web.Event) {
	s.Page++
	b.Fetch("rows", "/notes/rows?page="+strconv.Itoa(s.Page), 5000)
}

func Rows(s *State, b *web.Browser, e web.Event) {
	if e.OK && e.Body != "" { // the last page of rows is empty
		b.AddHTML("notes", e)
		b.WhenVisible("end", "more") // an element behind the list
	}
}
```

* The handler has to say that this is HTML: `w.Header().Set("Content-Type", "text/html; charset=utf-8")`.
  Everything else shows as a text, with all its signs, and so does what comes from another website. So
  it's safe to show what visitors have written if your templates escape it, as `html/template` does.
* An action for an element that comes this way needs `Optional: true`. One for the whole list finds the
  row in `Target`.
* When somebody's login has ended, your server may send the browser on to the page for that. `Address`
  in the event says where a reply came from. Better, let the handler answer 401.
* `Remove` and `MoveBefore` take a row out or put it elsewhere, for example after somebody has dragged it.
* `Arrange` makes the rows of a list those that your data has now, and only touches what is different. So
  nobody who reads with the keyboard or writes in a row loses the place when others change the list.
  [Package live](platform/internal/conform/live/live.go) is a wall on which several people pin and move
  notes, with `Listen` and `Arrange`.
* `Copy` puts a text on the clipboard when somebody clicks. Have the text ready by then.

`Listen` hears what your server sends by itself, such as a new price or a message in a chat.
`pages.Tell` is the other side of it:

```go
b.Listen("price", "/prices") // the action "price" gets each event, with its Data in Body

func prices(w http.ResponseWriter, r *http.Request) {
	news := shop.Subscribe() // a channel, first with the price of now
	defer shop.Unsubscribe(news)
	err := pages.Tell(w, r, news, func(price string) pages.Event {
		return pages.Event{Data: price}
	})
	if err != nil {
		log.Print(err)
	}
}
```

[`example_test.go`](platform/pages/example_test.go) has the shop as well.

* Let each connection begin with what the page should show now. It can break at any time, and while
  nobody sees the page, `Listen` closes it: browsers open only six to one website without HTTP/2, so
  the seventh tab would never load. `ListenAlways` goes on, for example to count messages in the title.
* The `Name` of an event comes as `Value`. If it ends with `html`, such as `comment.html`, `SetHTML`
  shows its `Data` as HTML.
* `Tell` also sends a line every 15 seconds. When it stays away, the page opens another connection,
  and services in front of a server close one on which nothing happens.
* Some middleware keeps an answer back until it's complete. `Tell` says so if it can see that. With
  Fiber 2, leave these addresses out of the ETag middleware.
* A service worker has to leave these requests alone. Many that people copy keep every answer, and give
  old news out again. The first line of its listener for `fetch` can be
  `if (event.request.cache == "no-store") return;`.
* Other packages that write server-sent events work as well.

`Stream` is `Send` for an answer that your server writes while people read it, such as one of a
language model. The action gets an event for each part, with all of the text so far in `Body`:

```go
func answer(w http.ResponseWriter, r *http.Request) {
	for part := range model.Answer(r.Context(), r.FormValue("question")) {
		_, err := fmt.Fprint(w, part)
		if errors.Join(err, http.NewResponseController(w).Flush()) != nil {
			return // nobody reads it any more
		}
	}
}
```

When somebody leaves the page or presses a button for `Cancel`, `r.Context()` ends on the server. With
Fiber it never does, and writing gives an error after a while.

### Text with bold words, links and lists

Package [`web/rich`](platform/web/rich) makes an editor of any element:

```go
var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "text", Do: Text},
	{Name: "look", On: "click", ID: "buttons", Do: Look}, // <button id="bold" value="strong">Bold</button> …
}}

func Open(s *State, b *web.Browser, start web.Start) {
	rich.Set(b, "note", s.Note)
	rich.Edit(b, "text", "note")
}

func Look(s *State, b *web.Browser, e web.Event) { rich.Format(b, "note", e.Value) }

func Text(s *State, b *web.Browser, e web.Event) {
	b.SetAttr("bold", "aria-pressed", strconv.FormatBool(rich.Has(e, rich.Bold)))
	if e.OK { // the text is new, and not only the place of the cursor
		s.Note = e.Value // <p>Bring <strong>two</strong> lamps</p>
	}
}
```

* The text is a short piece of HTML with paragraphs, headings, lists, links, and bold, italic, underlined
  and struck words. All browsers give the same one. Colors, sizes and pictures that somebody pastes stay out.
* Your server has to pass what it gets through `rich.Clean` before it stores or shows it, because anybody can
  send it something else: `template.HTML(rich.Clean(r.PostFormValue("note")))`. Whatever goes in, no code
  comes out, and links only lead to websites, mail addresses and phone numbers.
* `rich.Plain` gives the words alone, for a search or a limit.

### What the computer of a visitor can do

Package [`web/device`](platform/web/device) asks where the visitor is, shows notifications, shares something
with other apps, reads the clipboard for a button "Paste", prints, fills the screen, keeps it on, saves a
text as a file, and tells the other open tabs of your website something:

```go
func Near(s *State, b *web.Browser, e web.Event) { device.Locate(b, "here", 10000) }

func Here(s *State, b *web.Browser, e web.Event) {
	north, east, _, ok := device.Place(e)
	if !ok {
		b.Show("town", true) // a field to write it
		return
	}
	b.Fetch("shops", fmt.Sprintf("/shops?north=%f&east=%f", north, east), 5000)
}
```

* Visitors can say no, and no browser has everything. `OK` is false then, so a page needs another way, too.
* Ask when somebody has pressed a button for it. Browsers refuse most of it otherwise.
* Package [`web/socket`](platform/web/socket) keeps a WebSocket open. `Listen` and a request do for most
  pages, and need nothing else on the server.

### Charts and other drawings

Package [`web/canvas`](platform/web/canvas) draws into an element `<canvas>`. A `Drawing` has the
browser's own names for what it does, so every guide to drawing in a canvas helps here, too. This chart
always fits its place:

```go
var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "sized", On: "resize", ID: "sales", Do: Sized}, // once at the start, too
}}

func Sized(s *State, b *web.Browser, e web.Event) {
	canvas.Draw(b, "sales", bars(s.Sales, float64(e.Width), float64(e.Height)))
}

// bars draws a bar for each value. The largest one is as high as the canvas.
func bars(values []float64, width, height float64) canvas.Drawing {
	var d canvas.Drawing
	d.FillStyle("var(--accent)")
	room := width / float64(len(values))
	for i, v := range values {
		h := height * v / slices.Max(values)
		d.FillRect(float64(i)*room, height-h, room-4, h)
	}
	return d
}
```

* `bars` is an ordinary function, and `String` writes its drawing down as a list of steps. So `go test`
  can say what a chart looks like, as [`example_test.go`](platform/web/canvas/example_test.go) does.
* All numbers are pixels as in CSS. The canvas always has as many pixels as the screen in its place, so
  lines and letters are sharp. When the size, the screen or a font changes, it's drawn once more by
  itself, and when a picture in it comes later.
* A color can come from your style sheet, such as `var(--accent)` or `currentcolor`. If other colors
  apply there in the evening, the drawing follows. If your page has a button for them, draw once more in
  its action.
* What stands between `<canvas>` and `</canvas>` is for people who can't see the picture, for example a
  table with the same numbers.
* `Add` draws on top, such as the next piece of a line that somebody draws by hand. With
  `touch-action: none` in the canvas's styles, a finger draws and doesn't scroll the page.
* For something that moves, `b.NextFrame("move")` runs an action right before the next picture, and
  `Time` in its event says how far it should be by then.
* `File` makes a PNG, JPEG or WebP of the drawing, to send it or for a link with `download`.
  `MeasureText` says how wide a text gets.
* Filters, conic gradients and the space between letters aren't there, because browsers that Go Web
  still supports don't have them, and page code can't read the colors of single pixels.
  [`web/gl`](platform/web/gl) runs a shader, for example for something in 3D.

### Long calculations

While an action runs, nobody can click or type. So what takes longer than a blink belongs into a `Job`,
which the browser does beside the page:

```go
var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "find", On: "click", ID: "find", Do: Find},
	{Name: "found", Do: Found},
}, Jobs: []web.Job{
	{Name: "doubles", Do: Doubles},
}}

func Find(s *State, b *web.Browser, e web.Event) {
	b.Cancel("found") // the job before, if it still runs
	b.Work("found", "doubles", strings.Join(s.Names, "\n"))
}

// Found hears how far the job is, and then its result.
func Found(s *State, b *web.Browser, e web.Event) { b.SetText("doubles", e.Body) }

// Doubles finds names that are nearly the same, such as Meyer and Meier.
func Doubles(input string, tell func(text string)) (string, error) {
	names := strings.Split(input, "\n")
	var found []string
	for i, a := range names {
		tell(strconv.Itoa(100*i/len(names)) + " %")
		for _, b := range names[i+1:] {
			if near(a, b) {
				found = append(found, a+" and "+b)
			}
		}
	}
	return strings.Join(found, "\n"), nil
}
```

* A job is an ordinary function that `go test` and your server can call, too. It gets a text and returns
  one, and `encoding/json` makes a text of anything else.
* The action hears what the job tells with `Part` true. The same text twice in a row counts once. When
  the job returns an error, `OK` is false, and `Body` has its text.
* The browser downloads the code of a job when a page asks for it for the first time. If it doesn't
  come, `OK` is false, too, and the next `Work` tries again.
* As many jobs run at once as the computer has processors, without the one that the page needs, and the
  others wait. So what can be divided is ready sooner with a job for each part. `Cancel` ends the jobs of
  an action, and leaving the page ends all.
* A job shares nothing with its page. `goweb build` refuses one that uses a package variable that can
  change, and names it. Hand over what the job needs in its input.
* Starting a job takes the browser 5 to 40 milliseconds, so short work stays in the action. In the
  console on your own computer, you find the actions that take too long.
* Whole numbers up to 2⁵³ are quick in a browser, and larger ones, as in many hashes, aren't.
  [What else is quick](platform/emit/README.md#where-a-browser-differs-from-go) depends on what page
  code can see in the source.
* If your `Content-Security-Policy` only trusts scripts with a nonce, a page with jobs also needs
  `worker-src 'self'` there.

Page code is a part of Go, not all of it. What can't be translated exactly is refused with its file
and line. [`platform/emit/README.md`](platform/emit/README.md) has the list, the few places where a
browser differs from Go, and all the JavaScript that is written by hand.

### Waiting, goroutines and channels

An action can wait for the clock, for a channel or for another goroutine. The page goes on meanwhile,
and other actions run:

```go
// Search asks the server when somebody has stopped typing for a moment.
func Search(s *State, b *web.Browser, e web.Event) {
	s.Letters++
	letters := s.Letters
	time.Sleep(300 * time.Millisecond)
	if letters == s.Letters {
		b.Fetch("found", "/search?q="+url.QueryEscape(e.Value), 5000)
	}
}
```

* `go`, channels, `select`, the locks of package `sync`, timers and package `context` work as in Go. The
  first goroutine makes a page about 550 bytes larger, and one with a channel 950, after compression.
* All goroutines of a page share one thread, as in a Go program with one processor. While one of them
  calculates, nobody can click or type, so a long calculation still belongs into a job.
* The state can have changed when an action goes on after a wait. The example relies on that.
* The answer to a request comes as an event of its own. To wait for it in the middle of a function, let
  the action for the answer send it to a channel.
* A page whose goroutines all wait isn't broken, because the next click can wake one. So a goroutine
  that waits for something that never comes just stays there. A job in which all wait stops the page
  with Go's words, "all goroutines are asleep".
* `go test` runs such pages, too. `Sleep` in package [`web/webtest`](platform/web/webtest) lets time
  pass for them.

### What several pages share

A header with a menu, or the number of things in the basket, stands on every page. Its code is a
package of its own, with a `State` that is a part of each page's `State`:

```go
package layout

type State struct{ Menu bool }

func Menu(s *State, b *web.Browser, e web.Event) {
	s.Menu = !s.Menu
	b.Show("menu", s.Menu)
}
```

Each page has a line for each action of the header, and hands over that part:

```go
package shop

type State struct {
	layout.State
	Size string
}

var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "menu", On: "click", ID: "menu-button", Do: menu},
	{Name: "size", On: "change", ID: "size", Do: Size},
}}

func menu(s *State, b *web.Browser, e web.Event) { layout.Menu(&s.State, b, e) }
```

One document has one such page at a time. A part that arrives later as HTML brings no page code of its
own, but the actions of the page can be for its elements.

### Without a connection

A schedule, a recipe or a calculator is worth opening on a train, too. With two lines, a browser keeps
a page that somebody has opened once:

```go
page.Offline = "/offline.js" // before page.Body

mux.HandleFunc("GET /offline.js", pages.Offline)
```

While there is a connection, nothing changes, and your server answers each time. Without one, the
browser shows the page as it was at the last visit. It has the styles, pictures and fonts that came
from your server, and all of its code, also jobs and the code that comes later. Films and files from
other websites are missing.

* What the browser keeps is what everybody gets. After each visit it asks your server for the page once
  more, without cookies. So nothing that you only show to somebody who is signed in stays on a computer
  that others use, too.
* A page isn't kept if it sends others to a login, or has `no-store` or `private` in its
  `Cache-Control`. The browser's console says why.
* What a page asks your server for still needs a connection. In a page without one, the element `html`
  has `data-offline`, so your style sheet can take away what makes no sense then:
  `[data-offline] .order { display: none }`.
* It works for pages in the folder of `/offline.js` and below, at addresses with `https://` or
  `http://localhost`. A browser keeps the last 50 that somebody has opened. Safari forgets them after
  [seven days](https://webkit.org/blog/10218/full-third-party-cookie-blocking-and-more/) on which
  somebody used Safari, but not the website.
* On a Mac, the copy can have a style sheet or a picture from before for up to a day when its address
  has stayed the same. With a connection, everybody sees the new one at once.
* In a copy, a style sheet, picture or font waits two seconds for your server, and then comes from the
  copy, too.
* To stop, take the line of the mux away. As soon as your server says that nothing is at the address,
  a browser removes all that it has kept, at the next visit of any page in the folder. To stop for one
  page, leave out its `Offline`.
* If your `Content-Security-Policy` only trusts scripts with a nonce, the page also needs `worker-src
  'self'`. If it has `trusted-types`, add `goweb-offline` there.
* A page without page code can have it, too. Put this into its HTML in place of the first line:
  `<script async id="goweb-offline" src="/offline.js"></script>`.
* It is a service worker, and a website can only have one for a folder. If yours already has one, that
  one stays, and the console says so.
* Your server gets the requests for pages from that service worker then. So their `Sec-Fetch-Dest` is
  `empty` and no longer `document`, and Safari names `/offline.js` as the `Referer` when somebody has
  typed the address.

It isn't worth it for a page that is of no use without your server, such as a search or a basket, for
one that only people see who are signed in, and for one whose address is a secret. Your server also
answers twice for each visit. The second request accepts nothing but `text/html`, so one that counts
visitors can tell it from the first.

### While you make a page

Some mistakes are none for a browser. It does nothing, or something else, and tells nobody. `goweb
build` refuses those that it can see, such as an event called `clik` or a time limit of 5
milliseconds. The rest shows when the page runs. So on your own computer, at an address such as
`http://localhost:8080` or `https://my-shop.test`, a page loads one more small file, which writes
hints into the browser's console:

```
goweb: the button "help" also sends the form that it stands in. If it shouldn't, give it type="button"
goweb: two elements have the id "price". Page code only finds the first one
```

Visitors of your website never download that file. It only comes at `localhost`, `127.0.0.1`,
`[::1]` and names that end with `.localhost` or `.test`. If you work at another address, such as the
one that a service in the cloud gives your page, open the page at one of these now and then. A page
with a `Nonce` goes without the file, too, and `page.NoHints` switches it off. `println` in page code
writes to the console, too.

If the message `goweb-waiting` shows and the console says nothing, `.Head` is missing in the page. If
the console says that a file of the page isn't there (404), browsers find it under another path than
`pages.Read` got, see step 4. If it says that a digest in `integrity` is wrong, something between
`goweb build` and the browser changes the files, such as middleware that compresses them a second time.

### Together with Turbo, HTMX and other scripts

Other scripts can work on the same page. When one of them puts a new element in the place of an old
one, the actions go on with the new one. If only some visitors get an element, or if it comes later,
say `Optional: true` in its action. Without that, a missing element stops the page, because it is
usually a mistake.

Some scripts load the next page themselves and put it into the same document. Its code starts anew
then, as if the browser had opened the page. The page before gets its event `pagehide`, in which it
can still save something or send it to the server. One document can have one page of Go code at a time.

* Turbo sends each address to your server as the link has it. When your server sends the browser on
  to another one, such as from `/shop` to `/shop/`, page code may start before Turbo has corrected the
  address, and then a request to `price` goes to `/price`. So give links the last address.
* HTMX only takes the body of the next page, for example with `hx-boost`. So put `.Head` at the
  beginning of the body instead, or use HTMX's extension `head-support`. If you forget it, the page
  says that a part of it is missing.
* With `hx-boost`, HTMX also sends the forms that page code handles, and follows links in spite of
  `Prevent`. Give those `hx-boost="false"`.
* After `AskBeforeLeaving(true)`, the browser follows links itself, so that it can ask. It can't ask
  whoever goes back to a page that such a script has shown before.
* When somebody goes back to an address that page code has made, these scripts ask your server for the
  page. Its code starts anew then, so `Open` has to show what belongs to `start.Address`.
* These scripts keep copies of pages, and show them to whoever goes back. A copy has none of the
  page's variables, so page code asks both to keep none of its page. Whoever goes back stays on the
  page before until your server has answered, and then finds the page as far down as it was, with the
  same in its fields.
* Since version 8.0.21, Turbo asks your server again when somebody follows a link to a place in the
  same page, such as `#prices`. The page starts anew then, with empty fields. With
  `data-turbo="false"`, such a link only goes to that place.
* The pages share the small script of the first one. So if one of them has a `Report`, all of them
  need it.
* If your server sends a policy with `trusted-types`, add `'allow-duplicates'` there.

### Together with Tailwind

[go4wind](https://github.com/gav4you/go-tailwind) is Tailwind in Go, so your styles need no Node.js either.
Both commands can write into the same directory:

```go
//go:generate go tool goweb build --out static ./landing
//go:generate go tool go4wind -i input.css -minify -o static/app.css
```

* The style sheet needs a line of its own in your server, as step 4 above says.
* Tailwind also looks for classes in page code. But if your style sheet names the folders to look in,
  name those of your page code, too, as in `@source "./landing";`. Otherwise a class that only page code
  has gets no style, and nobody says so.
* Keep it out of what `goweb build` writes, with `@source not "./static";`. Some words in JavaScript look
  like classes, and then it matters which command runs first.
* With Tailwind 3, an element with a class such as `flex` shows even when page code hides it. The line
  `[hidden] { display: none !important }` in your style sheet prevents that. Tailwind 4 has it already.

### When something goes wrong

A mistake leads to its line in Go. Beside each file with page code, `goweb build` writes a source map
(`.js.map`). It has the names of functions and files and the numbers of lines, but no code. Browsers
ask for it only when someone opens their tools for developers, which then show the lines of Go.

To hear of mistakes that visitors had, name an address of your server in the page:

```go
page.Report = "/mistakes" // before page.Head()

mux.HandleFunc("POST /mistakes", func(w http.ResponseWriter, r *http.Request) {
	text, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
	log.Printf("page code went wrong at %q in %q: %q", r.Referer(), r.UserAgent(), code.Where(string(text)))
})
```

The browser sends one request there when page code stops the page, when it can't read the code, or
when the code hasn't come after 20 seconds. `Where` puts the lines of Go into the text:

```
Error: index out of range [3] with length 3
    at form.price (example.org/shop/form/form.go:41)
    at form.Typed (example.org/shop/form/form.go:27)
```

For a text from somewhere else, such as an e-mail, there is `go tool goweb where --out static error.txt`.
If your server doesn't give out the maps, `Where` works all the same.

## Browsers

Page code runs in Chrome and Edge from version 85, in Firefox from 79 and in Safari from 14, all of
2020. An older browser shows the message `goweb-waiting`, and forms with `Native: true` still work.
[`evidence/STATUS.md`](evidence/STATUS.md) says which versions have been tested.

## Folders

| | |
| --- | --- |
| [`platform/web`](platform/web) | What page code uses: events, requests to the browser, drawings, video, 3D |
| [`platform/emit`](platform/emit) | The translator from Go to JavaScript modules |
| [`platform/pages`](platform/pages) | Connects the pages of a Go server to their code |
| [`platform/cmd/goweb`](platform/cmd/goweb) | The command that translates page code, and builds and serves the demo |
| [`platform/internal`](platform/internal) | The demo itself: courses, pages, API, export and rollback |
| [`examples/landing`](examples/landing) | A project of its own that uses the platform |
| [`qa`](qa) | Browser tests. Only these need Node |
| [`evidence`](evidence) | Results, recordings and open questions |

## State

This is the first version, built after the plan in
[`research/implementation/CLAUDE-public.md`](https://github.com/gav4you/Golang-Development-Project/blob/main/research/implementation/CLAUDE-public.md) and the
[landing page test](https://github.com/gav4you/Golang-Development-Project/blob/main/research/implementation/landing-page-test-2026-12-24.md) of 24 December 2026.
There is no release yet, and names can still change.

The project is under the [Mozilla Public License 2.0](LICENSE). It is part of the
[Golang Development Project](https://github.com/gav4you/Golang-Development-Project), which has a copy of
this repository in `projects/go-web`. Changes belong here: the copy is replaced each time.
