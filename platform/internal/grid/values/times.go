package values

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// zones are time zones that change their clocks in different ways. Nothing here asks the time zone
// of the computer, because a browser has another one.
var zones = sync.OnceValue(func() []*time.Location {
	list := []*time.Location{time.UTC, time.UTC, time.FixedZone("", 0), time.FixedZone("ABC", -3600), time.FixedZone("A long name", 5*3600+1830), time.FixedZone("+03", 200000)}
	add := func(l *time.Location, err error) {
		if err != nil {
			panic(err)
		}
		list = append(list, l)
	}
	add(time.LoadLocation("Europe/Berlin"))
	add(time.LoadLocation("America/New_York"))
	add(time.LoadLocation("America/St_Johns"))
	add(time.LoadLocation("Australia/Lord_Howe")) // by half an hour
	add(time.LoadLocation("Antarctica/Troll"))    // by two hours
	add(time.LoadLocation("Africa/Casablanca"))   // in the month of Ramadan
	add(time.LoadLocation("Pacific/Apia"))        // left out a day
	add(time.LoadLocation("Asia/Kolkata"))
	add(time.LoadLocation("Asia/Gaza"))
	add(time.LoadLocation("America/Nuuk"))
	add(time.LoadLocation("Europe/Dublin")) // the winter is the other time
	add(time.LoadLocation("Etc/GMT+12"))
	return list
})

// Layouts has the ones of package time.
var Layouts = []string{time.Layout, time.ANSIC, time.UnixDate, time.RubyDate, time.RFC822, time.RFC822Z, time.RFC850, time.RFC1123, time.RFC1123Z, time.RFC3339, time.RFC3339Nano, time.Kitchen, time.Stamp, time.StampMilli, time.StampMicro, time.StampNano, time.DateTime, time.DateOnly, time.TimeOnly}

// LayoutParts are what a layout is made of, and some things that look like it.
var LayoutParts = strings.Split("January|Jan|1|01|Monday|Mon|2|_2|02|__2|002|15|3|03|4|04|5|05|2006|06|PM|pm|MST|Z0700|Z070000|Z07|Z07:00|Z07:00:00|-0700|-070000|-07|-07:00|-07:00:00|.0|.000|.999|,000000|,9|.00000000000|.990|9|Janu|Mo|_|_20|Z|P|é|\xff|20066|0|jan", "|")

var between = []string{"", "", " ", " ", "-", "/", ":", ", ", ".", "T", "x", "  "}

// LayoutOf puts a layout together.
func LayoutOf(roll func(int) int) string {
	layout := ""
	for range roll(7) + 1 {
		layout += LayoutParts[roll(len(LayoutParts))] + between[roll(len(between))]
	}
	return layout
}

// Moment makes a time.
func Moment(roll func(int) int) time.Time {
	l := zones()
	zone := l[roll(len(l))]
	some := func(most int64) int64 {
		return (int64(roll(1<<28))<<35 ^ int64(roll(1<<28))<<20 ^ int64(roll(1<<28))) % most
	}
	switch roll(12) {
	case 0:
		return time.Time{}.Add(time.Duration(some(1 << 62))).In(zone)
	case 1:
		return time.Unix(some(1<<62)-some(1<<62), some(1<<62)-some(1<<62)).In(zone)
	case 2, 3: // about a change of the clocks
		start, end := time.Unix(some(5e9)-15e8, 0).In(zone).ZoneBounds()
		if roll(2) == 0 {
			start = end
		}
		return start.Add(time.Duration(roll(9)-4) * 1800 * time.Second).Add(time.Duration(roll(3) - 1)).In(zone)
	case 4, 5: // the parts are too large or too small
		return time.Date(roll(400)+1800, time.Month(roll(40)-10), roll(100)-40, roll(80)-30, roll(200)-70, roll(200)-70, int(some(4e9)-2e9), zone)
	case 6:
		return time.Date(int(some(2e5)-1e5), time.Month(roll(12)+1), roll(31)+1, 0, 0, 0, 0, zone)
	case 7:
		return time.UnixMilli(some(1<<55) - some(1<<55)).In(zone)
	case 8:
		return time.UnixMicro(some(1<<62) - some(1<<62)).In(zone)
	}
	return time.Date(roll(200)+1900, time.Month(roll(12)+1), roll(31)+1, roll(24), roll(60), roll(60), roll(1000)*[]int{0, 1, 1e3, 1e6}[roll(4)], zone)
}

