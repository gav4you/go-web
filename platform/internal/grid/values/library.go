package values

import (
	"bytes"
	"errors"
	"fmt"
	"hash"
	"image"
	"image/color"
	"image/color/palette"
	"io"
	"io/fs"
	"net"
	"strings"
	"time"
)

// What packages of Go's library get that page code uses as Go has them.

var contents []string

// Contents are for packages that take any bytes: short ones, the lengths next to the limits of
// checksums, some that can be compressed and some that can't. They are only made for a page that
// asks for them.
func Contents() []string {
	if contents != nil {
		return contents
	}
	contents = []string{
		"", "a", "ab", "abc", "abcd", "abcde", "hello, world", "é日本😀", "\x00", "\x00\x00\x00\x00", "\x00\xff\xfe\x80", " \r\n\t", "a=b\r\nc_d?e.\r\n.\r\n",
		strings.Repeat("a", 300), strings.Repeat("abc", 100), strings.Repeat("The quick brown fox jumps over the lazy dog. ", 30), string(bytes.Repeat([]byte{0}, 1000)),
	}
	for _, n := range []int{55, 56, 63, 64, 65, 111, 112, 119, 120, 127, 128, 129, 255, 256, 257, 1000} {
		contents = append(contents, string(AnyBytes(n, n)))
	}
	var all [256]byte
	for i := range all {
		all[i] = byte(i)
	}
	contents = append(contents, string(all[:]))
	return contents
}

// FewContents are for what goes through all of them in each case.
var FewContents = []string{"", "a", "hello, world", "\x00\xff\xfe\x80 é", strings.Repeat("ab", 70)}

// AnyBytes returns n bytes that look like chance and are always the same.
func AnyBytes(seed, n int) []byte {
	b, x := make([]byte, n), uint32(seed)*2654435761+1
	for i := range b {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		b[i] = byte(x >> 11)
	}
	return b
}

// InParts writes a text in parts of k bytes, the last one shorter.
func InParts(w io.Writer, text string, k int) (err error) {
	for b := []byte(text); len(b) > 0 && err == nil; {
		part := b[:min(k, len(b))]
		_, err = w.Write(part)
		b = b[len(part):]
	}
	return err
}

// Slow gives at most K bytes at a time, and an error behind the last one.
type Slow struct {
	Text string
	K    int
	Err  error
}

func (r *Slow) Read(b []byte) (int, error) {
	if r.Text == "" {
		if r.Err != nil {
			return 0, r.Err
		}
		return 0, io.EOF
	}
	n := copy(b[:min(len(b), r.K)], r.Text)
	r.Text = r.Text[n:]
	return n, nil
}

// Full is a writer that has room for N bytes.
type Full struct {
	N int
	strings.Builder
}

func (w *Full) Write(b []byte) (int, error) {
	if len(b) > w.N {
		n, _ := w.Builder.Write(b[:w.N])
		w.N = 0
		return n, errors.New("full")
	}
	w.N -= len(b)
	return w.Builder.Write(b)
}

// HashSums asks a hash for everything that it can do.
func HashSums(s *State, h hash.Hash, text string) {
	for _, k := range []int{1, 7, 64, len(text) + 1} {
		h.Reset()
		InParts(h, text, k)
		s.T(fmt.Sprintf("%x", h.Sum([]byte("<"))))
	}
	h.Write([]byte("more"))
	s.T(fmt.Sprintf("%x %d %d", h.Sum(nil), h.Size(), h.BlockSize()))
	switch h := h.(type) {
	case hash.Hash32:
		s.T(fmt.Sprint(h.Sum32()))
	case hash.Hash64:
		s.T(fmt.Sprint(h.Sum64()))
	}
	if h, ok := h.(interface {
		MarshalBinary() ([]byte, error)
		UnmarshalBinary([]byte) error
	}); ok {
		state, err := h.MarshalBinary()
		s.T(fmt.Sprintf("%x %v", state, err))
		h.(hash.Hash).Write([]byte("x"))
		s.T(fmt.Sprint(h.UnmarshalBinary(state)))
		s.T(fmt.Sprintf("%x", h.(hash.Hash).Sum(nil)))
		s.T(fmt.Sprint(h.UnmarshalBinary(state[:len(state)/2]), h.UnmarshalBinary(nil)))
	}
}

