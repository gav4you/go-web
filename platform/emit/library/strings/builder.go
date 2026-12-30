//go:build goweb

package strings

import "unicode/utf8"

// A Builder holds a text and not its bytes.
type Builder struct {
	addr *Builder // where it is, to find out when somebody has copied it
	text string
	size int   // of all in bytes
	half *half // what is there of a letter that comes in several parts
}

// Only Write makes a half. So a page that only writes whole texts doesn't download what
// puts bytes together to letters.
type half struct {
	rest   []byte
	write  func(b *Builder, p []byte) (int, error)
	finish func(b *Builder) string
}

func (b *Builder) copyCheck() {
	if b.addr == nil {
		b.addr = b
	} else if b.addr != b {
		panic("strings: illegal use of non-zero Builder copied by value")
	}
}

func (b *Builder) String() string {
	if b.half != nil {
		return b.half.finish(b)
	}
	return b.text
}

func (b *Builder) Len() int { return b.size }

func (b *Builder) Reset() { *b = Builder{} }

func (b *Builder) Grow(n int) {
	b.copyCheck()
	if n < 0 {
		panic("strings.Builder.Grow: negative count")
	}
}

func (b *Builder) Write(p []byte) (int, error) {
	b.copyCheck()
	b.size += len(p)
	all := p
	if b.half != nil {
		all = append(b.half.rest, p...)
	}
	n := len(all)
	for i := n - 1; i >= 0 && i > n-utf8.UTFMax; i-- {
		if utf8.RuneStart(all[i]) {
			if !utf8.FullRune(all[i:]) {
				n = i
			}
			break
		}
	}
	b.text += string(all[:n])
	b.half = nil
	if n < len(all) {
		b.half = &half{append([]byte(nil), all[n:]...), (*Builder).Write, finish}
	}
	return len(p), nil
}

func finish(b *Builder) string { return b.text + string(b.half.rest) }

func (b *Builder) WriteByte(c byte) error {
	if c < utf8.RuneSelf {
		b.WriteRune(rune(c))
	} else {
		b.Write([]byte{c})
	}
	return nil
}

func (b *Builder) WriteRune(r rune) (int, error) {
	if b.half != nil {
		return b.half.write(b, []byte(string(r)))
	}
	b.copyCheck()
	if !utf8.ValidRune(r) {
		r = utf8.RuneError
	}
	n := utf8.RuneLen(r)
	b.text += string(r)
	b.size += n
	return n, nil
}

func (b *Builder) WriteString(s string) (int, error) {
	if b.half != nil {
		return b.half.write(b, []byte(s))
	}
	b.copyCheck()
	n := byteLen(s)
	b.text += s
	b.size += n
	return n, nil
}

// byteLen is len for a text that nobody asks for a second time.
func byteLen(s string) int
