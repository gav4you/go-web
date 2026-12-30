//go:build goweb

package json

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"unicode/utf8"
)

// A Decoder reads as much at a time as Go's does, because Buffered gives back what is left of
// that, and because a reader can tell. buf is the part of the text from the last token or value
// on, which is between start and end.
type Decoder struct {
	r          io.Reader
	buf        []byte
	start, end int
	base       int // how many bytes came before buf

	next   int   // where the next token begins, 0 if nobody has looked yet, or -1 after an error
	failed error // that error
	err    error // an error that stays

	// How many names and values the innermost object or array has so far, times two, and 1 more
	// if it is an object. open has the same for those around it.
	last int
	open []int

	more, over bool // somebody has asked More, or Token has come to the end

	number func(text string) any
	strict func(name string) error

	view view
}

func NewDecoder(r io.Reader) *Decoder {
	if r == nil {
		panic("jsontext: invalid nil io.Reader")
	}
	return &Decoder{r: r}
}

func (dec *Decoder) UseNumber() {
	dec.number = func(text string) any { return Number(text) }
}

func (dec *Decoder) DisallowUnknownFields() {
	dec.strict = func(name string) error { return errors.New("json: unknown field " + strconv.Quote(name)) }
}

func (dec *Decoder) Decode(v any) error {
	text, err := nextValue(dec)
	if err != nil {
		return err
	}
	return unmarshal(text, v, dec.number, dec.strict)
}

func unmarshal(text string, v any, number func(string) any, strict func(string) error) error

const cut = 13 // the reason of an error in a text that ends too early

// nextValue returns the text of the next value.
func nextValue(dec *Decoder) (string, error) {
	if dec.err != nil {
		return "", dec.err
	}
	text, _, err := dec.read(true)
	if err != nil {
		if e, ok := err.(*SyntaxError); ok && e.why == cut || !ok && err.Error() == "unexpected end of JSON input" {
			err = io.ErrUnexpectedEOF
		}
		dec.err = err
		return "", err
	}
	dec.more, dec.over = false, false
	return text, nil
}

func (dec *Decoder) Buffered() io.Reader { return bytes.NewReader(dec.buf[dec.end:]) }

type Token any

type Delim rune

func (d Delim) String() string { return string(d) }

func (dec *Decoder) Token() (Token, error) {
	if dec.err != nil {
		return nil, dec.err
	}
	text, k, err := dec.read(false)
	if err != nil {
		if e, ok := err.(*SyntaxError); ok && e.why == cut {
			for _, c := range dec.buf[dec.end:] {
				if !blank(c) && c != ',' && c != ':' {
					return nil, io.ErrUnexpectedEOF
				}
			}
			dec.over = true
			return nil, io.EOF
		}
		return nil, err
	}
	dec.more, dec.over = false, false
	switch k {
	case 'n':
		return nil, nil
	case 'f', 't':
		return k == 't', nil
	case '"':
		return unquoted(text), nil
	case '0':
		if dec.number != nil {
			return dec.number(text), nil
		}
		v, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, typeError("number "+text, "float64", dec.base+dec.end, "", "", nil)
		}
		return v, nil
	}
	return Delim(k), nil
}

// unquoted returns what a string of JSON says.
func unquoted(text string) string

func (dec *Decoder) More() bool {
	dec.more = true
	k := dec.peek()
	if k == 0 && dec.err == nil {
		_, _, dec.err = dec.read(false)
	}
	return k == 0 && dec.err != io.EOF || k != 0 && k != ']' && k != '}'
}

func (dec *Decoder) InputOffset() int64 {
	at := dec.end
	if dec.more || dec.over {
		i := at
		for i < len(dec.buf) && blank(dec.buf[i]) {
			i++
		}
		if i < len(dec.buf) {
			at = i
			if dec.over && (dec.buf[i] == ',' || dec.buf[i] == ':') {
				at++
			}
		}
	}
	return int64(dec.base + at)
}

func blank(c byte) bool { return c == ' ' || c == '\n' || c == '\r' || c == '\t' }

// kind is the first letter of a token. For all numbers it is 0.
func kind(c byte) byte {
	if c == '-' || '0' <= c && c <= '9' {
		return '0'
	}
	return c
}