// Sheets are texts for package csv.
var Sheets = []string{
	"", "\n", "a", "a,b\n", "a,b\nc,d\n", "a,b\r\nc,d\r\n", "a,b\nc\n", "a\nb,c\n", "\"a\"\n", "\"a\"\"b\"\n", "\"a\nb\",c\n", "\"a\r\nb\",c\n", "\"a,b\"\n", "\"a", "\"a\"b\n", "a\"b\n", "a,\"b\nc",
	"# note\na,b\n", " a, b\n", "a;b;c\n", "a\tb\n", ",\n", ",,\n\n,,\n", "\"\"\n", "\"\",\"\"\n", "é,日本,😀\n", "a,b\n\n\nc,d", "a\rb,c\n", "\"a\"\r\n", "\"a\" \n", "a,b\n\"c,d\n", "\xff,\xc3\n", "a,b\\,c\n", "\"\"\"\"\n", "\"a\"\",b\"\n",
}

// SheetRows are for the writer of package csv.
var SheetRows = [][][]string{
	nil, {{}}, {{""}}, {{"a", "b"}, {"c", "d"}}, {{"", ""}}, {{"a,b", "c\nd", "e\"f"}}, {{" a", "b "}}, {{`\.`}}, {{"a\rb"}}, {{"a\r\nb"}}, {{"é", "日本", "😀"}}, {{"\"\""}}, {{"#a", "b"}}, {{"\ta"}}, {{"a;b", "c\td"}}, {{"\xff"}},
}

// Blocks64 are texts for package pem.
var Blocks64 = []string{
	"", "-----BEGIN A-----\nYWJj\n-----END A-----\n", "text\n-----BEGIN A B-----\nKey: value\nOther: x: y\n\nYWJj\n-----END A B-----\nrest", "-----BEGIN A-----\nYWJj\n-----END B-----\n",
	"-----BEGIN A-----\nYW*j\n-----END A-----\n", "-----BEGIN A-----\r\nYWJj\r\n-----END A-----\r\n", "-----BEGIN A-----\n-----END A-----", "-----BEGIN A-----YWJj-----END A-----", "-----BEGIN -----\nYWJj\n-----END -----\n",
	"-----BEGIN A-----\nYWJj\n-----BEGIN B-----\nZGVm\n-----END B-----\n", " -----BEGIN A-----\nYWJj\n-----END A-----\n", "-----BEGIN A-----\nKey: v\nYWJj\n-----END A-----\n",
}

// Lines are for package tabwriter.
var Lines = []string{
	"", "a\tb\tc\n", "a\tb\tc\naaa\tbbb\tccc\n", "\ta\n\tbbb\tc\n", "a\n\nb\tc\n", "é\tb\n日本\tc\n", "a\vb\vc\naa\vbb\vcc\n", "a\fb\tc\n", "a\tb\n\nccc\td\n", "<b>a</b>\tb\n&amp;\tc\n", "\xffa\tb\xff\tc\nd\te\n", "a\t\t\tb\nccccccccc\td\n", "1\t22\n333\t4444\t\n",
}

// GoTexts are for package text/scanner.
var GoTexts = []string{
	"", "a := 1 + 2.5e3 // note\n", "if x > 0x1F { return \"a\\n\" }", "'a' '\\'' '\\u00e9' `raw\n`", "/* long\nnote */ b", "\"open", "'ab'", "0b12 0o8 08 1_000 1__0 .5 5. 1e", "é日本 _x9 😀", "a.b[3]%=7", "\x00a", "\xffb", "`open", "/* open", "\"\\q\"", "1.2i 0x.8p1 0x1p", "\ufeffa", "#!/bin\n\n  x\ty",
}

