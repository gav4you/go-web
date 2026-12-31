//go:build goweb

// Package time gets the time and the visitor's time zone from the browser. Its timers are in
// sleep.go. Everything else is Go's own code.
package time

import (
	"errors"
	"internal/stringslite"
)

// clock gives the milliseconds since the start of 1970, and ticks those since the page began to
// load, on a clock that nobody sets.
func clock() float64
func ticks() float64

func runtimeNow() (sec int64, nsec int32, mono int64) {
	ms := int64(clock())
	return ms / 1000, int32(ms % 1000 * 1e6), runtimeNano()
}

func runtimeNano() int64 { return int64(ticks() * 1e6) }

func runtimeIsBubbled() bool { return false }

// localLoc is the visitor's time zone. There is nothing that get has to find out about it first.
var localLoc = Location{name: "Local"}

func initLocal() {}

func (l *Location) get() *Location {
	if l == nil {
		return &utcLoc
	}
	return l
}

// FixedZone gives the same *Location each time for a zone without a name and a whole hour, as
// Go's does. Go makes all of them at once, and has a lock for that.
func FixedZone(name string, offset int) *Location {
	hour := offset / 3600
	if name != "" || hour < -12 || hour > 14 || hour*3600 != offset {
		return fixedZone(name, offset)
	}
	if unnamedFixedZones == nil {
		unnamedFixedZones = make([]*Location, 27)
	}
	zone := &unnamedFixedZones[hour+12]
	if *zone == nil {
		*zone = fixedZone("", offset)
	}
	return *zone
}

// offsetAt says how many seconds the visitor's clock is ahead of UTC at a time that a browser
// has a date for.
func offsetAt(sec int64) int

// localOffset does so for all times. The calendar repeats every 400 years, also the days of the
// week, and so do the rules for changing clocks.
func localOffset(sec int64) int {
	const (
		most  = 8e12 // the last year of a browser is 275760
		again = (400*365 + 97) * secondsPerDay
	)
	if sec > most {
		sec = sec%again + again
	}
	return offsetAt(max(sec, -most))
}

// lookupData looks into the data of a time zone. It is nil until the page has such data, and most
// pages never have any.
var lookupData func(l *Location, sec int64) (name string, offset int, start, end int64, isDST bool)

// LoadLocationFromTZData brings the code that reads such data at each time into the page.
func LoadLocationFromTZData(name string, data []byte) (*Location, error) {
	lookupData = (*Location).lookupOfGo
	return LoadLocationFromTZDataOfGo(name, data)
}

// lookup asks the browser about the visitor's time zone. It doesn't say what people there call
// it, so it gets a name such as UTC+1, as in Go's own programs for browsers. How long the clock
// stays like this only matters to ZoneBounds, see there. Date asks once more if the end is here.
func (l *Location) lookup(sec int64) (name string, offset int, start, end int64, isDST bool) {
	l = l.get()
	switch {
	case l == &localLoc:
	case len(l.zone) == 0:
		return "UTC", 0, alpha, omega, false
	case lookupData == nil: // from FixedZone
		return l.zone[0].name, l.zone[0].offset, alpha, omega, false
	default:
		return lookupData(l, sec)
	}
	offset = localOffset(sec)
	name = "UTC+"
	minutes := offset / 60
	if minutes < 0 {
		name = "UTC-"
		minutes = -minutes
	}
	name += padded(minutes/60, 0)
	if minutes %= 60; minutes > 0 {
		name += ":" + padded(minutes, 2)
	}
	return name, offset, sec, sec, false
}

// IsDST takes a clock for one with daylight saving time if it is ahead of what it is in the winters
// before and after. That can be the first days of January or of July.
func (t Time) IsDST() bool {
	if t.loc.get() != &localLoc {
		return t.IsDSTOfGo()
	}
	const half = 31556952 / 2 // of a year, on average
	sec := t.unixSec()
	at := sec - sec%half
	if at > sec {
		at -= half
	}
	between := func(a, b int64) bool { return localOffset(sec) > max(localOffset(a), localOffset(b)) }
	return between(at, at+2*half) || between(at-half, at+half)
}

