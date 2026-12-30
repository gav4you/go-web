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
	"slices"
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
		"$unpacked": `const $unpacked=s=>$list([...atob(s)].map(c=>c.charCodeAt()))`,
		"$padded":   `const $padded=(x,w)=>(x<0?"-":"")+(""+(x<0?-x:x)).padStart(w,"0")`,
		"$decimal":  `const $decimal=(n,k)=>{const t=(""+n).padStart(k+1,"0"),i=t.length-k;return(t.slice(0,i)+"."+t.slice(i)).replace(/\.?0*$/,"")}`,
		"$hexed":    `const $hexed=s=>'"'+s.replace(/["\\]|[^ -\x7f]/gu,c=>c=='"'||c=="\\"?"\\"+c:$bytes(c).map(x=>"\\x"+(x+256).toString(16).slice(1)).join(""))+'"'`,
		"$fraction": `const $fraction=(n,k,p,z)=>{let t=$padded(n,9).slice(0,k-9||void 0);if(!z)t=t.replace(/0+$/,"");return t&&p+t}`,
		// For reading, with a part of the layout in c. r.rest is what is left of the text.
		"$take":       `const $take=(r,p)=>{const[t]=r.rest.match(p)||[""];r.rest=r.rest.slice(t.length);return t}`,
		"$figure":     `const $figure=t=>+t+0`,
		"$billionths": `const $billionths=t=>+t.slice(1,10).padEnd(9,0)+0`,
		"$readText":   `const $readText=(r,c)=>{let s=r.rest;for(const x of c.replace(/ +/g," ")){if(x==" "?s&&s[0]!=x:s[0]!=x){r.bad=true;r.before=s;return}s=x==" "?s.replace(/^ +/,""):s.slice(1)}r.rest=s}`,
		"$named":      `const $named=(r,l,n)=>{const i=$items(l).findIndex(x=>r.rest.slice(0,(x=x.slice(0,n)).length).toLowerCase()==x.toLowerCase());i<0?r.bad=true:r.rest=r.rest.slice(Math.min(n,l.a[l.o+i].length));return i}`,
		"$offset":     `const $offset=(r,p,o)=>{let s=r.rest,b;if(/^[^]{0,8}[^\0-\x7f]/.test(s)){b=$bytes(s);s=String.fromCharCode(...b.slice(0,9).map(c=>c<128?c:c+56320))}const m=s.match(p);if(!m)return r.bad=true,0;const[t,g,...l]=m;let n=0;r.rest=b?$decode(b.slice(t.length),o):s.slice(t.length);r.bad=g!="+"&&g!="-";for(let i=0;i<l.length;i++){const x=l[i];if(/\D/.test(x)){r.bad=true;break}if(x>(i?60:24))r.wrong="time zone offset "+["hour","minute","second"][i]+" out of range";n+=x*60**(2-i)}return g=="-"?0-n:n}`,
		"$cutOffset":  `const $cutOffset=(r,p)=>$offset(r,p,$stray)`,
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

// readers are the functions in library/time/time.go that read the parts of a layout.
var readers = map[string]string{
	"January": "readMonthName", "Jan": "readShortMonth", "1": "readMonth", "01": "readMonth",
	"Monday": "readDayName", "Mon": "readShortDay", "2": "readDay", "_2": "readBlankDay", "02": "readDay",
	"__2": "readBlankDays", "002": "readDays", "2006": "readYear", "06": "readShortYear",
	"15": "readHour", "3": "readHour12", "03": "readHour12", "4": "readMinute", "04": "readMinute",
	"5": "readFullSecond", "05": "readFullSecond", "PM": "readHalf", "pm": "readSmallHalf", "MST": "readZone",
	"07": "readZoneHours", "0700": "readZoneMinutes", "07:00": "readZoneColon", "070000": "readZoneSeconds", "07:00:00": "readZoneColons",
}

// parse translates time.Parse and time.ParseInLocation if the layout stands in the code. Go's
// parser for all layouts is three times as long as what one of them needs.
func (f *fn) parse(x *ast.CallExpr, callee *types.Func) (js, bool) {
	fun := map[string]string{"Parse": "parsed", "ParseInLocation": "parsedIn"}[callee.Name()]
	if fun == "" || callee.Signature().Recv() != nil || f.handsOn(x) {
		return js{}, false
	}
	value := f.p.info.Types[x.Args[0]].Value
	if value == nil {
		return js{}, false
	}
	parts, ok := f.b.reading(constant.StringVal(value))
	if !ok {
		return js{}, false
	}
	own := f.b.prog.lib["time"].types.Scope().Lookup(fun).(*types.Func)
	sig := f.typeOf(x.Fun).Underlying().(*types.Signature)
	return call(f.ref(f.b.function(own)) + "(" + f.args(x, sig) + "," + f.ref(parts) + ")"), true
}

// reading makes the list of functions that read a layout.
func (b *builder) reading(layout string) (*decl, bool) {
	key := "layout " + layout
	if d := b.byKey[key]; d != nil {
		return d, true
	}
	parts, ok := split(layout)
	if !ok {
		return nil, false
	}
	var list [][2]string
	half, days := false, false
	for i, p := range parts {
		reader := readers[strings.TrimLeft(p.chunk, "Z-")]
		switch {
		case p.text != "":
			// A letter of several bytes can be wrong from its second byte on, and then Go's error
			// begins there. That needs Go's own parser.
			if strings.IndexFunc(p.text, func(r rune) bool { return r >= utf8.RuneSelf }) >= 0 {
				return nil, false
			}
			p.chunk, reader = p.text, "readText"
		case p.chunk[0] == '.' || p.chunk[0] == ',':
			if len(p.chunk) > 10 {
				return nil, false
			}
			reader = "readFraction"
			if p.chunk[1] == '0' {
				reader = "readZeros"
			}
		case reader == "readFullSecond":
			rest := parts[i+1:]
			if n := slices.IndexFunc(rest, func(p chunk) bool { return p.chunk != "" }); n >= 0 && strings.Contains(".,", rest[n].chunk[:1]) {
				reader = "readSecond"
			}
		}
		list = append(list, [2]string{p.chunk, reader})
		half = half || strings.HasSuffix(reader, "Half")
		days = days || strings.HasSuffix(reader, "Days")
	}
	if half {
		list = append(list, [2]string{"", "useHalf"})
	}
	if days {
		list = append(list, [2]string{"", "useDays"})
	}
	d := b.add(helperDecl, "time$layout")
	b.byKey[key] = d
	own := b.prog.lib["time"].types.Scope()
	var code []string
	for _, p := range list {
		code = append(code, "{chunk:"+quote(p[0])+",read:"+b.ref(d, b.function(own.Lookup(p[1]).(*types.Func)))+"}")
	}
	d.code = "const " + b.ref(d, d) + "=" + b.use(d, "$list") + "([" + strings.Join(code, ",") + "])"
	return d, true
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
