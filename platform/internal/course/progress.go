package course

// Progress is how far someone is in a course. A store holds one per course.
type Progress struct {
	Course   int  `json:"course"`
	Position int  `json:"position"` // milliseconds from the start
	Done     bool `json:"done"`     // the lesson was watched to the end
	// Version counts the changes. A change is based on the one before it, so a
	// page that missed a change can't overwrite it.
	Version int `json:"version"`
	// Key names one change. A store that gets the same change twice keeps it
	// once.
	Key string `json:"key"`
}

// Outcome says what a store did with a change.
type Outcome int

const (
	Invalid  Outcome = iota // the change makes no sense and is dropped
	Accepted                // the change is stored
	Repeated                // the change was stored before
	Conflict                // there is another change in its place
)

const (
	// MaxKey is the longest key a store takes.
	MaxKey = 64
	// MaxVersion is more than anyone reaches. Browsers can count a little further.
	MaxVersion = 1 << 52
)

// Valid reports whether p can be a place in a lesson of this length.
func (p Progress) Valid(length int) bool {
	return p.Position >= 0 && p.Position <= length && p.Version > 0 && int64(p.Version) <= MaxVersion && p.Key != "" && len(p.Key) <= MaxKey
}

// Apply returns what a store holds after a change arrives. The browser and the
// server both use it, so they can't disagree.
func Apply(now, change Progress, length int) (Progress, Outcome) {
	switch {
	case !change.Valid(length) || change.Course != now.Course:
		return now, Invalid
	case change == now:
		return now, Repeated
	case change.Version != now.Version+1:
		return now, Conflict
	}
	return change, Accepted
}

// Clock writes a position as minutes and seconds, such as 1:05.
func Clock(ms int) string {
	s := ms / 1000
	return digits(s/60, 1) + ":" + digits(s%60, 2)
}

func digits(n, width int) string {
	s := ""
	for n > 0 || width > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
		width--
	}
	return s
}