// Seen writes what png, gif and jpeg see of an image.
func Seen(s *State, m image.Image, err error) {
	if err != nil {
		s.T(fmt.Sprintf("%T %v", err, err))
		return
	}
	if m == nil {
		s.T("no image")
		return
	}
	b := m.Bounds()
	var list strings.Builder
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, b, a := m.At(x, y).RGBA()
			fmt.Fprint(&list, r, g, b, a, " ")
		}
	}
	s.T(fmt.Sprintf("%T %v %T", m, b, m.At(b.Min.X, b.Min.Y)))
	s.L(list.String())
}

// Picture returns an image of one of all 17 kinds that package image has.
func Picture(kind, w, h, seed int) image.Image {
	r := image.Rect(0, 0, w, h)
	some := AnyBytes(seed, 8*w*h+64)
	if seed == 0 { // a smooth one
		for i := range some {
			some[i] = byte(i * 3)
		}
	}
	switch kind {
	case 0:
		m := image.NewGray(r)
		copy(m.Pix, some)
		return m
	case 1:
		m := image.NewGray16(r)
		copy(m.Pix, some)
		return m
	case 2, 3, 4:
		m := image.NewRGBA(r)
		for i := range w * h {
			a := []byte{255, some[4*w*h+i], some[4*w*h+i] >> 7 * 255}[kind-2]
			for k := range 3 {
				m.Pix[4*i+k] = byte(int(some[4*i+k]) * int(a) / 255)
			}
			m.Pix[4*i+3] = a
		}
		return m
	case 5:
		m := image.NewNRGBA(r)
		copy(m.Pix, some)
		return m
	case 6:
		m := image.NewNRGBA64(r)
		copy(m.Pix, some)
		return m
	case 7:
		m := image.NewRGBA64(r)
		copy(m.Pix, bytes.Repeat([]byte{255}, 8*w*h))
		copy(m.Pix, some[:4*w*h])
		return m
	case 8, 9, 10:
		colors := [][]color.Color{palette.WebSafe, palette.Plan9, {color.Black, color.NRGBA{255, 0, 0, 100}, color.Transparent}}[kind-8]
		m := image.NewPaletted(r, colors)
		for i := range m.Pix {
			m.Pix[i] = byte(int(some[i]) % len(colors))
		}
		return m
	case 11:
		m := image.NewCMYK(r)
		copy(m.Pix, some)
		return m
	case 12:
		m := image.NewAlpha(r)
		copy(m.Pix, some)
		return m
	case 13:
		m := image.NewAlpha16(r)
		copy(m.Pix, some)
		return m
	case 14:
		m := image.NewYCbCr(r, image.YCbCrSubsampleRatio420)
		copy(m.Y, some)
		copy(m.Cb, some[w*h:])
		copy(m.Cr, some[2*w*h:])
		return m
	case 15:
		m := image.NewNYCbCrA(r, image.YCbCrSubsampleRatio444)
		copy(m.Y, some)
		copy(m.Cb, some[w*h:])
		copy(m.Cr, some[2*w*h:])
		copy(m.A, some[3*w*h:])
		return m
	}
	m := image.NewRGBA(image.Rect(-3, -2, w+5, h+4)) // a part of a larger one
	copy(m.Pix, bytes.Repeat([]byte{200, 100, 50, 255}, len(m.Pix)/4))
	return m.SubImage(r)
}

