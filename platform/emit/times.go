package emit

import (
	"archive/zip"
	"encoding/base64"
	"errors"
	"go/ast"
	"go/constant"
	"go/types"
	"io"
	"io/fs"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The functions without a body in library/time/time.go.
func init() {
	addPieces(map[string]string{
		"$clock": `const $clock=()=>Date.now()`,
		"$ticks": `const $ticks=()=>performance.now()`,
		// getTimezoneOffset would leave out the seconds that clocks had in old times.
		"$offsetAt": `const $offsetAt=s=>{const d=new Date(s*1e3),x=new Date(d);x.setUTCFullYear(d.getFullYear(),d.getMonth(),d.getDate());x.setUTCHours(d.getHours(),d.getMinutes(),d.getSeconds());return(x-d)/1e3}`,
		"$unpacked": `const $unpacked=s=>$list(Array.from(atob(s),c=>c.charCodeAt()))`,
		"$padded":   `const $padded=(x,w)=>(x<0?"-":"")+(""+(x<0?-x:x)).padStart(w,"0")`,
		"$decimal":  `const $decimal=(n,k)=>{const t=(""+n).padStart(k+1,"0"),i=t.length-k;return(t.slice(0,i)+"."+t.slice(i)).replace(/\.?0*$/,"")}`,
		"$fraction": `const $fraction=(n,k,p,z)=>{let t=$padded(n,9).slice(0,k-9||void 0);if(!z)t=t.replace(/0+$/,"");return t&&p+t}`,
	})
}

// layout translates t.Format(layout) if the layout stands in the code, such as "2 January 2006".
// The page only gets what this layout needs then, a third of what Format would bring.
func (f *fn) layout(x *ast.CallExpr) (js, bool) {
	sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
	if !ok || len(x.Args) != 1 {
		return js{}, false
	}
	s, callee := f.p.info.Selections[sel], f.p.info.Uses[sel.Sel]
	value := f.p.info.Types[x.Args[0]].Value
	if s == nil || s.Kind() != types.MethodVal || callee.(*types.Func).FullName() != "(time.Time).Format" || value == nil {
		return js{}, false
	}
	parts, ok := split(constant.StringVal(value))
	if !ok {
		return js{}, false
	}
	own := f.b.prog.lib["time"].types.Scope()
	lib := func(name string) string {
		of, method, found := strings.Cut(name, ".")
		o := own.Lookup(of)
		if found {
			o, _, _ = types.LookupFieldOrMethod(o.Type(), true, o.Pkg(), method)
		}
		return f.ref(f.b.function(o.(*types.Func)))
	}
	padded := func(x string, width int) string {
		if width == 0 {
			return x
		}
		return lib("padded") + "(" + x + "," + strconv.Itoa(width) + ")"
	}
	// The names of what Go's functions return, and what is asked for.
	t, asked, places := f.temp(), []string{}, map[string][]string{}
	ask := func(function string, results, i int) string {
		if places[function] == nil {
			for range results {
				places[function] = append(places[function], "")
			}
			asked = append(asked, function)
		}
		if places[function][i] == "" {
			places[function][i] = f.temp()
		}
		return places[function][i]
	}
	year, month, day := func() string { return ask("Date", 3, 0) }, func() string { return ask("Date", 3, 1) }, func() string { return ask("Date", 3, 2) }
	hour, minute, second := func() string { return ask("Clock", 3, 0) }, func() string { return ask("Clock", 3, 1) }, func() string { return ask("Clock", 3, 2) }
	offset := func() string { return ask("Zone", 2, 1) }
	of := func(function string) string { return lib("Time."+function) + "(" + t + ")" }
	ahead := func(between string, parts int) string {
		return lib("ahead") + "(" + offset() + `,"` + between + `",` + strconv.Itoa(parts) + ")"
	}
	code := []string{`""`}
	for _, p := range parts {
		if p.text != "" {
			code = append(code, quote(p.text))
			continue
		}
		var part string
		switch p.chunk {
		case "January":
			part = lib("Month.String") + "(" + month() + ")"
		case "Jan":
			part = lib("Month.String") + "(" + month() + ").slice(0,3)"
		case "1":
			part = month()
		case "01":
			part = padded(month(), 2)
		case "Monday":
			part = lib("Weekday.String") + "(" + of("Weekday") + ")"
		case "Mon":
			part = lib("Weekday.String") + "(" + of("Weekday") + ").slice(0,3)"
		case "2":
			part = day()
		case "_2":
			part = `(""+` + day() + ").padStart(2)"
		case "02":
			part = padded(day(), 2)
		case "__2":
			part = `(""+` + of("YearDay") + ").padStart(3)"
		case "002":
			part = padded(of("YearDay"), 3)
		case "15":
			part = padded(hour(), 2)
		case "3":
			part = "(" + hour() + "%12||12)"
		case "03":
			part = padded(hour()+"%12||12", 2)
		case "4":
			part = minute()
		case "04":
			part = padded(minute(), 2)
		case "5":
			part = second()
		case "05":
			part = padded(second(), 2)
		case "2006":
			part = padded(year(), 4)
		case "06":
			part = padded("Math.abs("+year()+"%100)", 2)
		case "PM":
			part = "(" + hour() + `>11?"PM":"AM")`
		case "pm":
			part = "(" + hour() + `>11?"pm":"am")`
		case "MST":
			part = "(" + ask("Zone", 2, 0) + "||" + ahead("", 2) + ")"
		case "Z07", "-07":
			part = ahead("", 1)
		case "Z0700", "-0700":
			part = ahead("", 2)
		case "Z07:00", "-07:00":
			part = ahead(":", 2)
		case "Z070000", "-070000":
			part = ahead("", 3)
		case "Z07:00:00", "-07:00:00":
			part = ahead(":", 3)
		default: // .000 or .999
			part = lib("fraction") + "(" + of("Nanosecond") + "," + strconv.Itoa(min(len(p.chunk)-1, 9)) + `,"` + p.chunk[:1] + `",` + strconv.FormatBool(p.chunk[1] == '0') + ")"
		}
		if p.chunk[0] == 'Z' {
			part = "(" + offset() + "?" + part + `:"Z")`
		}
		code = append(code, part)
	}
	if parts != nil && (parts[0].text != "" || !strings.Contains("12345", parts[0].chunk)) {
		code = code[1:] // the first part is a text, and no number
	}
	var names []string
	for _, function := range asked {
		names = append(names, "["+strings.TrimRight(strings.Join(places[function], ","), ",")+"]="+of(function))
	}
	body := strings.Join(code, "+")
	if names != nil {
		body = "{const" + strings.Join(names, ",") + ";return " + body + "}"
	}
	return call("(" + t + "=>" + body + ")(" + f.receiver(sel, s) + ")"), true
}

// A chunk is a part of a layout: text, or something that Format replaces.
type chunk struct{ text, chunk string }

// chunks are what a layout can have. Go takes the first one in this list that fits. Behind Jan
// and Mon, there must be no small letter.
var chunks = strings.Fields("January Jan Monday Mon MST 01 02 03 04 05 06 002 15 1 2006 2 _2 __2 3 4 5 PM pm " +
	"-070000 -07:00:00 -0700 -07:00 -07 Z070000 Z07:00:00 Z0700 Z07:00 Z07")

// split takes a layout apart, as nextStdChunk in Go's format.go does. It reports whether the
// installed Go sees the same parts.
func split(layout string) (parts []chunk, same bool) {
	text := 0
	add := func(from, to int) {
		if text < from {
			parts = append(parts, chunk{text: layout[text:from]})
		}
		if from < to {
			parts = append(parts, chunk{chunk: layout[from:to]})
		}
		text = to
	}
	for i := 0; i < len(layout); {
		rest := layout[i:]
		found := ""
		for _, c := range chunks {
			if small := len(rest) > 3 && 'a' <= rest[3] && rest[3] <= 'z'; strings.HasPrefix(rest, c) && !(small && (c == "Jan" || c == "Mon")) {
				found = c
				break
			}
		}
		if strings.HasPrefix(rest, "_2006") {
			found = "" // the year behind a _
		}
		if rest[0] == '.' || rest[0] == ',' {
			digits := len(rest[1:]) - len(strings.TrimLeft(rest[1:], "0123456789"))
			if n := rest[1 : 1+digits]; n != "" && (strings.Trim(n, "0") == "" || strings.Trim(n, "9") == "") {
				found = rest[:1+digits]
			}
		}
		if found != "" {
			add(i, i+len(found))
			i += len(found)
		} else {
			i++
		}
	}
	add(len(layout), len(layout))
	// The day of the year, the month and all others are different here.
	for _, t := range []time.Time{
		time.Date(2021, 2, 9, 4, 5, 6, 120345678, time.FixedZone("ABC", -(3*3600+25*60+45))),
		time.Date(-12007, 11, 28, 17, 38, 49, 0, time.UTC),
	} {
		joined := ""
		for _, p := range parts {
			if p.chunk != "" {
				p.text = t.Format(p.chunk)
			}
			joined += p.text
		}
		if joined != t.Format(layout) {
			return nil, false
		}
	}
	return parts, utf8.ValidString(layout)
}

// zone translates time.LoadLocation if the name of the time zone stands in the code. What the
// installed Go knows about it becomes part of the page, because browsers don't tell the names that
// people there have for their time, such as CET.
func (f *fn) zone(x *ast.CallExpr, callee *types.Func) (js, bool) {
	if callee.Name() != "LoadLocation" {
		return js{}, false
	}
	value := f.p.info.Types[x.Args[0]].Value
	if value == nil {
		return js{}, false
	}
	name := constant.StringVal(value)
	data, err := f.b.prog.zone(name)
	if err != nil {
		f.b.fail(x.Pos(), "reading Go's data of time zones: %v", err)
		return js{"null", precCall}, true
	}
	fun, args := "namedZone", f.quoted(name).s
	if data != nil {
		fun, args = "loadZone", args+","+quote(base64.StdEncoding.EncodeToString(data))
	}
	own := f.b.prog.lib["time"].types.Scope().Lookup(fun).(*types.Func)
	return call(f.ref(f.b.function(own)) + "(" + args + ")"), true
}

// zone returns what the installed Go knows about a time zone, or nil if it doesn't know this
// name, or needs no data for it.
func (prog *Program) zone(name string) ([]byte, error) {
	if name == "" || name == "UTC" || name == "Local" || strings.HasSuffix(name, "/") {
		return nil, nil
	}
	zones, err := zip.OpenReader(prog.zones)
	if err != nil {
		return nil, err
	}
	defer zones.Close()
	file, err := zones.Open(name)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	defer file.Close()
	if s, err := file.Stat(); err == nil && s.IsDir() {
		return nil, nil
	}
	return io.ReadAll(file)
}