// ZoneBounds looks for the last time before t at which the visitor's clock was changed, and for the
// next one, two days at a time. Nowhere has a clock been changed and changed back in so few days.
func (t Time) ZoneBounds() (start, end Time) {
	if t.loc.get() != &localLoc {
		return t.ZoneBoundsOfGo()
	}
	const (
		step  = 2 * secondsPerDay
		first = -5364662400 // the year 1800, before there were time zones
		last  = 4102444800  // the year 2100
	)
	sec := t.unixSec()
	offset := localOffset(sec)
	for at := sec; at > first; at -= step {
		if localOffset(at-step) != offset {
			start = unixTime(change(at-step, at), 0)
			break
		}
	}
	for at := max(sec, first); at < max(sec, last)+400*secondsPerDay; at += step {
		if localOffset(at+step) != offset {
			end = unixTime(change(at, at+step), 0)
			break
		}
	}
	return start, end
}

// change finds the first second with another offset than from has.
func change(from, to int64) int64 {
	offset := localOffset(from)
	for to-from > 1 {
		if middle := from + (to-from)/2; localOffset(middle) == offset {
			from = middle
		} else {
			to = middle
		}
	}
	return to
}

// padded writes a number with at least width digits.
func padded(x, width int) string

// appendInt is written with it, because Go's own one asks how much room b has.
func appendInt(b []byte, x int, width int) []byte { return append(b, padded(x, width)...) }

// decimal writes n with so many places behind the point, but without zeros at the end.
func decimal(n uint64, places int) string

// Go writes these names and lengths of time into lists of bytes.

func (m Month) String() string {
	if January <= m && m <= December {
		return longMonthNames[m-1]
	}
	return "%!Month(" + decimal(uint64(m), 0) + ")"
}

func (d Weekday) String() string {
	if Sunday <= d && d <= Saturday {
		return longDayNames[d]
	}
	return "%!Weekday(" + decimal(uint64(d), 0) + ")"
}

func (d Duration) String() string {
	sign, n := "", uint64(d)
	if d < 0 {
		sign, n = "-", -n
	}
	switch {
	case n == 0:
		return "0s"
	case n < uint64(Microsecond):
		return sign + decimal(n, 0) + "ns"
	case n < uint64(Millisecond):
		return sign + decimal(n, 3) + "µs"
	case n < uint64(Second):
		return sign + decimal(n, 6) + "ms"
	}
	text := decimal(n%uint64(Minute), 9) + "s"
	if n /= uint64(Minute); n > 0 {
		text = decimal(n%60, 0) + "m" + text
	}
	if n /= 60; n > 0 {
		text = decimal(n, 0) + "h" + text
	}
	return sign + text
}

// These write parts of a layout that stands in the code of a page, see layout in times.go.

// ahead says how far a clock is ahead of UTC, in hours, and also in minutes and seconds if parts
// is 2 or 3.
func ahead(offset int, between string, parts int) string {
	sign, minutes := "+", offset/60
	if minutes < 0 {
		sign, minutes, offset = "-", -minutes, -offset
	}
	text := sign + padded(minutes/60, 2)
	if parts > 1 {
		text += between + padded(minutes%60, 2)
	}
	if parts > 2 {
		text += between + padded(offset%60, 2)
	}
	return text
}

// fraction writes the billionths of a second with up to 9 digits, and point before them. Without
// zeros, it leaves those at the end out, and maybe all of it. A time that was read from wrong bytes
// can have more than a billion of them, and Go writes one more digit then.
func fraction(n, digits int, point string, zeros bool) string

// loadZone is LoadLocation for a name that stands in the code of a page. goweb build adds what Go
// knows about this time zone, see zone in times.go.
func loadZone(name, data string) (*Location, error) {
	return LoadLocationFromTZData(name, unpacked(data))
}

