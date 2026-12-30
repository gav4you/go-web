package parts

import (
	"fmt"
	"time"

	"github.com/gav4you/go-web/platform/web"
)

// Zoned shows times on the clock of the visitor. The test opens it in several time zones and asks
// native Go for the same ones. It asks about the years in which browsers of all ages and Go know
// the same rules, and not for the names of time zones, which a browser doesn't tell.
var Zoned = page{Open: zoned}

func zoned(s *State, b *web.Browser, start web.Start) {
	const layout = "2006-01-02T15:04"
	note := func(list ...any) { s.Log = append(s.Log, fmt.Sprint(list...)) }
	for year := 1970; year < 2037; year += 6 {
		for _, t := range []time.Time{
			time.Date(year, time.January, 1, 0, 0, 0, 0, time.Local),
			time.Date(year, time.July, 31, 23, 59, 59, 999e6, time.Local).AddDate(0, 1, 0),
			time.UnixMilli(int64(year-1970) * 31556952012).Truncate(24 * time.Hour),
		} {
			note(t.Format("Monday, 2 January 2006, 3:04:05.000 pm, 002 -07:00:00"), t.UnixMilli(), t.IsDST(), t.YearDay(), t.Hour())
		}
	}
	// All changes of the clock, and what it shows in the hours around them. Some of these hours
	// are never there, and others come twice.
	at := time.Date(1996, time.January, 1, 0, 0, 0, 0, time.UTC).Local()
	for {
		_, next := at.ZoneBounds()
		if next.IsZero() || next.Year() > 2036 {
			break
		}
		_, before := next.Add(-1).Zone()
		_, after := next.Zone()
		line := fmt.Sprint(next.Unix(), " ", before, " ", after, " ", next.IsDST())
		for minutes := -180; minutes <= 180; minutes += 30 {
			t := time.Date(next.Year(), next.Month(), next.Day(), next.Hour(), next.Minute()+minutes, 0, 0, time.Local)
			read, err := time.ParseInLocation(layout, t.Format(layout), time.Local)
			line += fmt.Sprint(" ", t.Unix()-next.Unix(), t.Format(" 15:04"), t.Equal(read) && err == nil)
		}
		note(line)
		at = next
	}
	s.Count = len(s.Log)
	b.SetText("out", time.Unix(1e9, 0).Format("Mon Jan _2 15:04 2006 -0700"))
}
