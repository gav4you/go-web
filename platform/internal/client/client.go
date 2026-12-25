// Package client makes what a browser gets: the pages, the modules that goweb
// translates from the page code, and the files that go with them.
//
// The static export and the native server use the same Site, so both deliver the
// same pages. They only differ in where the lesson data and the progress live.
package client

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/sha512"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/emit"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/content"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/home"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"
)

//go:embed files
var files embed.FS

// Options say what kind of site to make.
type Options struct {
	Base     string    // the path that the site lives under, such as / or /repo/
	Courses  int       // the number of courses
	Native   bool      // pages use the API of the native server
	Mode     emit.Mode // how the page code is divided
	Readable bool      // keep names in the page code
	Trace    bool      // report every step of the page code, for tests
}

// File is one file of the site.
type File struct {
	Path    string // relative to the base, such as assets/style-0123456789ab.css
	Type    string // its media type
	Data    []byte
	Zipped  []byte // the same after gzip, or nil if that doesn't help
	Digest  string // SHA-256 in hexadecimal
	Trigger string // what makes a browser fetch it
	Fixed   bool   // the name holds the digest, so the file never changes
}

// Site is everything that a site serves, except for the pages of the courses and
// their lesson data, which are made one by one. It doesn't change once it is
// made, so a server can use it for many requests at a time.
type Site struct {
	Options Options
	Files   map[string]*File
	Courses []course.Course
	Lesson  *emit.Output // the page code of a course
	Home    *emit.Output // the page code of the home page

	pages   *template.Template
	shared  shared
	modules map[string]string // the "goweb" element without the key, by page
	posters map[string]string
	catalog string
	tracks  map[string]string // the address of captions by their text
}

// shared is what every page needs.
type shared struct {
	Base, Style, StyleDigest, Icon string
}

const (
	lessonPage = "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson/page"
	homePage   = "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/home/page"
)

// Sources are the packages that hold the pages, for emit.Load.
var Sources = []string{lessonPage, homePage}

// New makes a site with the built-in courses from the page code in prog.
func New(prog *emit.Program, opts Options) (*Site, error) {
	return With(prog, opts, content.Courses(opts.Courses))
}

// With makes a site with these courses.
func With(prog *emit.Program, opts Options, courses []course.Course) (*Site, error) {
	base, err := CleanBase(opts.Base)
	if err != nil {
		return nil, err
	}
	opts.Base, opts.Courses = base, len(courses)
	if len(courses) < 1 {
		return nil, fmt.Errorf("a site needs at least one course")
	}
	s := &Site{Options: opts, Files: map[string]*File{}, Courses: courses, modules: map[string]string{}, posters: map[string]string{}, tracks: map[string]string{}}
	s.shared.Base = base
	if s.pages, err = template.New("").Funcs(template.FuncMap{"clock": course.Clock, "direction": course.Direction}).ParseFS(files, "files/*.html"); err != nil {
		return nil, err
	}
	style, err := files.ReadFile("files/style.css")
	if err != nil {
		return nil, err
	}
	f := s.fixed("assets/style.css", "text/css; charset=utf-8", minifyCSS(style), "any page opens")
	s.shared.Style, s.shared.StyleDigest = s.url(f), integrity(f.Data)
	icon, err := files.ReadFile("files/icon.svg")
	if err != nil {
		return nil, err
	}
	s.shared.Icon = s.url(s.fixed("assets/icon.svg", "image/svg+xml", icon, "any page opens"))
	page := emit.Options{Mode: opts.Mode, Readable: opts.Readable}
	if s.Lesson, err = prog.Page(lessonPage, "Page", page); err != nil {
		return nil, err
	}
	if s.Home, err = prog.Page(homePage, "Page", page); err != nil {
		return nil, err
	}
	s.scripts("lesson", s.Lesson, "a course page opens")
	s.scripts("home", s.Home, "the home page opens")
	if err := s.media(); err != nil {
		return nil, err
	}
	var catalog course.Catalog
	for _, c := range s.Courses {
		for _, lang := range content.Languages {
			// Courses with the same captions share one file.
			text := content.Captions(c, lang.Code)
			if s.tracks[text] == "" {
				s.tracks[text] = s.url(s.fixed("media/"+c.Clip.Name+"-"+lang.Code+".vtt", "text/vtt; charset=utf-8", []byte(text), "Play"))
			}
		}
		catalog.Courses = append(catalog.Courses, course.Entry{ID: c.ID, Lang: c.Lang, Title: c.Title, Summary: c.Summary})
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		return nil, err
	}
	s.catalog = s.url(s.fixed("assets/catalog.json", "application/json", data, "first search"))
	return s, nil
}