// unpacked reads base64.
func unpacked(data string) []byte

// namedZone is LoadLocation for all other names.
func namedZone(name string) (*Location, error) {
	switch {
	case name == "" || name == "UTC":
		return UTC, nil
	case name == "Local":
		return Local, nil
	case containsDotDot(name) || name[0] == '/' || name[0] == '\\':
		return nil, errLocation
	}
	return nil, errors.New("unknown time zone " + name)
}

// These read a time by a layout that stands in the code of a page, as parse in Go's format.go
// does. There is a function for each part that a layout can have, and a page gets only those that
// its layouts need, see parse in times.go. Dates in JSON go the same way.

// A reading is what has been read so far. If a part doesn't fit, bad is set. If it is out of
// range, wrong says so, and that counts more.
type reading struct {
	rest, before         string // what is left, and what was left before this part
	bad                  bool
	wrong                string
	year, month, day     int // day is -1 and month 0 if nobody said anything
	hour, min, sec, nsec int
	days                 int    // of the year
	half                 string // AM or PM
	utc                  bool
	offset               int
	zone                 string
	zoned                func(r *reading, t Time, local *Location) Time // makes a time in UTC one with offset or zone
}

type part struct {
	chunk string // of the layout
	read  func(r *reading, chunk string)
}

func readTime(layout, value string, zone, local *Location, parts []part) (Time, error) {
	r := &reading{rest: value, day: -1}
	wrong := func(chunk, rest, message string) (Time, error) {
		return Time{}, newParseError(layout, value, chunk, rest, message)
	}
	for _, p := range parts {
		r.before = r.rest
		p.read(r, p.chunk)
		if r.wrong != "" {
			return wrong(p.chunk, r.rest, ": "+r.wrong)
		}
		if r.bad {
			return wrong(p.chunk, r.before, "")
		}
	}
	if r.rest != "" {
		return wrong("", r.rest, ": extra text: "+quote(r.rest))
	}
	month, day := Month(max(r.month, 1)), r.day
	if day < 0 {
		day = 1
	}
	if day < 1 || day > daysIn(month, r.year) {
		return wrong("", "", ": day out of range")
	}
	if r.utc || r.zoned != nil {
		zone = UTC
	}
	t := Date(r.year, month, day, r.hour, r.min, r.sec, r.nsec, zone)
	if r.zoned != nil && !r.utc {
		t = r.zoned(r, t, local)
	}
	return t, nil
}

// parsed and parsedIn stand for Parse and ParseInLocation.
func parsed(layout, value string, parts []part) (Time, error) {
	return readTime(layout, value, UTC, Local, parts)
}

func parsedIn(layout, value string, loc *Location, parts []part) (Time, error) {
	return readTime(layout, value, loc, loc, parts)
}

// The methods UnmarshalText and UnmarshalJSON use this one.
func parseStrictRFC3339(b []byte) (Time, error) { return readRFC3339(string(b)) }

func readRFC3339(text string) (Time, error) {
	return parsed(RFC3339, text, []part{
		{"2006", readYear}, {"-", readText}, {"01", readMonth}, {"-", readText}, {"02", readDay}, {"T", readText},
		{"15", readHour}, {":", readText}, {"04", readMinute}, {":", readText}, {"05", readFullSecond}, {"Z07:00", readZoneColon},
	})
}

// strict writes a time for JSON.
func strict(t Time) ([]byte, error) { return t.appendStrictRFC3339(nil) }

// quote is for errors. It writes bytes that aren't in ASCII as numbers.
func quote(s string) string { return hexed(s) }

func hexed(s string) string

// take finds a regular expression at the beginning of the rest, and takes that out of there.
func take(r *reading, pattern string) string

// figure returns the number that a text stands for. It can have a sign, or be empty.
func figure(text string) int

// readText passes over a text of the layout. Any number of blanks is as good as any other.
func readText(r *reading, chunk string)