// Colors are of each type that package color has.
var Colors = []color.Color{
	color.Black, color.White, color.Transparent, color.Opaque, color.RGBA{1, 2, 3, 4}, color.RGBA{200, 100, 50, 255}, color.NRGBA{200, 100, 50, 128}, color.NRGBA{1, 2, 3, 0}, color.RGBA64{1000, 2000, 3000, 40000}, color.NRGBA64{60000, 2000, 3000, 40000},
	color.Alpha{77}, color.Alpha16{7777}, color.Gray{99}, color.Gray16{9999}, color.CMYK{10, 20, 30, 40}, color.CMYK{0, 0, 0, 255}, color.YCbCr{100, 200, 50}, color.YCbCr{255, 0, 255}, color.NYCbCrA{color.YCbCr{16, 128, 240}, 90},
}

// Addresses are texts for package net.
var Addresses = []string{
	"", "1.2.3.4", "127.0.0.1", "10.1.2.3", "192.168.1.1", "172.16.0.1", "169.254.1.1", "224.0.0.1", "255.255.255.255", "0.0.0.0", "01.2.3.4", "1.2.3", "1.2.3.4.5", "256.1.1.1", "::", "::1", "2001:db8::1", "2001:DB8:0:0:8:800:200C:417A", "fe80::1", "ff02::1", "fc00::1",
	"::ffff:1.2.3.4", "::1.2.3.4", "1:2:3:4:5:6:7:8", "1:2:3:4:5:6:7", "1::2::3", "fe80::1%eth0", "a", "12345::", ":1", "1:", "::g", "1.2.3.4/8", "10.0.0.0/33", "2001:db8::/32", "10.1.2.3/24", "1.2.3.4/", "/8", "a:80", "1.2.3.4:80", "[::1]:80", "[::1]", "::1:80", "a:b:c", ":80", "host:", "[a:80", "a]:80",
	"00:00:5e:00:53:01", "0000.5e00.5301", "02-00-5e-10-00-00-00-01", "00:00:5e:00:53", "zz:00:5e:00:53:01", "é:80", "\xff",
}

// PathTexts are paths for package filepath.
var PathTexts = []string{
	"", ".", "..", "/", "//", "a", "a/", "/a", "a/b", "a//b", "/a/b.txt", "a/b.tar.gz", "../a", "a/..", "a/../b", "./a", "a/./b", "/..", "/../a", "a/b/../../..", ".hidden", "a.", "é/日本.x", `a\b`, "C:/a", "a/b/c/d", "\xff/b", "a\x00b", "con", "a:b",
}

// PathGlobs are patterns for them.
var PathGlobs = []string{"", "*", "a*", "*/*", "?", "[ab]", "[^a]*", "a/[b-d]", "*.txt", `\a`, "[", "a[", "[]", "[a-]", "**", "a/*/c"}

// Mails are texts for package mail.
var Mails = []string{
	"", "a@b", "a@b.c", "Bob <bob@x.org>", `"Bob, B" <bob@x.org>`, "<a@b>", "a", "a@", "@b", "a b@c", "a@b, c@d", "Group: a@b, C <c@d>;", "Group:;", "=?utf-8?q?J=C3=B6rg?= <j@x>", "=?utf-8?b?SsO2cmc=?= <j@x>", "=?latin2?q?a?= <j@x>",
	`"a\"b" <c@d>`, `"a b"@c`, "a.b.@c", ".a@b", "a..b@c", "Jörg <j@x>", "j@x (note)", "(note) j@x", "a@[1.2.3.4]", "a@[::1]", "a@b <c@d>", "Bob <bob@x.org", "Bob bob@x.org>", "a@é.org", "é@b", "\xff@b", " a@b ", "a@b,", ",a@b", "A <a@b>, B <c@d>", "a@b;c@d", "a@b\r\n c", "Bob  B.  <b@x>",
}

// Dates are texts for it, too.
var Dates = []string{
	"", "Fri, 21 Nov 1997 09:55:06 -0600", "21 Nov 1997 09:55:06 -0600", "21 Nov 97 09:55 GMT", "Mon, 23 Jun 2015 11:40:36 -0400", "Thu, 20 Nov 1997 09:55:06 -0600 (MDT)", "Fri, 21 Nov 1997 09:55:06 MST", "32 Nov 1997 09:55:06 -0600", "x", "Fri, 21 Nov 1997 09(comment):   55  :  06 -0600", "1 Jan 2020 00:00:00 +0000", "1 Jan 2020 00:00:00 Z",
}

