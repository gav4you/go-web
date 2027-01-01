package rich

import "strings"

// A block is a paragraph, a heading or an item of a list. rich.js has the same, and a test
// compares the two.
type block struct {
	kind string // p, h2, h3, ul or ol
	runs []run
}

// A run is a piece of text with one look. "\n" stands for a new line.
type run struct {
	text string
	look int // the sum of 1 for strong, 2 for em, 4 for u and 8 for s
	link string
}

var looks = [4]string{"strong", "em", "u", "s"}

// longest is the most that a tag can have. So looking for its end never takes long.
const longest = 4000

// leads reports whether a link may have this address.
func leads(address string) bool {
	if len(address) > longest/2 {
		return false
	}
	for _, r := range address {
		if r <= ' ' || r == 0x7f || r == '"' || r == '<' || r == '>' || r == '\\' {
			return false
		}
	}
	if strings.HasPrefix(address, "/") || strings.HasPrefix(address, "#") {
		return true
	}
	scheme, rest, ok := strings.Cut(address, ":")
	if !ok || rest == "" {
		return false
	}
	switch strings.ToLower(scheme) {
	case "http", "https":
		return strings.HasPrefix(rest, "//") && len(rest) > 2
	case "mailto", "tel":
		return true
	}
	return false
}

// Clean returns a text as package rich writes it. Whatever it gets, the result has only the
// tags that the package names, each in its place and with its end, so a server can show it
// as HTML. A text without tags becomes a paragraph. Clean gives "" if there is nothing to
// read in it, and what it has cleaned once stays as it is.
func Clean(text string) string { return write(tidy(read(text))) }

// Plain returns the words of a text without their look, with a line for each paragraph. It
// is for a search, a preview or a limit, and it is no HTML: a template has to escape it.
func Plain(text string) string {
	var out strings.Builder
	for i, b := range tidy(read(text)) {
		if i > 0 {
			out.WriteString("\n")
		}
		for _, r := range b.runs {
			out.WriteString(r.text)
		}
	}
	return out.String()
}

// read takes a text apart. What is no tag of ours is a text, with all of its signs.
func read(text string) []block {
	var blocks []block
	look, link, list := 0, "", ""
	inside := false // the last block isn't over
	open := func(kind string) {
		blocks = append(blocks, block{kind: kind})
		inside = true
	}
	add := func(r run) {
		if !inside {
			if strings.Trim(r.text, " ") == "" {
				return
			}
			open("p")
		}
		b := &blocks[len(blocks)-1]
		b.runs = append(b.runs, r)
	}
	text = strings.ToValidUTF8(text, "\uFFFD")
	for text != "" {
		at := strings.IndexByte(text, '<')
		if at < 0 {
			at = len(text)
		}
		if at > 0 {
			add(run{plain(text[:at]), look, link})
			text = text[at:]
			continue
		}
		end := strings.IndexByte(text[:min(len(text), longest)], '>')
		tag := ""
		if end > 0 {
			tag = text[1:end]
		}
		name, over := strings.CutPrefix(tag, "/")
		known := true
		switch name {
		case "p", "h2", "h3":
			if inside = false; !over {
				open(name)
			}
		case "ul", "ol":
			inside, list = false, name
			if over {
				list = ""
			}
		case "li":
			if inside = false; !over {
				if list == "" {
					list = "ul"
				}
				open(list)
			}
		case "br":
			if known = !over; known {
				if !inside {
					open("p")
				}
				add(run{text: "\n"})
			}
		case "a":
			if known = over; known {
				link = ""
			}
		default:
			known = false
			for i, x := range looks {
				if name == x {
					look, known = look|1<<i, true
					if over {
						look -= 1 << i
					}
				}
			}
			if address, ok := strings.CutPrefix(tag, `a href="`); ok && !known {
				if address, ok = strings.CutSuffix(address, `"`); ok && !strings.ContainsAny(address, `"<`) {
					known, link = true, unescape(address)
					if !leads(link) {
						link = ""
					}
				}
			}
		}
		if known {
			text = text[end+1:]
		} else {
			add(run{"<", look, link})
			text = text[1:]
		}
	}
	return blocks
}

// plain returns a text between two tags: a new line in there is a space.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r' || r == '\f':
			return ' '
		case r < ' ' || r == 0x7f:
			return -1
		}
		return r
	}, unescape(s))
}

