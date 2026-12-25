package client

import "github.com/gav4you/go-web/platform/internal/lesson"

// Text holds the words that are written into the page and never change.
type Text struct {
	All, Skip, Lesson, Captions, Off, Cancel, Clear, Transcript, From string
	Send, Theirs, Mine                                                string
	Model, OpenModel, NoModel, Moon, Earlier, Later, Day, Close, Help string
	NoScript, Watch, Stopped, NotYet, Reload                          string
}

var texts = map[string]Text{
	"en": {
		All: "All courses", Skip: "Skip to the lesson", Lesson: "Lesson", Captions: "Captions", Off: "Off",
		Cancel: "Cancel", Clear: "Forget my place", Transcript: "Transcript", From: "Play from",
		Send: "Send again", Theirs: "Go to that place", Mine: "Keep this place",
		Model: "3D model", OpenModel: "Open the 3D model", NoModel: "This course has no 3D model.",
		Moon: "The Moon, lit by the Sun", Earlier: "A day earlier", Later: "A day later", Day: "Day", Close: "Close the model",
		Help:     "The left and right arrow keys change the day. Up and down walk around the Moon. Escape closes the model.",
		NoScript: "The player needs JavaScript. You can still read the transcript below.", Watch: "Open the video on its own",
		Stopped: "This page stopped because of a mistake in its program. Your saved place is safe. Reload the page to continue.",
		NotYet:  "The buttons don't work yet: a part of this page is missing, or this browser is too old for it.", Reload: "Load the page again",
	},
	"he": {
		All: "כל הקורסים", Skip: "דילוג לשיעור", Lesson: "שיעור", Captions: "כתוביות", Off: "ללא",
		Cancel: "ביטול", Clear: "לשכוח את המקום שלי", Transcript: "תמליל", From: "לנגן מ-",
		Send: "לשלוח שוב", Theirs: "לעבור למקום ההוא", Mine: "להישאר במקום הזה",
		Model: "מודל תלת-ממדי", OpenModel: "לפתוח את המודל", NoModel: "לקורס הזה אין מודל תלת-ממדי.",
		Moon: "הירח באור השמש", Earlier: "יום אחורה", Later: "יום קדימה", Day: "יום", Close: "לסגור את המודל",
		Help:     "החיצים ימינה ושמאלה מחליפים את היום. למעלה ולמטה הולכים סביב הירח. Escape סוגר את המודל.",
		NoScript: "הנגן צריך JavaScript. אפשר לקרוא את התמליל למטה.", Watch: "לפתוח את הסרטון לבד",
		Stopped: "הדף נעצר בגלל טעות בתוכנה שלו. המקום ששמרנו לא נפגע. אפשר לטעון את הדף מחדש ולהמשיך.",
		NotYet:  "הכפתורים עוד לא עובדים: חלק מהדף חסר, או שהדפדפן ישן מדי בשבילו.", Reload: "לטעון את הדף מחדש",
	},
}

// words holds the messages that the page code shows, by language.
var words = map[string]lesson.Words{
	"en": {
		Play: "Play", Continue: "Continue from", Loading: "Getting the lesson ready", Playing: "Playing",
		Slow: "This takes longer than usual.", Waiting: "The video is waiting for data",
		Paused: "Paused", Ended: "You finished this lesson", Canceled: "Canceled",
		Failed: "The lesson did not load:", NoVideo: "the video can't be played", Again: "Try again",
		Newer:     "There is a newer version of this page. Please load it again.",
		Cut:       "The video stopped loading. Your place is kept.",
		Refused:   "Your browser wants one more press before it plays",
		Blocked:   "Your browser does not let this page remember your place",
		Cleared:   "Your place is forgotten",
		Elsewhere: "You went on with this lesson in another tab",
		Unsent:    "Your place is saved in this browser, but not on the server yet.",
		Sending:   "Saving your place on the server", Sent: "Your place is saved on the server",
		Conflict: "The server has another place for this lesson:",
		Phases:   "New Moon,Waxing crescent,First quarter,Waxing gibbous,Full Moon,Waning gibbous,Last quarter,Waning crescent",
		Lit:      "Day {day}: {lit}% of the side we see is bright.",
		Walked:   "You are looking from {turn} degrees around the Moon, and half of it is still lit.",
		NoGL:     "Your browser can't draw the 3D model, so this is a picture of the eight phases.",
	},
	"he": {
		Play: "לנגן", Continue: "להמשיך מ-", Loading: "מכינים את השיעור", Playing: "מנגן",
		Slow: "זה לוקח יותר זמן מהרגיל.", Waiting: "הסרטון מחכה לנתונים",
		Paused: "בהשהיה", Ended: "סיימת את השיעור", Canceled: "בוטל",
		Failed: "השיעור לא נטען:", NoVideo: "אי אפשר לנגן את הסרטון", Again: "לנסות שוב",
		Newer:     "יש גרסה חדשה יותר של הדף. אפשר לטעון אותו מחדש.",
		Cut:       "הסרטון הפסיק להיטען. המקום שלך נשמר.",
		Refused:   "הדפדפן מבקש עוד לחיצה אחת לפני שהוא מנגן",
		Blocked:   "הדפדפן לא מאפשר לדף הזה לזכור את המקום שלך",
		Cleared:   "המקום שלך נשכח",
		Elsewhere: "המשכת את השיעור הזה בלשונית אחרת",
		Unsent:    "המקום שלך שמור בדפדפן הזה, אבל עדיין לא בשרת.",
		Sending:   "שומרים את המקום שלך בשרת", Sent: "המקום שלך שמור בשרת",
		Conflict: "בשרת שמור מקום אחר בשיעור הזה:",
		Phases:   "מולד הירח,סהר צעיר,רבע ראשון,ירח מתמלא,ירח מלא,ירח מתמעט,רבע אחרון,סהר זקן",
		Lit:      "יום {day}: {lit}% מהצד שאנחנו רואים מואר.",
		Walked:   "מסתכלים מ-{turn} מעלות סביב הירח, ועדיין חצי ממנו מואר.",
		NoGL:     "הדפדפן לא יכול לצייר את המודל, ולכן זו תמונה של שמונה המופעים.",
	},
}