// span makes a duration.
func span(roll func(int) int) time.Duration {
	units := []time.Duration{1, time.Nanosecond, time.Microsecond, time.Millisecond, time.Second, time.Minute, time.Hour, 24 * time.Hour, 1 << 62}
	d := time.Duration(roll(2000)-1000)*units[roll(len(units))] + time.Duration(roll(3)-1)*time.Duration(roll(1<<28))
	if roll(20) == 0 {
		d = []time.Duration{0, 1<<63 - 1, -1 << 63, -1<<63 + 1}[roll(4)]
	}
	return d
}

// knows notes everything that a time knows.
func knows(s *State, t time.Time) {
	y, m, d := t.Date()
	s.Show(y, int(m), d, t.Year(), t.Month().String(), t.Day(), t.Weekday().String(), t.YearDay())
	h, min, sec := t.Clock()
	s.Show(h, min, sec, t.Hour(), t.Minute(), t.Second(), t.Nanosecond())
	s.Show(t.Unix(), t.UnixMilli(), t.UnixMicro(), t.UnixNano(), t.IsZero(), t.IsDST())
	s.Show(t.ISOWeek())
	s.Show(t.Zone())
	start, end := t.ZoneBounds()
	s.Show(t.String(), t.GoString(), t.Location().String(), start.String(), end.String(), start.IsZero(), end.IsZero())
}

// Moments makes times and asks them.
func Moments(s *State, roll func(int) int) {
	t, u, d := Moment(roll), Moment(roll), span(roll)
	knows(s, t)
	s.Show(t.Equal(u), t.Before(u), t.After(u), t.Compare(u), t == u, int64(t.Sub(u)), t.Sub(u).String())
	if roll(2) == 0 {
		u = t.Add(d).In(u.Location())
		s.Show(u.String(), t.Equal(u), t == u, int64(u.Sub(t)), t.Compare(u))
	}
	s.T(t.AddDate(roll(30)-15, roll(60)-30, roll(900)-450).String())
	s.Show(t.Round(d).String(), t.Truncate(d).String(), t.UTC().String(), t.Local().Unix())
	for range 4 {
		s.T(t.Format(Layouts[roll(len(Layouts))]))
	}
	s.T(string(t.AppendFormat([]byte("on "), time.RFC3339Nano)))

	// The same time as bytes and as a text.
	var v time.Time
	read := func(err error) { s.Show(err, v.Equal(t), v.UTC().String()) }
	list, err := t.MarshalBinary()
	s.Show(string(list), err)
	if err == nil {
		read(v.UnmarshalBinary(list))
		_, offset := v.Zone()
		s.I(offset)
		list[roll(len(list))]++
		read(v.UnmarshalBinary(list[:len(list)-roll(3)/2]))
	}
	list, err = t.AppendBinary(nil)
	s.Show(len(list), err)
	list, err = t.GobEncode()
	s.Show(len(list), err)
	read(v.GobDecode(list))
	list, err = t.MarshalText()
	s.Show(string(list), err)
	read(v.UnmarshalText(list))
	list, err = t.AppendText([]byte("a"))
	s.Show(string(list), err)
	list, err = t.MarshalJSON()
	s.Show(string(list), err)
	read(v.UnmarshalJSON(list))
	read(v.UnmarshalJSON([]byte([]string{"null", `"`, "5", `"2026-12-30"`, `"2026-12-30T10:00:00+25:00"`, `"2026-12-30T10:00:00,5Z"`, `"2026-12-30T1:00:00Z"`}[roll(7)])))
}

// Written formats a time in some layout and reads it again, also with a mistake.
func Written(s *State, roll func(int) int) {
	layout := Layouts[roll(len(Layouts))]
	if roll(4) > 0 {
		layout = LayoutOf(roll)
	}
	l := zones()
	t, zone := Moment(roll), l[roll(len(l))]
	text := t.Format(layout)
	s.Show(layout, text)
	read := func(layout, text string) {
		t, err := time.ParseInLocation(layout, text, zone)
		s.Show(t.String(), t.UnixNano(), err)
		var bad *time.ParseError
		if errors.As(err, &bad) {
			s.Show(bad.Layout, bad.Value, bad.LayoutElem, bad.ValueElem, bad.Message)
		}
		if t, err = time.Parse(layout, text); t.Location() != time.Local {
			s.Show(t.String(), err)
		}
	}
	read(layout, text)
	for range 3 {
		read(layout, spoiled(text, roll))
	}
	read(layout, layout)
}