// CleanBase checks the path that a site lives under.
func CleanBase(base string) (string, error) {
	if base == "" {
		base = "/"
	}
	if !strings.HasPrefix(base, "/") || !strings.HasSuffix(base, "/") {
		return "", fmt.Errorf("base %q has to start and end with a slash", base)
	}
	if base == "/" {
		return base, nil
	}
	for part := range strings.SplitSeq(strings.Trim(base, "/"), "/") {
		if part == "" || part == "." || part == ".." || strings.Trim(part, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.") != "" {
			return "", fmt.Errorf("base %q may only hold letters, digits, dots, - and _ between its slashes", base)
		}
	}
	return base, nil
}

func (s *Site) url(f *File) string { return s.Options.Base + f.Path }

// fixed adds a file whose name holds the start of its digest.
func (s *Site) fixed(name, kind string, data []byte, trigger string) *File {
	f := NewFile(name, kind, data, trigger)
	ext := path.Ext(name)
	f.Path = strings.TrimSuffix(name, ext) + "-" + f.Digest[:16] + ext
	f.Fixed = true
	if old := s.Files[f.Path]; old != nil {
		return old
	}
	s.Files[f.Path] = f
	return f
}

// NewFile describes a file.
func NewFile(name, kind string, data []byte, trigger string) *File {
	sum := sha256.Sum256(data)
	f := &File{Path: name, Type: kind, Data: data, Digest: hex.EncodeToString(sum[:]), Trigger: trigger}
	switch {
	case strings.HasPrefix(kind, "text/"), strings.HasPrefix(kind, "application/json"), kind == "image/svg+xml":
		var b bytes.Buffer
		w, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		w.Write(data)
		w.Close()
		if b.Len() < len(data) {
			f.Zipped = b.Bytes()
		}
	}
	return f
}

// Compressed returns how many bytes a browser downloads for the file.
func (f *File) Compressed() int {
	if f.Zipped != nil {
		return len(f.Zipped)
	}
	return len(f.Data)
}

func integrity(data []byte) string {
	sum := sha512.Sum384(data)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

// script is the opening module of a page.
type script struct{ URL, Digest string }

// scripts adds the modules of a page. The page names the modules that it may
// need later, so that no module holds the address of another one.
func (s *Site) scripts(name string, out *emit.Output, opens string) {
	const kind = "text/javascript; charset=utf-8"
	later := map[string][2]string{}
	for _, m := range out.Modules[1:] {
		if m.Name == "sync" && !s.Options.Native {
			continue // a page on a static host has no server to send to
		}
		f := s.fixed("assets/"+name+"-"+m.Name+".js", kind, []byte(m.Code), "first "+byHand(m.Events))
		later[m.Name] = [2]string{s.url(f), integrity(f.Data)}
	}
	f := s.fixed("assets/"+name+".js", kind, []byte(out.Modules[0].Code), opens)
	data, _ := json.Marshal(later)
	s.modules[name] = string(data)
	s.modules[name+" script"] = s.url(f)
	s.modules[name+" digest"] = integrity(f.Data)
}

// byHand keeps the events that a person starts. The others, such as the end of a
// video, only come after one of these.
func byHand(events []string) string {
	var list []string
	for _, e := range events {
		switch kind, _, _ := strings.Cut(e, " "); kind {
		case "click", "input", "change", "keydown", "submit":
			list = append(list, e)
		}
	}
	return strings.Join(list, " or ")
}

// script returns the opening module of a page, "lesson" or "home".
func (s *Site) script(name string) script {
	return script{s.modules[name+" script"], s.modules[name+" digest"]}
}

var kinds = map[string]string{".webm": "video/webm", ".mp4": "video/mp4", ".webp": "image/webp"}

// media adds the videos, their pictures and captions.
func (s *Site) media() error {
	return fs.WalkDir(content.Media, "media", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := content.Media.ReadFile(name)
		if err != nil {
			return err
		}
		ext := path.Ext(name)
		trigger := "Play"
		if ext == ".webp" {
			trigger = "a page that shows it opens"
		}
		if strings.HasSuffix(name, "-phases.webp") {
			trigger = "the 3D model opens and the browser can't draw it"
		}
		f := s.fixed(name, kinds[ext], data, trigger)
		clip := strings.TrimSuffix(path.Base(name), ext)
		s.posters[clip+ext] = s.url(f)
		return nil
	})
}

// LessonData returns what the player fetches for a course.
func (s *Site) LessonData(c course.Course) *File {
	l := course.Lesson{Course: c.ID}
	for _, ext := range []string{".webm", ".mp4"} {
		l.Sources = append(l.Sources, course.File{URL: s.posters[c.Clip.Name+ext], Type: kinds[ext]})
	}
	for _, lang := range content.Languages {
		l.Captions = append(l.Captions, course.Track{URL: s.tracks[content.Captions(c, lang.Code)], Lang: lang.Code, Label: lang.Name})
	}
	data, err := json.Marshal(l)
	if err != nil {
		panic(err) // strings and numbers can always be written
	}
	return NewFile("", "application/json", data, "Play")
}

// lessonView is what the template of a course page gets.
type lessonView struct {
	shared
	Course    course.Course
	Words     lesson.Words
	Text      Text
	Languages []struct{ Code, Name string }
	Poster    string
	Video     string // for browsers without JavaScript
	Script    script
	Config    template.JS
	Data      template.JS
}