// signs are written in another way in HTML. Clean writes the first four.
var signs = [...][2]string{{"&", "&amp;"}, {"<", "&lt;"}, {">", "&gt;"}, {`"`, "&#34;"}, {`"`, "&quot;"}, {"'", "&#39;"}, {"\u00a0", "&nbsp;"}}

func unescape(s string) string {
	var out strings.Builder
	for {
		at := strings.IndexByte(s, '&')
		if at < 0 {
			out.WriteString(s)
			return out.String()
		}
		out.WriteString(s[:at])
		s = s[at:]
		sign, size := "&", 1
		for _, x := range signs {
			if strings.HasPrefix(s, x[1]) {
				sign, size = x[0], len(x[1])
			}
		}
		out.WriteString(sign)
		s = s[size:]
	}
}

func escape(s string) string {
	for _, x := range signs[:4] {
		s = strings.ReplaceAll(s, x[0], x[1])
	}
	return s
}

// tidy takes out spaces that a browser doesn't show, and looks that are there anyway: a
// heading is bold, and a link has its line. At the end of a block, a browser needs one
// more <br> than there are new lines.
func tidy(blocks []block) []block {
	empty := true
	for i := range blocks {
		b := &blocks[i]
		var runs []run
		space := true // what comes next has no space in front
		for _, r := range b.runs {
			if r.text == "\n" {
				runs, space = append(trimmed(runs), run{text: "\n"}), true
				continue
			}
			var text strings.Builder
			for _, c := range r.text {
				if c != ' ' || !space {
					text.WriteRune(c)
				}
				space = c == ' '
				empty = empty && (space || c == '\u00a0')
			}
			if r.text = text.String(); r.text == "" {
				continue
			}
			if b.kind == "h2" || b.kind == "h3" {
				r.look &^= 1
			}
			if r.link != "" {
				r.look &^= 4
			}
			runs = append(runs, r)
		}
		runs = trimmed(runs)
		if n := len(runs) - 1; n >= 0 && runs[n].text == "\n" {
			runs = runs[:n]
		}
		b.runs = runs
	}
	if empty {
		return nil
	}
	return blocks
}

// trimmed takes away the space with which a line ends. There is one at most.
func trimmed(runs []run) []run {
	n := len(runs) - 1
	if n < 0 || !strings.HasSuffix(runs[n].text, " ") {
		return runs
	}
	if runs[n].text == " " {
		return runs[:n]
	}
	runs[n].text = strings.TrimSuffix(runs[n].text, " ")
	return runs
}

func write(blocks []block) string {
	var out strings.Builder
	list := ""
	for _, b := range blocks {
		tag, in := b.kind, ""
		if tag == "ul" || tag == "ol" {
			tag, in = "li", tag
		}
		if in != list {
			if list != "" {
				out.WriteString("</" + list + ">")
			}
			if in != "" {
				out.WriteString("<" + in + ">")
			}
			list = in
		}
		out.WriteString("<" + tag + ">")
		var open []string // the tags around the last run
		// around closes the tags that the next run doesn't have, and opens the others.
		around := func(tags []string) {
			same := 0
			for same < len(open) && same < len(tags) && open[same] == tags[same] {
				same++
			}
			for i := len(open) - 1; i >= same; i-- {
				name, _, _ := strings.Cut(open[i], " ")
				out.WriteString("</" + name + ">")
			}
			for _, x := range tags[same:] {
				out.WriteString("<" + x + ">")
			}
			open = tags
		}
		for _, r := range b.runs {
			var tags []string
			if r.link != "" {
				tags = append(tags, `a href="`+escape(r.link)+`"`)
			}
			for i, x := range looks {
				if r.look&(1<<i) != 0 {
					tags = append(tags, x)
				}
			}
			around(tags)
			if r.text == "\n" {
				out.WriteString("<br>")
			} else {
				out.WriteString(escape(r.text))
			}
		}
		around(nil)
		if n := len(b.runs); n == 0 || b.runs[n-1].text == "\n" {
			out.WriteString("<br>")
		}
		out.WriteString("</" + tag + ">")
	}
	if list != "" {
		out.WriteString("</" + list + ">")
	}
	return out.String()
}