// spoiled returns a text with a small mistake.
func spoiled(text string, roll func(int) int) string {
	at := roll(len(text) + 1)
	rest := text[at:]
	switch {
	case roll(12) == 0:
		return text[:at]
	case roll(12) == 0:
		return strings.ToUpper(text)
	case rest != "" && roll(3) > 0:
		rest = rest[1:]
	}
	return text[:at] + []string{"", "0", "1", "3", "9", " ", ":", ".", ",", "-", "+", "Z", "a", "M", "é", "GMT+3", "\xff"}[roll(17)] + rest
}

// ReadAgain writes a time in a layout and reads it again, also with mistakes. The function
// parse has the same layout in its code, and a page has only what this one needs.
func ReadAgain(s *State, roll func(int) int, layout string, parse func(text string) (time.Time, error)) {
	text := Moment(roll).Format(layout)
	for range 3 {
		t, err := parse(text)
		if t.Location() == time.Local {
			t = t.UTC()
		}
		s.Show(text, t.String(), t.UnixNano(), err)
		if bad, ok := err.(*time.ParseError); ok {
			s.Show(bad.Layout, bad.Value, bad.LayoutElem, bad.ValueElem, bad.Message)
		}
		text = spoiled(text, roll)
	}
}

// Spans makes durations, writes them and reads them.
func Spans(s *State, roll func(int) int) {
	d, m := span(roll), span(roll)
	s.Show(d.String(), int64(d), d.Hours(), d.Minutes(), d.Seconds(), d.Milliseconds(), d.Microseconds(), d.Nanoseconds())
	s.Show(int64(d.Round(m)), int64(d.Truncate(m)), int64(d.Abs()))
	s.Show(time.ParseDuration(d.String()))
	numbers := []string{"0", "1", "12", "1.5", ".5", "1.", ".", "", "3.000000001", "0.0000000000000001", "9223372036854775807", "9223372036854775808", "99999999999999999999", "2562047", "1.99999999999999999999999"}
	units := []string{"ns", "us", "µs", "μs", "ms", "s", "m", "h", "h", "s", "", "d", " s", "\xff", "é"}
	text := []string{"", "", "", "-", "+", "--", " "}[roll(7)]
	for range roll(4) + 1 {
		text += numbers[roll(len(numbers))] + units[roll(len(units))]
	}
	got, err := time.ParseDuration(text)
	s.Show(text, int64(got), got.String(), err)
	s.T(fmt.Sprintf("%v %d %+v %T %s", d, d, []time.Duration{m}, d, time.Month(roll(16)-1)))
	s.T(time.Weekday(roll(9) - 1).String())
}

// Clocks asks for the time, which nobody knows before.
func Clocks(s *State) {
	t := time.Now()
	s.Show(t.Location().String(), t.Location() == time.Local, t.Year() > 2025, t.IsZero(), strings.Contains(t.String(), " m=+"))
	u := t.Round(0)
	s.Show(u.Equal(t), u == t, strings.Contains(u.String(), " m="), t.UTC().Location() == time.UTC)
	s.Show(time.Since(t) >= 0, time.Until(t) <= 0, t.Add(time.Hour).Sub(t).String(), time.Until(t.Add(time.Hour)) > time.Minute)
	loaded := func(l *time.Location, err error) { s.Show(l.String(), l == time.UTC, l == time.Local, err) }
	loaded(time.LoadLocation(""))
	loaded(time.LoadLocation("UTC"))
	loaded(time.LoadLocation("Local"))
	loaded(time.LoadLocation("Asia/Tokyo"))
	loaded(time.LoadLocation("Europe/Atlantis"))
	loaded(time.LoadLocation("../Berlin"))
	loaded(time.LoadLocation("/etc/passwd"))
	for _, data := range []string{"", "TZif", "TZif2" + strings.Repeat("\x00", 39), strings.Repeat("a", 50)} {
		l, err := time.LoadLocationFromTZData("Here", []byte(data))
		s.Show(l == nil, err)
	}
	var zero time.Time
	s.Show(zero.IsZero(), zero.String(), (*time.Location)(nil).String(), time.UnixMilli(1798638307123).UTC().String())
}