// CoursePage returns the page of a course. stored is what the server knows
// about the person's progress.
func (s *Site) CoursePage(c course.Course, stored course.Progress) (*File, error) {
	setup := lesson.Setup{Course: c.ID, Length: c.Clip.Length, Words: words[c.Lang], Stored: stored}
	setup.Stored.Course = c.ID
	if c.Scene != "" {
		setup.Picture = s.posters[c.Scene+"-phases.webp"]
	}
	for _, l := range c.Lines {
		setup.Lines = append(setup.Lines, l.At)
	}
	if s.Options.Native {
		setup.Lesson = s.Options.Base + "api/courses/" + strconv.Itoa(c.ID)
		setup.Progress = s.Options.Base + "api/progress/" + strconv.Itoa(c.ID)
	} else {
		data := s.LessonData(c)
		setup.Lesson = s.Options.Base + lessonFile(c, data)
	}
	data, err := json.Marshal(setup)
	if err != nil {
		return nil, err
	}
	where := "course/" + strconv.Itoa(c.ID) + "/"
	v := lessonView{
		shared: s.shared, Course: c, Words: setup.Words, Text: texts[c.Lang], Languages: content.Languages,
		Poster: s.posters[c.Clip.Name+".webp"], Video: s.posters[c.Clip.Name+".mp4"], Script: s.script("lesson"),
		Config: s.config("lesson", where), Data: template.JS(data),
	}
	return s.render("lesson.html", where+"index.html", v, "the course opens")
}

// lessonFile is the name of the static lesson data of a course.
func lessonFile(c course.Course, data *File) string {
	return "data/course-" + strconv.Itoa(c.ID) + "-" + data.Digest[:16] + ".json"
}

// StaticLesson returns the lesson data of a course as a file of its own.
func (s *Site) StaticLesson(c course.Course) *File {
	f := s.LessonData(c)
	f.Path, f.Fixed = lessonFile(c, f), true
	return f
}

// config writes the element that the browser adapter reads. The key keeps two
// sites on the same host apart.
func (s *Site) config(page, where string) template.JS {
	c := struct {
		Key     string          `json:"key"`
		Modules json.RawMessage `json:"modules"`
		Trace   bool            `json:"trace,omitempty"`
	}{"goweb " + s.Options.Base + where, json.RawMessage(s.modules[page]), s.Options.Trace}
	data, err := json.Marshal(c)
	if err != nil {
		panic(err)
	}
	return template.JS(data)
}

// First is the number of courses that the home page shows without a search.
const First = 24

type homeView struct {
	shared
	Courses []homeCard
	Total   int
	Script  script
	Config  template.JS
	Data    template.JS
}

type homeCard struct {
	course.Course
	Poster string
}

// HomePage returns the home page.
func (s *Site) HomePage() (*File, error) {
	v := homeView{shared: s.shared, Total: len(s.Courses), Script: s.script("home"), Config: s.config("home", "")}
	for _, c := range s.Courses[:min(First, len(s.Courses))] {
		v.Courses = append(v.Courses, homeCard{c, s.posters[c.Clip.Name+".webp"]})
	}
	data, err := json.Marshal(home.Setup{Catalog: s.catalog, Course: s.Options.Base + "course/", Total: len(s.Courses)})
	if err != nil {
		return nil, err
	}
	v.Data = template.JS(data)
	return s.render("home.html", "index.html", v, "the site opens")
}

// MissingPage returns the page for addresses that don't exist.
func (s *Site) MissingPage() (*File, error) {
	return s.render("missing.html", "404.html", s.shared, "an address does not exist")
}

func (s *Site) render(name, to string, v any, trigger string) (*File, error) {
	var b bytes.Buffer
	if err := s.pages.ExecuteTemplate(&b, name, v); err != nil {
		return nil, err
	}
	return NewFile(to, "text/html; charset=utf-8", b.Bytes(), trigger), nil
}

// Course returns the course with a number, or nil.
func (s *Site) Course(id int) *course.Course {
	if id < 1 || id > len(s.Courses) {
		return nil
	}
	return &s.Courses[id-1]
}

// Names returns the paths of the shared files in order.
func (s *Site) Names() []string {
	var list []string
	for p := range s.Files {
		list = append(list, p)
	}
	sort.Strings(list)
	return list
}

// minifyCSS takes comments on lines of their own and indentation out.
func minifyCSS(css []byte) []byte {
	var b strings.Builder
	for line := range strings.Lines(string(css)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "/*") && strings.HasSuffix(line, "*/") {
			continue
		}
		b.WriteString(line)
		if !strings.HasSuffix(line, "{") && !strings.HasSuffix(line, ";") && !strings.HasSuffix(line, "}") && !strings.HasSuffix(line, ",") {
			b.WriteByte(' ')
		}
	}
	return []byte(b.String())
}