// Heads are the beginnings of messages.
var Heads = []string{
	"", "\r\n", "A: b\r\n\r\nbody", "a-b: c\r\na-B: d\r\n\r\n", "A: b\n c\n\td\n\nrest", "A:b\nB :c\n\n", "A\n\n", " A: b\n\n", "A: b", "A: =?utf-8?q?=C3=A9?=\r\nDate: Fri, 21 Nov 1997 09:55:06 -0600\r\nTo: a@b, C <c@d>\r\n\r\ntext\r\n.\r\n", ": b\n\n", "é: b\n\n", "A: b\r\nC: d\r\n\r\n..x\r\n.y\r\n.\r\nafter", "200 fine\r\n", "200-a\r\n200-b\r\n200 c\r\n", "200-a\r\n b\r\n200 c\r\n", "20 x\r\n", "abc x\r\n", "404 not here\r\n",
}

// Types are texts for package mime.
var Types = []string{
	"", "text/html", "TEXT/HTML; Charset=UTF-8", "text/html; charset=\"utf-8\"", "a/b; c=d; e=f", "a/b; c=d; c=e", "a/b; c", "a/b;", "a", "a/", "/b", "a/b/c", "form-data; name=\"file\"; filename=\"a b.txt\"", "attachment; filename*=UTF-8''%e2%82%ac.txt", "a/b; c*0=x; c*1=y", "a/b; c*0*=utf-8''%41; c*1=b", "a/b; c=\"\\\"q\\\"\"", "a/b; c=\"open", "é/b", "a/b; é=c", "a b/c", ";", "a/b; c=d;;", "a/b; c*=x'y",
}

// Encoded are words for its decoder.
var Encoded = []string{
	"", "a", "=?utf-8?q?a=20b?=", "=?UTF-8?Q?a_b?=", "=?utf-8?b?w6k=?=", "=?iso-8859-1?q?=E9?=", "=?us-ascii?q?a?=", "=?x-other?q?a?=", "=?utf-8?q?a?= =?utf-8?q?b?=", "=?utf-8?q?a?= x =?utf-8?q?b?=", "=?utf-8?x?a?=", "=?utf-8?q?a", "=?utf-8?q?=ZZ?=", "=?utf-8?b?*?=", "a =?utf-8?q??= b", "=?utf-8?q?=C3?==?utf-8?q?=A9?=", "=??q?a?=",
}

// Names128 are texts for package uuid.
var Names128 = []string{
	"", "f47ac10b-58cc-0372-8567-0e02b2c3d479", "F47AC10B-58CC-0372-8567-0E02B2C3D479", "f47ac10b58cc037285670e02b2c3d479", "{f47ac10b-58cc-0372-8567-0e02b2c3d479}", "urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479", "f47ac10b-58cc-0372-8567-0e02b2c3d47", "f47ac10b-58cc-0372-8567-0e02b2c3d47g", "f47ac10b_58cc_0372_8567_0e02b2c3d479", "00000000-0000-0000-0000-000000000000", "ffffffff-ffff-ffff-ffff-ffffffffffff",
}

