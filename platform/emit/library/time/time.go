//go:build goweb

// Package time gets the time and the visitor's time zone from the browser. Everything else is
// Go's own code, without timers: nothing in page code can wait.
package time

import "errors"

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