// figures reads a number with one or two digits, or with exactly two if the layout has a 0.
func (r *reading) figures(chunk, name string, least, most int) int {
	pattern := `^\d\d?`
	if stringslite.HasPrefix(chunk, "0") {
		pattern = `^\d\d`
	}
	text := take(r, pattern)
	n := figure(text)
	if text == "" {
		r.bad = true
	} else if n < least || most < n {
		r.wrong = name + " out of range"
	}
	return n
}

func readYear(r *reading, chunk string) {
	text := take(r, `^\d{4}`)
	r.year, r.bad = figure(text), text == ""
}

func readShortYear(r *reading, chunk string) {
	text := take(r, `^[-+\d]\d`) // Go takes a sign for part of the number
	r.year, r.bad = 2000+figure(text), text == ""
	if r.year >= 2069 {
		r.year -= 100
	}
}

func readMonth(r *reading, chunk string)  { r.month = r.figures(chunk, "month", 1, 12) }
func readDay(r *reading, chunk string)    { r.day = r.figures(chunk, "", 0, 99) }
func readHour(r *reading, chunk string)   { r.hour = r.figures("", "hour", 0, 23) }
func readHour12(r *reading, chunk string) { r.hour = r.figures(chunk, "hour", 0, 12) }
func readMinute(r *reading, chunk string) { r.min = r.figures(chunk, "minute", 0, 59) }
func readSecond(r *reading, chunk string) { r.sec = r.figures(chunk, "second", 0, 59) }

func readBlankDay(r *reading, chunk string) {
	take(r, "^ ")
	readDay(r, chunk)
}

// readFullSecond is for a layout that says nothing about a fraction. Then there can be one.
func readFullSecond(r *reading, chunk string) {
	readSecond(r, chunk)
	if !r.bad && r.wrong == "" {
		readFraction(r, chunk)
	}
}

// readFraction leaves alone what another part of the layout has read, if there is nothing here.
func readFraction(r *reading, chunk string) {
	if text := take(r, `^[.,]\d+`); text != "" {
		r.nsec = billionths(text)
	}
}

// readZeros reads as many digits as the layout has zeros. The first can be a sign for Go.
func readZeros(r *reading, chunk string) {
	text := take(r, `^[.,][-+\d]\d{`+padded(len(chunk)-2, 0)+"}")
	r.nsec, r.bad = billionths(text), text == ""
	if r.nsec < 0 {
		r.wrong = "fractional second out of range"
	}
}

// billionths returns the number behind the point.
func billionths(text string) int

// named looks for one of the names at the beginning of the rest, or for the first letters of one.
func named(r *reading, names []string, letters int) int

func readMonthName(r *reading, chunk string)  { r.month = named(r, longMonthNames, 9) + 1 }
func readShortMonth(r *reading, chunk string) { r.month = named(r, longMonthNames, 3) + 1 }
func readDayName(r *reading, chunk string)    { named(r, longDayNames, 9) }
func readShortDay(r *reading, chunk string)   { named(r, longDayNames, 3) }

func readHalf(r *reading, chunk string) {
	r.half = take(r, "^[AP]M")
	r.bad = r.half == ""
}

func readSmallHalf(r *reading, chunk string) {
	r.half = take(r, "^[ap]m")
	r.bad = r.half == ""
}

// useHalf comes after everything else, because the hour can stand behind it.
func useHalf(r *reading, chunk string) {
	if (r.half == "PM" || r.half == "pm") && r.hour < 12 {
		r.hour += 12
	} else if (r.half == "AM" || r.half == "am") && r.hour == 12 {
		r.hour = 0
	}
}

func readDays(r *reading, chunk string)      { r.daysLike(`^\d{3}`) }
func readBlankDays(r *reading, chunk string) { r.daysLike(`^ ? ?\d\d?\d?`) }

func (r *reading) daysLike(pattern string) {
	text := take(r, pattern)
	r.days, r.bad = figure(text), text == ""
}