// Faults returns errors as packages os, fs and net have them.
func Faults() []error {
	return []error{
		nil, fs.ErrNotExist, fs.ErrExist, fs.ErrPermission, fs.ErrInvalid, fs.ErrClosed, &fs.PathError{Op: "open", Path: "a", Err: fs.ErrNotExist}, &fs.PathError{Op: "stat", Path: "b", Err: errors.New("other")}, fmt.Errorf("around: %w", fs.ErrPermission),
		&net.AddrError{Err: "no", Addr: "a"}, net.InvalidAddrError("bad"), net.UnknownNetworkError("tcp9"), &net.ParseError{Type: "IP address", Text: "x"}, &net.DNSError{Err: "no such host", Name: "a.b", IsNotFound: true}, &net.DNSError{Err: "late", Name: "a", Server: "1.2.3.4", IsTimeout: true},
		&net.OpError{Op: "dial", Net: "tcp", Source: &net.TCPAddr{IP: net.IPv4(1, 2, 3, 4), Port: 5}, Addr: &net.UDPAddr{Port: 80}, Err: &net.DNSError{Err: "x", IsTimeout: true}}, &net.OpError{Op: "read", Net: "udp", Err: errors.New("cut")}, net.ErrClosed,
	}
}

// Shelf is a file system with a few files in memory.
type Shelf map[string]string

type shelved struct {
	name, text string
	dir        bool
	list       []fs.DirEntry
	at         int
}

func (f *shelved) Name() string               { return f.name[strings.LastIndexByte(f.name, '/')+1:] }
func (f *shelved) Size() int64                { return int64(len(f.text)) }
func (f *shelved) ModTime() time.Time         { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
func (f *shelved) IsDir() bool                { return f.dir }
func (f *shelved) Sys() any                   { return nil }
func (f *shelved) Stat() (fs.FileInfo, error) { return f, nil }
func (f *shelved) Close() error               { return nil }
func (f *shelved) Mode() fs.FileMode {
	if f.dir {
		return fs.ModeDir | 0o755
	}
	return 0o644
}

func (f *shelved) Read(b []byte) (int, error) {
	if f.dir {
		return 0, &fs.PathError{Op: "read", Path: f.name, Err: fs.ErrInvalid}
	}
	if f.at >= len(f.text) {
		return 0, io.EOF
	}
	n := copy(b, f.text[f.at:])
	f.at += n
	return n, nil
}

func (f *shelved) ReadDir(n int) ([]fs.DirEntry, error) {
	if !f.dir {
		return nil, &fs.PathError{Op: "readdir", Path: f.name, Err: fs.ErrInvalid}
	}
	list := f.list[f.at:]
	if n > 0 {
		if len(list) == 0 {
			return nil, io.EOF
		}
		list = list[:min(n, len(list))]
	}
	f.at += len(list)
	return list, nil
}

// Open is what package fs asks for. The entries of a directory come in the wrong order.
func (s Shelf) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	if text, ok := s[name]; ok {
		return &shelved{name: name, text: text}, nil
	}
	in := map[string]*shelved{}
	for path, text := range s {
		rest, ok := path, name == "."
		if !ok {
			rest, ok = strings.CutPrefix(path, name+"/")
		}
		if ok {
			first, _, deep := strings.Cut(rest, "/")
			in[first] = &shelved{name: first, text: text, dir: deep}
			if deep {
				in[first].text = ""
			}
		}
	}
	if len(in) == 0 {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	dir := &shelved{name: name, dir: true}
	for _, c := range "zyxwvutsrqponmlkjihgfedcba" {
		for name, f := range in {
			if rune(name[0]) == c {
				dir.list = append(dir.list, fs.FileInfoToDirEntry(f))
			}
		}
	}
	return dir, nil
}

// OnShelf is one with directories in directories.
var OnShelf = Shelf{"a.txt": "text a", "b/c.txt": "text c", "b/d/e.go": "package e", "f": ""}

// FileNames are names in it, and wrong ones.
var FileNames = []string{".", "a.txt", "b", "b/c.txt", "b/d", "b/d/e.go", "f", "", "/a.txt", "../a.txt", "b/", "nothing", "b/nothing", "a.txt/x", "é"}

// FileGlobs are patterns for them.
var FileGlobs = []string{"*", "*.txt", "*/*", "b/*", "b/*/*.go", "nothing/*", "[", "a.txt", "?", "b/c.*"}
