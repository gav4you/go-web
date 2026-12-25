// Package content holds the demonstration courses and their files. All of it is
// invented, and the videos are drawn by the command in clips.
package content

import (
	"embed"
	"fmt"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"
)

//go:embed media/*.webm media/*.mp4 media/*.webp
var Media embed.FS

var lines = []course.Course{
	{
		ID: 1, Lang: "en", Title: "Why the Moon changes shape", Scene: "moon",
		Summary: "The Moon is always half lit. What changes is how much of that half we can see from the Earth.",
		Clip:    course.Clip{Name: "moon", Length: 24000},
		Lines: []course.Line{
			{At: 0, Text: "The Moon has no light of its own. The Sun always lights one half of it."},
			{At: 5000, Text: "The Moon travels around the Earth, so every night we see that bright half from another side."},
			{At: 10500, Text: "When the Moon is on the far side of the Earth, we see the whole bright half: a full Moon."},
			{At: 16000, Text: "After that we see less of it each night, until the bright half faces away from us."},
			{At: 20500, Text: "That is the new Moon. It takes 29 and a half days, and then it starts again."},
		},
	},
	{
		ID: 2, Lang: "he", Title: "איך גשר מאבן נושא משקל",
		Summary: "קשת מאבן יכולה לשאת משאית בלי ברזל ובלי דבק. הסוד הוא לאן הולך הלחץ.",
		Clip:    course.Clip{Name: "bridge", Length: 20000},
		Lines: []course.Line{
			{At: 0, Text: "כשמשאית עולה על הגשר, המשקל שלה לוחץ כלפי מטה."},
			{At: 5000, Text: "כל אבן בקשת לוחצת על האבן שלידה, וכך הלחץ עובר לצדדים."},
			{At: 10000, Text: "בקצות הקשת הקרקע דוחפת בחזרה ולא נותנת לה להיפתח."},
			{At: 15000, Text: "לכן קשת מאבן יכולה לעמוד אלפי שנים."},
		},
	},
	{
		ID: 3, Lang: "en", Title: "How sound gets to your ear",
		Summary: "Sound is a push that travels through the air, while the air itself stays almost where it is.",
		Clip:    course.Clip{Name: "sound", Length: 20000},
		Lines: []course.Line{
			{At: 0, Text: "A tuning fork shakes hundreds of times a second."},
			{At: 4500, Text: "Every shake pushes the air next to it, and that air pushes the air after it."},
			{At: 10000, Text: "Each bit of air only moves back and forth. The push is what travels, about 340 metres a second."},
			{At: 15500, Text: "When the push reaches your ear, your eardrum shakes in the same rhythm. That is what you hear."},
		},
	},
}

// other holds the captions in the language that is not the course's own.
var other = map[string][]string{
	"moon": {
		"לירח אין אור משלו. השמש תמיד מאירה חצי ממנו.",
		"הירח מקיף את כדור הארץ, ולכן בכל לילה אנחנו רואים את החצי המואר מצד אחר.",
		"כשהירח נמצא בצד הרחוק של כדור הארץ, אנחנו רואים את כל החצי המואר: ירח מלא.",
		"אחר כך אנחנו רואים פחות ממנו בכל לילה, עד שהחצי המואר פונה מאיתנו והלאה.",
		"זה מולד הירח. הכול נמשך 29 ימים וחצי, ואז מתחיל מחדש.",
	},
	"bridge": {
		"When a truck drives onto the bridge, its weight pushes down.",
		"Every stone in the arch pushes on the stone next to it, so the push goes to the sides.",
		"At the ends of the arch the ground pushes back and keeps it from spreading.",
		"That is why an arch of stone can stand for thousands of years.",
	},
	"sound": {
		"קולן רוטט מאות פעמים בשנייה.",
		"כל רטט דוחף את האוויר שלידו, והאוויר הזה דוחף את האוויר שאחריו.",
		"כל פיסת אוויר רק זזה קדימה ואחורה. הדחיפה היא שמתקדמת, כ-340 מטר בשנייה.",
		"כשהדחיפה מגיעה לאוזן, עור התוף רוטט באותו קצב. זה מה ששומעים.",
	},
}

// Languages lists the languages of the site, with their names in themselves.
var Languages = []struct{ Code, Name string }{{"en", "English"}, {"he", "עברית"}}

// Courses returns the first n courses. The first three were made by hand. The
// others only exist to test how the site grows. They use the same videos.
func Courses(n int) []course.Course {
	var list []course.Course
	for i := range n {
		c := lines[i%len(lines)]
		if i >= len(lines) {
			c.ID = i + 1
			c.Scene = ""
			if c.Lang == "he" {
				c.Title = fmt.Sprintf("קורס תרגול %d: %s", c.ID, c.Title)
			} else {
				c.Title = fmt.Sprintf("Practice course %d: %s", c.ID, c.Title)
			}
		}
		list = append(list, c)
	}
	return list
}

// Captions writes the captions of a course in one language as WebVTT.
func Captions(c course.Course, lang string) string {
	var b strings.Builder
	b.WriteString("WEBVTT\n")
	for i, l := range c.Lines {
		end := c.Clip.Length
		if i+1 < len(c.Lines) {
			end = c.Lines[i+1].At
		}
		text := l.Text
		if lang != c.Lang {
			text = other[c.Clip.Name][i]
		}
		fmt.Fprintf(&b, "\n%d\n%s --> %s\n%s\n", i+1, stamp(l.At), stamp(end), text)
	}
	return b.String()
}

func stamp(ms int) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