// useDays comes after everything else, too. If there is a month or a day as well, that has to be
// the same.
func useDays(r *reading, chunk string) {
	if r.rest != "" {
		return // and Go says that first
	}
	days, month, day := r.days, 0, 0
	if isLeap(r.year) {
		if days == 31+29 {
			month, day = 2, 29
		} else if days > 31+29 {
			days--
		}
	}
	if days < 1 || days > 365 {
		r.wrong = "day-of-year out of range"
		return
	}
	if month == 0 {
		month = (days-1)/31 + 1
		if daysBefore(Month(month+1)) < days {
			month++
		}
		day = days - daysBefore(Month(month))
	}
	if r.month > 0 && r.month != month {
		r.wrong = "day-of-year does not match month"
	} else if r.day >= 0 && r.day != day {
		r.wrong = "day-of-year does not match day"
	}
	r.month, r.day = month, day
}

// How far a clock is ahead of UTC. If something else than digits stands in the place of the
// minutes or seconds, Go still looks at the hours first. Each [^] is one byte of the text.
const (
	hours = `^([^])(\d\d)`
	more  = `([^]{2})`
)

func readZoneHours(r *reading, chunk string)   { r.ahead(chunk, hours) }
func readZoneMinutes(r *reading, chunk string) { r.ahead(chunk, hours+more) }
func readZoneColon(r *reading, chunk string)   { r.ahead(chunk, hours+":"+more) }
func readZoneSeconds(r *reading, chunk string) { r.ahead(chunk, hours+more+more) }
func readZoneColons(r *reading, chunk string)  { r.ahead(chunk, hours+":"+more+":"+more) }

func (r *reading) ahead(chunk, pattern string) {
	if stringslite.HasPrefix(chunk, "Z") && take(r, "^Z") != "" {
		r.utc = true
		return
	}
	if shown() {
		r.offset = cutOffset(r, pattern)
	} else {
		r.offset = offset(r, pattern)
	}
	if r.offset != -1 { // which is what Go has as long as there is no offset
		r.zoned = atOffset
	}
}

// offset reads the sign, the hours and maybe more, and returns the seconds. It ends behind a
// number of bytes, which can be in the middle of a character when the text is wrong. Then
// cutOffset leaves the other bytes of it, and offset only has whole characters.
func offset(r *reading, pattern string) int
func cutOffset(r *reading, pattern string) int

// shown reports whether the page can see what was left of a text, in the field ValueElem.
func shown() bool

func atOffset(r *reading, t Time, local *Location) Time {
	t.addSec(-int64(r.offset))
	if name, offset, _, _, _ := local.lookup(t.unixSec()); offset == r.offset && (r.zone == "" || name == r.zone) {
		t.setLoc(local)
	} else {
		t.setLoc(FixedZone(r.zone, r.offset))
	}
	return t
}

// readZone reads a name such as CET, which Go takes for one if it has three to five capital
// letters, and some exceptions.
func readZone(r *reading, chunk string) {
	if take(r, "^UTC") != "" {
		r.utc = true
		return
	}
	const few = `[-+]0*(?:1?\d|2[0-3])(?!\d)`
	r.zone = take(r, `^(?:ChST|MeST|GMT(?:`+few+`)?|(?=...)`+few+`|(?:[A-Z]{3}T?|WITA|[A-Z]{4}T)(?![A-Z]))`)
	r.bad = r.zone == ""
	if r.zoned == nil {
		r.zoned = atZone
	}
}

func atZone(r *reading, t Time, local *Location) Time {
	offset, ok := local.lookupName(r.zone, t.unixSec())
	if ok {
		t.addSec(-int64(offset))
		t.setLoc(local)
		return t
	}
	if hours, ok := stringslite.CutPrefix(r.zone, "GMT"); ok {
		offset = figure(hours) * 3600
	}
	t.setLoc(FixedZone(r.zone, offset))
	return t
}
