package client

import "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"

// Text holds the words that are written into the page and never change.
type Text struct {
	All, Skip, Lesson, Captions, Off, Cancel, Clear, Transcript, From string
	Send, Theirs, Mine                                                string
	Model, OpenModel, NoModel                                         string
	NoScript, Watch, Stopped                                          string
}

var texts = map[string]Text{
	"en": {
		All: "All courses", Skip: "Skip to the lesson", Lesson: "Lesson", Captions: "Captions", Off: "Off",
		Cancel: "Cancel", Clear: "Forget my place", Transcript: "Transcript", From: "Play from",
		Send: "Send again", Theirs: "Go to that place", Mine: "Keep this place",
		Model: "3D model", OpenModel: "Open the 3D model", NoModel: "This course has no 3D model.",
		NoScript: "The player needs JavaScript. You can still read the transcript below.", Watch: "Open the video on its own",
		Stopped: "This page stopped because of a mistake in its program. Your saved place is safe. Reload the page to continue.",
	},
	"he": {
		All: "כל הקורסים", Skip: "דילוג לשיעור", Lesson: "שיעור", Captions: "כתוביות", Off: "ללא",
		Cancel: "ביטול", Clear: "לשכוח את המקום שלי", Transcript: "תמליל", From: "לנגן מ-",
		Send: "לשלוח שוב", Theirs: "לעבור למקום ההוא", Mine: "להישאר במקום הזה",
		Model: "מודל תלת-ממדי", OpenModel: "לפתוח את המודל", NoModel: "לקורס הזה אין מודל תלת-ממדי.",
		NoScript: "הנגן צריך JavaScript. אפשר לקרוא את התמליל למטה.", Watch: "לפתוח את הסרטון לבד",
		Stopped: "הדף נעצר בגלל טעות בתוכנה שלו. המקום ששמרנו לא נפגע. אפשר לטעון את הדף מחדש ולהמשיך.",
	},
}

// words holds the messages that the page code shows, by language.
var words = map[string]lesson.Words{
	"en": {
		Play: "Play", Continue: "Continue from", Loading: "Getting the lesson ready", Playing: "Playing",
		Paused: "Paused", Ended: "You finished this lesson", Canceled: "Canceled",
		Failed: "The lesson did not load:", Again: "Try again",
		Refused:   "Your browser wants one more press before it plays",
		Blocked:   "Your browser does not let this page remember your place",
		Cleared:   "Your place is forgotten",
		Elsewhere: "You went on with this lesson in another tab",
		Unsent:    "Your place is saved in this browser, but not on the server yet.",
		Sending:   "Saving your place on the server", Sent: "Your place is saved on the server",
		Conflict: "The server has another place for this lesson:",
		Phases:   "New Moon,Waxing crescent,First quarter,Waxing gibbous,Full Moon,Waning gibbous,Last quarter,Waning crescent",
		NoGL:     "Your browser can't show the 3D model. The picture above shows the same thing.",
	},
	"he": {
		Play: "לנגן", Continue: "להמשיך מ-", Loading: "מכינים את השיעור", Playing: "מנגן",
		Paused: "בהשהיה", Ended: "סיימת את השיעור", Canceled: "בוטל",
		Failed: "השיעור לא נטען:", Again: "לנסות שוב",
		Refused:   "הדפדפן מבקש עוד לחיצה אחת לפני שהוא מנגן",
		Blocked:   "הדפדפן לא מאפשר לדף הזה לזכור את המקום שלך",
		Cleared:   "המקום שלך נשכח",
		Elsewhere: "המשכת את השיעור הזה בלשונית אחרת",
		Unsent:    "המקום שלך שמור בדפדפן הזה, אבל עדיין לא בשרת.",
		Sending:   "שומרים את המקום שלך בשרת", Sent: "המקום שלך שמור בשרת",
		Conflict: "בשרת שמור מקום אחר בשיעור הזה:",
		NoGL:     "הדפדפן לא יכול להציג את המודל.",
	},
}