// fetch reads more into buf. At the end it returns io.EOF.
func (dec *Decoder) fetch() error {
	size := cap(dec.buf)
	if size == 0 {
		size = 64
		dec.buf = make([]byte, 0, size)
	}
	if size <= 2<<10 && size < (dec.base+dec.end)/2 || dec.start == 0 && len(dec.buf) >= 3*size/4 {
		dec.buf = append(make([]byte, 0, 2*size), dec.buf[dec.start:]...)
	} else if dec.start > 0 {
		dec.buf = dec.buf[:copy(dec.buf[:size], dec.buf[dec.start:])]
	}
	dec.base += dec.start
	dec.end -= dec.start
	dec.start = 0
	for {
		n, err := dec.r.Read(dec.buf[len(dec.buf):cap(dec.buf)])
		if n > 0 {
			dec.buf = dec.buf[:len(dec.buf)+n]
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// blanks goes to the next letter that is no blank.
func (dec *Decoder) blanks(pos int) (int, error) {
	for {
		for pos < len(dec.buf) && blank(dec.buf[pos]) {
			pos++
		}
		if pos < len(dec.buf) {
			return pos, nil
		}
		at := dec.base + pos
		err := dec.fetch()
		pos = at - dec.base
		if err == io.EOF {
			err = syntaxError(cut, at, "", "")
		}
		if err != nil {
			return pos, err
		}
	}
}

// delim says what has to stand in front of the next token.
func (dec *Decoder) delim(next byte) byte {
	switch {
	case dec.last&3 == 3:
		return ':'
	case dec.last > 1 && next != '}' && next != ']' && len(dec.open) > 0:
		return ','
	}
	return 0
}

// wrong makes an error for the letter at pos. Its reason is one of those in $words.
func (dec *Decoder) wrong(why, pos int) error {
	_, n := utf8.DecodeRune(dec.buf[pos:])
	return syntaxError(why, dec.base+pos+n, string(dec.buf[pos:pos+n]), "")
}

// missing makes the error for something else than next.
func (dec *Decoder) missing(next byte) error {
	pos, why := dec.end, 1
	for blank(dec.buf[pos]) {
		pos++
	}
	switch dec.delim(next) {
	case ':':
		why = 8
	case ',':
		why = dec.after()
	}
	return dec.wrong(why, pos)
}

// after is the reason for a letter that can't follow a value here.
func (dec *Decoder) after() int { return 10 - dec.last&1 }

// peek returns the kind of the next token, or 0 if there is none.
func (dec *Decoder) peek() byte {
	if dec.next > 0 {
		return kind(dec.buf[dec.next])
	}
	dec.start = dec.end
	pos, err := dec.blanks(dec.end)
	if e, ok := err.(*SyntaxError); ok && e.why == cut && len(dec.open) == 0 {
		err = io.EOF
	} else if err == nil {
		delim := dec.buf[pos]
		if delim == ':' || delim == ',' {
			pos, err = dec.blanks(pos + 1)
			if err != nil && dec.delim('"') != delim {
				err = dec.missing('"')
			}
		} else {
			delim = 0
		}
		if err == nil {
			k := kind(dec.buf[pos])
			if dec.delim(k) == delim {
				dec.next, dec.failed = pos, nil
				return k
			}
			err = dec.missing(k)
		}
	}
	dec.next, dec.failed = -1, err
	return 0
}

// read takes the next token, or the whole next value.
func (dec *Decoder) read(whole bool) (text string, k byte, err error) {
	if dec.next == 0 {
		dec.peek()
	}
	pos := dec.next
	err = dec.failed
	dec.next, dec.failed = 0, nil
	if err != nil {
		return "", 0, err
	}
	k = kind(dec.buf[pos])
	object := dec.last&1 == 1
	switch {
	case whole:
	case k == '{' || k == '[':
		if dec.last&3 == 1 {
			return "", 0, syntaxError(14, dec.base+pos+1, "", "")
		}
		if len(dec.open) == 10000 {
			return "", 0, syntaxError(7, dec.base+pos+1, "", "")
		}
		dec.open = append(dec.open, dec.last+2)
		dec.last = 0
		if k == '{' {
			dec.last = 1
		}
		dec.start, dec.end = pos+1, pos+1
		return "", k, nil
	case k == '}' || k == ']':
		if object != (k == '}') || len(dec.open) == 0 {
			why := 1
			if len(dec.open) > 0 && dec.last > 1 {
				why = dec.after()
			}
			return "", 0, dec.wrong(why, pos)
		}
		if dec.last&3 == 3 {
			return "", 0, syntaxError(15, dec.base+pos+1, "", "")
		}
		dec.last = dec.open[len(dec.open)-1]
		dec.open = dec.open[:len(dec.open)-1]
		dec.start, dec.end = pos+1, pos+1
		return "", k, nil
	}

	for eof := false; ; {
		text, n, why, near, part := firstValue(&dec.view, dec.buf[pos:], dec.base+pos, len(dec.open), eof)
		if why == cut && !eof {
			at := dec.base + pos
			err := dec.fetch()
			pos = at - dec.base
			if eof = err == io.EOF; err != nil && !eof {
				return "", 0, err
			}
			continue
		}
		if why != 0 {
			if why == 1 && len(dec.open) > 0 && dec.last > 1 && (object && near == "]" || !object && near == "}") {
				why = dec.after()
			}
			return "", 0, syntaxError(why, dec.base+pos+n, near, part)
		}
		if dec.last&3 == 1 && k != '"' {
			return "", 0, syntaxError(14, dec.base+pos+1, "", "")
		}
		dec.last += 2
		dec.start, dec.end = pos, pos+n
		if !whole && (k == 'n' || k == 't' || k == 'f') {
			dec.start = dec.end
		}
		return text, k, nil
	}
}

// firstValue returns the text of the value at the beginning of b, and how many bytes it has. at is
// its place in the stream. If there is something wrong, it returns the offset and the parts of a
// SyntaxError. For a value that may go on behind b, that is the reason cut, unless eof says that
// nothing comes any more. Then it goes on from v the next time.
func firstValue(v *view, b []byte, at, depth int, eof bool) (text string, n, why int, near, part string)

// A view is a part of the stream as a text. So nothing has to be turned into a text twice, however
// small the parts are in which a reader gives it.
type view struct {
	text     string
	i        int    // where the next letter is in text, which JavaScript counts in its own way
	from, to int    // the places of that letter and of the end of text in the stream
	done     string // what came before it of a value that isn't whole yet
	half     any    // what $scan knows about that
}

type Encoder struct {
	w      io.Writer
	err    error
	print  func(text string) string // how a text looks, if it isn't in the usual way
	layout func(text string) string // for SetIndent
}

func NewEncoder(w io.Writer) *Encoder { return &Encoder{w: w} }

func (enc *Encoder) Encode(v any) error {
	if enc.err != nil {
		return enc.err
	}
	b, err := marshal(v, enc.print, enc.layout)
	if err != nil {
		return err
	}
	return send(enc, b)
}

func marshal(v any, print, layout func(string) string) ([]byte, error)

func send(enc *Encoder, b []byte) error {
	_, err := enc.w.Write(append(b, '\n'))
	if err != nil {
		enc.err = err
	}
	return err
}

func (enc *Encoder) SetIndent(prefix, indent string) {
	enc.layout = nil
	if prefix != "" || indent != "" {
		enc.layout = func(text string) string { return indented(text, prefix, indent) }
	}
}

func (enc *Encoder) SetEscapeHTML(on bool) {
	enc.print = nil
	if !on {
		enc.print = unescaped
	}
}

// unescaped writes a text as JSON, but leaves <, > and & as they are.
func unescaped(text string) string

// indented puts each part of a JSON text on a line of its own.
func indented(text, prefix, indent string) string

func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	return marshal(v, nil, func(text string) string { return indented(text, prefix, indent) })
}

func Valid(data []byte) bool

// checked returns the text of a list of bytes if it is JSON.
func checked(src []byte) (text string, err error)

// compact takes out the blanks between the parts of a JSON text.
func compact(text string) string

func Compact(dst *bytes.Buffer, src []byte) error {
	dst.Grow(len(src))
	text, err := checked(src)
	if err != nil {
		return err
	}
	dst.WriteString(compact(text))
	return nil
}

func Indent(dst *bytes.Buffer, src []byte, prefix, indent string) error {
	dst.Grow(2 * len(src))
	text, err := checked(src)
	if err != nil {
		return err
	}
	dst.WriteString(indented(text, prefix, indent))
	return nil
}

func HTMLEscape(dst *bytes.Buffer, src []byte) {
	dst.Grow(len(src))
	const hex = "0123456789abcdef"
	b := dst.AvailableBuffer()
	for i := 0; i < len(src); i++ {
		switch c := src[i]; {
		case c == '<' || c == '>' || c == '&':
			b = append(b, '\\', 'u', '0', '0', hex[c>>4], hex[c&15])
		case c == 0xE2 && i+2 < len(src) && src[i+1] == 0x80 && src[i+2]&^1 == 0xA8:
			b = append(b, '\\', 'u', '2', '0', '2', hex[src[i+2]&15])
			i += 2
		default:
			b = append(b, c)
		}
	}
	dst.Write(b)
}
