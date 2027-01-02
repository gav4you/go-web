package main

import (
	"fmt"
	"go/build"
	"slices"
)

// hasUUID is whether Go has a package uuid.
var hasUUID = slices.Contains(build.Default.ReleaseTags, "go1.27")

// listStandard lists the functions for packages that page code uses as they are in Go's library, and
// of which a few parts are written anew.
func listStandard() {
	texts := []string{"x", "Contents()"}
	add("hex", texts, `
		b := []byte(x)
		s.T(hex.EncodeToString(b))
		s.L(hex.Dump(b))
		got, err := hex.DecodeString(x)
		s.T(fmt.Sprintf("%q %v", got, err))
		got, err = hex.DecodeString(strings.ToUpper(hex.EncodeToString(b)) + "g")
		s.T(fmt.Sprintf("%q %v", got, err))
		got, err = hex.AppendDecode([]byte("<"), hex.AppendEncode(nil, b))
		s.T(fmt.Sprintf("%q %v", got, err))
		var out strings.Builder
		d := hex.Dumper(&out)
		s.T(fmt.Sprint(InParts(d, x, 7), d.Close(), d.Close()))
		s.L(out.String())
		out.Reset()
		s.T(fmt.Sprint(InParts(hex.NewEncoder(&out), x, 5)))
		s.L(out.String())
		got, err = io.ReadAll(hex.NewDecoder(&Slow{Text: out.String() + "a", K: 3}))
		s.L(fmt.Sprintf("%q %v", got, err))
		full := &Full{N: 9}
		s.T(fmt.Sprint(InParts(hex.NewEncoder(full), x, 4)) + full.String())`)
	add("base32", []string{"x", "Contents()", "i", "5"}, `
		c := []*base32.Encoding{base32.StdEncoding, base32.HexEncoding, base32.StdEncoding.WithPadding(base32.NoPadding), base32.HexEncoding.WithPadding('*'), base32.NewEncoding("ybndrfg8ejkmcpqxot1uwisza345h769")}[i]
		b := []byte(x)
		text := c.EncodeToString(b)
		s.T(text)
		s.T(fmt.Sprint(c.EncodedLen(len(b)), c.DecodedLen(len(text))))
		back, err := c.DecodeString(text)
		s.B(string(back) == x && err == nil)
		var out strings.Builder
		w := base32.NewEncoder(c, &out)
		s.T(fmt.Sprint(InParts(w, x, 3), w.Close()))
		s.B(out.String() == text)
		if len(text) < 60 {
			for at := range len(text) {
				for _, with := range []string{"", "=", "\n", "A", "é", "*"} {
					got, err := c.DecodeString(text[:at] + with + text[at+1:])
					s.L(fmt.Sprintf("%q %v", got, err))
				}
				got, err := io.ReadAll(base32.NewDecoder(c, &Slow{Text: text[:at] + "\r\n" + text[at:], K: 4}))
				s.L(fmt.Sprintf("%q %v", got, err))
			}
		}`)
	add("base32_wrong", []string{"i", "4"}, `
		s.T(Caught(func() { base32.NewEncoding([]string{"", "a", "aabcdefghijklmnopqrstuvwxyz234567", "ABCDEFGHIJKLMNOPQRSTUVWXYZ23456\n"}[i]) }))
		s.T(Caught(func() { base32.StdEncoding.WithPadding([]rune{'A', '\n', 300, -5}[i]) }))`)
	add("ascii85", texts, `
		b := []byte(x)
		dst := make([]byte, ascii85.MaxEncodedLen(len(b)))
		dst = dst[:ascii85.Encode(dst, b)]
		s.L(string(dst))
		back := make([]byte, 5*len(b)+20)
		k, used, err := ascii85.Decode(back, dst, true)
		s.T(fmt.Sprint(k, used, err, string(back[:k]) == x))
		k, used, err = ascii85.Decode(back, dst, false)
		s.T(fmt.Sprint(k, used, err))
		k, used, err = ascii85.Decode(back, b, true)
		s.L(fmt.Sprintf("%q %d %v", back[:k], used, err))
		var out strings.Builder
		w := ascii85.NewEncoder(&out)
		s.T(fmt.Sprint(InParts(w, x, 3), w.Close(), out.String() == string(dst)))
		got, err := io.ReadAll(ascii85.NewDecoder(&Slow{Text: " " + out.String() + "\n", K: 6}))
		s.T(fmt.Sprint(string(got) == x, err))
		got, err = io.ReadAll(ascii85.NewDecoder(strings.NewReader("z" + out.String() + "~")))
		s.T(fmt.Sprint(len(got), err))`)
	add("csv_read", []string{"x", "Sheets", "i", "2", "j", "2", "k", "3", "l", "3"}, `
		r := csv.NewReader(strings.NewReader(x))
		r.LazyQuotes, r.TrimLeadingSpace, r.FieldsPerRecord = i == 1, j == 1, []int{0, -1, 2}[k]
		if l > 0 {
			r.Comma, r.Comment, r.ReuseRecord = []rune{0, ';', '\t'}[l], '#', true
		}
		for {
			row, err := r.Read()
			at := ""
			for f := range row {
				line, column := r.FieldPos(f)
				at += fmt.Sprint(" ", line, ":", column)
			}
			s.T(fmt.Sprintf("%q %v%s %d", row, err, at, r.InputOffset()))
			if err != nil {
				var wrong *csv.ParseError
				if errors.As(err, &wrong) {
					s.T(fmt.Sprintf("%+v", *wrong))
				}
				break
			}
		}`)
	add("csv_all", []string{"x", "Sheets", "y", "[]rune{',', '\"', '\\n', 0, 0xfffd, 'é'}"}, `
		r := csv.NewReader(&Slow{Text: x, K: 2, Err: []error{nil, errors.New("cut")}[len(x)%2]})
		r.Comma = y
		rows, err := r.ReadAll()
		s.T(fmt.Sprintf("%q %v", rows, err))
		r.Comment = y
		_, err = r.Read()
		s.T(fmt.Sprint(err))`)
	add("csv_write", []string{"x", "SheetRows", "i", "2", "y", "[]rune{',', ';', '\\t', 'é', '\"', 0}"}, `
		var out strings.Builder
		w := csv.NewWriter(&out)
		w.UseCRLF, w.Comma = i == 1, y
		err := w.WriteAll(x)
		s.T(fmt.Sprintf("%q %v %v", out.String(), err, w.Error()))
		r := csv.NewReader(strings.NewReader(out.String()))
		r.Comma, r.FieldsPerRecord = y, -1
		back, err := r.ReadAll()
		s.T(fmt.Sprintf("%q %v", back, err))
		full := csv.NewWriter(&Full{N: 3})
		for _, row := range x {
			s.T(fmt.Sprint(full.Write(row)))
		}
		full.Flush()
		s.T(fmt.Sprint(full.Error()))`)
	add("pem", []string{"x", "Blocks64"}, `
		block, rest := pem.Decode([]byte(x))
		if block == nil {
			s.T(fmt.Sprintf("none %q", rest))
			return
		}
		s.T(fmt.Sprintf("%q %q %q %q", block.Type, block.Headers, block.Bytes, rest))
		s.T(string(pem.EncodeToMemory(block)))
		var out strings.Builder
		block.Headers = map[string]string{"b": "1", "Proc-Type": "4", "a": "2", "a:b": "3"}
		s.T(fmt.Sprint(pem.Encode(&out, block)) + out.String())
		delete(block.Headers, "a:b")
		s.T(fmt.Sprint(pem.Encode(&out, block), pem.Encode(&Full{N: 20}, block)) + out.String())`)
	add("pem_long", texts, `
		text := pem.EncodeToMemory(&pem.Block{Type: "X", Bytes: []byte(x)})
		s.L(string(text))
		block, rest := pem.Decode(append(text, "more"...))
		s.T(fmt.Sprint(block != nil && string(block.Bytes) == x, string(rest)))`)
	add("binary_numbers", []string{"i", "3", "j", "9"}, `
		b := []byte{1, 2, 3, 4, 0xff, 0xfe, 0xfd, 0xfc, 5, 6, 7, 8, 0x80, 0x7f, 0, 1, 9}[j:]
		var o interface {
			binary.ByteOrder
			binary.AppendByteOrder
		}
		switch i {
		case 0:
			o = binary.BigEndian
		case 1:
			o = binary.LittleEndian
		default:
			o = binary.NativeEndian
		}
		s.T(fmt.Sprint(o, o.Uint16(b), o.Uint32(b), o.Uint64(b)))
		s.T(fmt.Sprint(o.AppendUint16(nil, o.Uint16(b)), o.AppendUint32(nil, o.Uint32(b)), o.AppendUint64([]byte{1}, o.Uint64(b))))
		c := make([]byte, 8)
		o.PutUint64(c, o.Uint64(b))
		s.T(fmt.Sprint(c))
		o.PutUint32(c[1:], 0xfffefdfc)
		o.PutUint16(c, 0x8001)
		s.T(fmt.Sprint(c))
		s.T(Caught(func() { o.Uint32(b[:3]) }))
		s.T(Caught(func() { o.PutUint16(b[:1], 1) }))
		k, used := binary.Uvarint(b)
		l, more := binary.Varint(b)
		s.T(fmt.Sprint(k, used, l, more, binary.AppendUvarint(nil, k), binary.AppendVarint(nil, l), binary.AppendVarint(nil, -l)))
		r := bytes.NewReader(b)
		k, err := binary.ReadUvarint(r)
		l, wrong := binary.ReadVarint(r)
		s.T(fmt.Sprint(k, err, l, wrong))
		buf := make([]byte, binary.MaxVarintLen64)
		s.T(fmt.Sprint(binary.PutUvarint(buf, o.Uint64(b)), buf, binary.PutVarint(buf, int64(o.Uint64(b))), buf))`)
	add("binary_long", []string{"i", "14"}, `
		b := bytes.Repeat([]byte{0x80}, i)
		for _, last := range []byte{0, 1, 2, 0x7f} {
			k, used := binary.Uvarint(append(b, last))
			l, err := binary.ReadUvarint(bytes.NewReader(append(b, last)))
			s.T(fmt.Sprint(k, used, l, err))
		}
		_, err := binary.ReadVarint(bytes.NewReader(b))
		s.T(fmt.Sprint(err))`)
	add("binary_records", []string{"i", "125", "j", "2"}, `
		var o binary.ByteOrder = binary.BigEndian
		if j == 1 {
			o = binary.LittleEndian
		}
		x, ok := AnyRecord(i)
		if !ok {
			return
		}
		s.T(fmt.Sprintf("%T %d", x, binary.Size(x)))
		var out bytes.Buffer
		s.T(Caught(func() { s.T(fmt.Sprint(binary.Write(&out, o, x), out.Bytes())) }))
		s.T(Caught(func() {
			b, err := binary.Append([]byte("p"), o, x)
			s.T(fmt.Sprint(b, err))
		}))
		for _, size := range []int{0, out.Len() - 1, out.Len(), out.Len() + 2} {
			s.T(Caught(func() {
				b := bytes.Repeat([]byte{7}, max(size, 0))
				n, err := binary.Encode(b, o, x)
				s.T(fmt.Sprint(b, n, err))
			}))
		}
		if x == nil {
			s.T(Caught(func() { binary.Read(&out, o, x) }) + Caught(func() { binary.Decode(nil, o, x) }))
			return
		}
		size := max(binary.Size(x), 0)
		data := AnyBytes(i+j, size+3)
		for k := range data {
			if k%5 == 0 {
				data[k] = 0
			}
		}
		r := bytes.NewReader(data)
		s.T(Caught(func() { s.T(fmt.Sprint(binary.Read(r, o, x))) }))
		s.T(fmt.Sprint(r.Len(), ShowRecord(x)))
		x, _ = AnyRecord(i)
		s.T(Caught(func() {
			n, err := binary.Decode(data[1:], o, x)
			s.T(fmt.Sprint(n, err))
		}))
		s.T(ShowRecord(x))
		x, _ = AnyRecord(i)
		if size > 0 {
			s.T(Caught(func() { s.T(fmt.Sprint(binary.Read(bytes.NewReader(data[:size-1]), o, x))) }))
			s.T(Caught(func() {
				n, err := binary.Decode(data[:size-1], o, x)
				s.T(fmt.Sprint(n, err))
			}))
			s.T(ShowRecord(x))
		}
		s.T(Caught(func() { s.T(fmt.Sprint(binary.Read(bytes.NewReader(nil), o, x))) }))
		s.T(Caught(func() { s.T(fmt.Sprint(binary.Write(&Full{N: 1}, o, x))) }))`)
	add("tabwriter", []string{"x", "Lines", "i", "7", "j", "3", "k", "3"}, `
		flags := []uint{0, tabwriter.AlignRight, tabwriter.Debug, tabwriter.TabIndent, tabwriter.DiscardEmptyColumns, tabwriter.FilterHTML | tabwriter.StripEscape, tabwriter.AlignRight | tabwriter.Debug}[i]
		var out strings.Builder
		w := tabwriter.NewWriter(&out, []int{0, 5, 8}[j], []int{8, 4, 1}[j], j, []byte{' ', '\t', '.'}[k], flags)
		s.T(fmt.Sprint(InParts(w, x, 5), w.Flush()))
		s.T(out.String())
		io.WriteString(w, "a\tb")
		s.T(fmt.Sprint(w.Flush()) + out.String())
		w.Init(&Full{N: 4}, 1, 2, 3, ' ', flags)
		s.T(fmt.Sprint(InParts(w, x, 9), w.Flush()))`)
	add("tabwriter_wrong", []string{"i", "3"}, `
		s.T(Caught(func() { tabwriter.NewWriter(io.Discard, []int{-1, 0, 0}[i], []int{0, -1, 0}[i], []int{0, 0, -1}[i], ' ', 0) }))`)
	add("scanner", []string{"x", "GoTexts", "i", "6"}, `
		var z scanner.Scanner
		z.Init(&Slow{Text: x, K: 3})
		wrong := ""
		z.Error = func(z *scanner.Scanner, msg string) { wrong += msg + " at " + z.Pos().String() + ";" }
		z.Filename = []string{"", "file.go"}[i%2]
		switch i {
		case 1:
			z.Mode = scanner.ScanIdents | scanner.ScanInts
		case 2:
			z.Mode &^= scanner.SkipComments
		case 3:
			z.Whitespace = 1 << ' '
		case 4:
			z.IsIdentRune = func(c rune, i int) bool { return c == '%' && i > 0 || c == '-' || c >= 'a' && c <= 'z' }
		case 5:
			z.Mode = 0
		}
		for tok := z.Scan(); tok != scanner.EOF; tok = z.Scan() {
			s.T(fmt.Sprintf("%s %q %v %v %v %s", scanner.TokenString(tok), z.TokenText(), z.Position, z.Pos(), z.Peek(), wrong))
			wrong = ""
		}
		s.T(wrong + fmt.Sprint(z.ErrorCount, z.Next(), z.Peek()))`)
	sums := []string{"crc32.NewIEEE()", "crc32.New(crc32.MakeTable(crc32.Castagnoli))", "crc32.New(crc32.MakeTable(0xeb31d82e))", "crc64.New(crc64.MakeTable(crc64.ISO))", "crc64.New(crc64.MakeTable(crc64.ECMA))", "adler32.New()",
		"fnv.New32()", "fnv.New32a()", "fnv.New64()", "fnv.New64a()", "fnv.New128()", "fnv.New128a()", "md5.New()", "sha1.New()", "sha256.New()", "sha256.New224()", "sha512.New()", "sha512.New384()", "sha512.New512_224()", "sha512.New512_256()",
		`hmac.New(md5.New, []byte("key"))`, `hmac.New(sha256.New, []byte(x))`, `hmac.New(sha512.New, []byte(x))`}
	for i, sum := range sums {
		add(fmt.Sprintf("sum_%02d", i), texts, "\n\t\tHashSums(s, "+sum+", x)")
	}
	add("sum_at_once", texts, `
		b := []byte(x)
		s.T(fmt.Sprintf("%x %x %x %x", md5.Sum(b), sha1.Sum(b), sha256.Sum256(b), sha256.Sum224(b)))
		s.T(fmt.Sprintf("%x %x %x %x", sha512.Sum512(b), sha512.Sum384(b), sha512.Sum512_224(b), sha512.Sum512_256(b)))
		table := crc32.MakeTable(crc32.Koopman)
		s.T(fmt.Sprint(crc32.ChecksumIEEE(b), crc32.Checksum(b, table), crc32.Update(5, table, b), adler32.Checksum(b), crc64.Checksum(b, crc64.MakeTable(crc64.ISO)), crc64.Update(7, crc64.MakeTable(crc64.ECMA), b)))
		h := crypto.SHA256.New()
		h.Write(b)
		s.T(fmt.Sprintf("%x %v %v %d", h.Sum(nil), crypto.SHA256, crypto.MD5.Available(), crypto.SHA512.Size()))`)
	add("sum_keys", []string{"x", "FewContents", "y", "FewContents", "i", "3"}, `
		k := []int{1, 20, 100}[i]
		key, err := pbkdf2.Key(sha256.New, x, []byte(y), i+1, k)
		s.T(fmt.Sprintf("%x %v", key, err))
		key, err = hkdf.Key(sha1.New, []byte(x), []byte(y), "info", k)
		s.T(fmt.Sprintf("%x %v", key, err))
		key, err = hkdf.Extract(sha512.New, []byte(x), []byte(y))
		s.T(fmt.Sprintf("%x %v", key, err))
		key, err = hkdf.Expand(sha256.New, []byte(x), y, 255*32+i)
		s.L(fmt.Sprintf("%x %v", key, err))
		s.T(fmt.Sprint(hmac.Equal([]byte(x), []byte(y)), subtle.ConstantTimeCompare([]byte(x), []byte(y)), subtle.ConstantTimeSelect(i&1, len(x), len(y)), subtle.ConstantTimeEq(int32(len(x)), int32(len(y))), subtle.ConstantTimeLessOrEq(len(x), len(y)), subtle.ConstantTimeByteEq(uint8(i), 1)))
		b := make([]byte, 100)
		s.T(Caught(func() { s.I(subtle.XORBytes(b, []byte(x), []byte(y))) }))
		s.T(Caught(func() { s.I(subtle.XORBytes(b[:len(x)], []byte(x), []byte(y))) }))
		s.T(Caught(func() { s.I(subtle.XORBytes(b[:len(x)/2], []byte(x), []byte(y))) }))
		s.L(fmt.Sprintf("%x", b))
		s.T(Caught(func() { subtle.ConstantTimeCopy(1, b[:len(x)], []byte(y)) }))`)
	add("mime_types", []string{"x", "Types"}, `
		kind, params, err := mime.ParseMediaType(x)
		s.T(fmt.Sprintf("%q %q %v", kind, params, err))
		s.T(mime.FormatMediaType(kind, params))
		s.T(mime.FormatMediaType(x, map[string]string{"b": "c d", "a": "é", "c": "\"\\"}))
		s.T(mime.FormatMediaType("a/b", map[string]string{x: "c"}))
		s.T(fmt.Sprint(mime.AddExtensionType(".x"+x, x), mime.AddExtensionType("x", "a/b")) + mime.TypeByExtension(".x"+x)) // Go knows more than these where the system does
		list, err := mime.ExtensionsByType(x)
		s.T(fmt.Sprint(slices.Contains(list, ".x"+x), err))`)
	add("mime_words", []string{"x", "Encoded"}, `
		d := new(mime.WordDecoder)
		text, err := d.Decode(x)
		s.T(fmt.Sprintf("%q %v", text, err))
		text, err = d.DecodeHeader(x)
		s.T(fmt.Sprintf("%q %v", text, err))
		d.CharsetReader = func(name string, r io.Reader) (io.Reader, error) {
			if name == "x-other" {
				return io.MultiReader(strings.NewReader("other:"), r), nil
			}
			return nil, errors.New("no " + name)
		}
		text, err = d.DecodeHeader(x + " " + x)
		s.T(fmt.Sprintf("%q %v", text, err))
		s.T(mime.QEncoding.Encode("utf-8", x) + mime.BEncoding.Encode("utf-8", x))`)
	add("mime_words_long", texts, `
		for _, c := range []mime.WordEncoder{mime.QEncoding, mime.BEncoding} {
			word := c.Encode("UTF-8", x)
			s.L(word)
			back, err := new(mime.WordDecoder).DecodeHeader(word)
			s.T(fmt.Sprint(back == x, err))
			s.L(c.Encode("iso-8859-1", "é"+x))
		}`)
	add("quotedprintable", []string{"x", "Contents()", "i", "2"}, `
		var out strings.Builder
		w := quotedprintable.NewWriter(&out)
		w.Binary = i == 1
		s.T(fmt.Sprint(InParts(w, x, 11), w.Close()))
		s.L(out.String())
		got, err := io.ReadAll(quotedprintable.NewReader(&Slow{Text: out.String(), K: 50}))
		s.L(fmt.Sprintf("%q %v", got, err))
		got, err = io.ReadAll(quotedprintable.NewReader(strings.NewReader(x)))
		s.L(fmt.Sprintf("%q %v", got, err))
		got, err = io.ReadAll(quotedprintable.NewReader(strings.NewReader([]string{"a=", "=4", "=zz", "a= \n b", "=\n", "=E9 \t\r\nx", "a=\r"}[len(x)%7])))
		s.T(fmt.Sprintf("%q %v", got, err))`)
	add("deflate", []string{"x", "Contents()", "i", "12"}, `
		var out strings.Builder
		w, err := flate.NewWriter(&out, i-2)
		if err != nil {
			s.T(fmt.Sprint(err))
			return
		}
		s.T(fmt.Sprint(InParts(w, x, 100), w.Flush(), InParts(w, x, 1000), w.Close()))
		s.L(out.String())
		got, err := io.ReadAll(flate.NewReader(&Slow{Text: out.String(), K: 13}))
		s.T(fmt.Sprint(string(got) == x+x, err))
		text := out.String()
		if len(text) > 4 {
			b := []byte(text)
			b[len(b)/2] ^= 4
			got, err = io.ReadAll(flate.NewReader(bytes.NewReader(b)))
			s.L(fmt.Sprintf("%q %v", got, err))
			got, err = io.ReadAll(flate.NewReader(strings.NewReader(text[:len(text)-3])))
			s.L(fmt.Sprintf("%q %v", got, err))
		}
		out.Reset()
		w, err = flate.NewWriterDict(&out, i-2, []byte("hello, brown fox "))
		InParts(w, x, 64)
		w.Close()
		s.L(out.String())
		got, err = io.ReadAll(flate.NewReaderDict(strings.NewReader(out.String()), []byte("hello, brown fox ")))
		s.T(fmt.Sprint(string(got) == x, err))`)
	add("compressed", texts, `
		var out bytes.Buffer
		g, err := gzip.NewWriterLevel(&out, len(x)%12-2)
		if err != nil {
			s.T(fmt.Sprint(err))
			g = gzip.NewWriter(&out)
		}
		g.Name, g.Comment, g.Extra, g.ModTime, g.OS = "a.txt", "é", []byte{1, 2}, time.Unix(1700000000, 0), 3
		s.T(fmt.Sprint(InParts(g, x, 77), g.Close()))
		g.Reset(&out)
		g.Write([]byte("second"))
		g.Close()
		s.L(out.String())
		r, err := gzip.NewReader(bytes.NewReader(out.Bytes()))
		s.T(fmt.Sprintf("%v %q %q %v %v %d", err, r.Name, r.Comment, r.Extra, r.ModTime.UTC(), r.OS))
		got, err := io.ReadAll(r)
		s.T(fmt.Sprint(string(got) == x+"second", err, r.Close()))
		b := out.Bytes()
		b[len(b)-6]++
		r.Reset(bytes.NewReader(b))
		r.Multistream(false)
		got, err = io.ReadAll(r)
		s.T(fmt.Sprint(len(got), err))
		_, err = gzip.NewReader(strings.NewReader(x))
		s.T(fmt.Sprint(err))
		out.Reset()
		z, err := zlib.NewWriterLevelDict(&out, 6, []byte("lazy dog"))
		z.Write([]byte(x))
		z.Close()
		s.L(out.String())
		_, err = zlib.NewReader(bytes.NewReader(out.Bytes()))
		s.T(fmt.Sprint(err))
		back, err := zlib.NewReaderDict(bytes.NewReader(out.Bytes()), []byte("lazy dog"))
		got, wrong := io.ReadAll(back)
		s.T(fmt.Sprint(err, string(got) == x, wrong))
		_, err = zlib.NewReader(strings.NewReader(x))
		s.T(fmt.Sprint(err))`)
	add("lzw", []string{"x", "Contents()", "i", "4"}, `
		order, width := lzw.Order(i%2), 8-i/2
		var out strings.Builder
		w := lzw.NewWriter(&out, order, width)
		s.T(fmt.Sprint(InParts(w, x, 50), w.Close()))
		s.L(out.String())
		got, err := io.ReadAll(lzw.NewReader(strings.NewReader(out.String()), order, width))
		s.L(fmt.Sprintf("%q %v", got, err))
		got, err = io.ReadAll(lzw.NewReader(strings.NewReader(x), order, width))
		s.L(fmt.Sprintf("%q %v", got, err))`)
	add("bzip2", []string{"i", "61"}, `
		// What the program bzip2 makes of a line, which package bzip2 can't write.
		b, _ := hex.DecodeString("425a68393141592653592d63581d00000659800010400410001264c010200020aa8007a840d0342fd62de65c5751d4223e2ee48a70a1205ac6b03a")
		if i > 0 && i < len(b) {
			b[i] ^= 1
		}
		got, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(b)))
		s.T(fmt.Sprintf("%q %v", got, err))
		got, err = io.ReadAll(bzip2.NewReader(bytes.NewReader(b[:min(i, len(b))])))
		s.T(fmt.Sprintf("%q %v", got, err))`)
	pictures := []string{"i", "17", "j", "3", "k", "3"}
	picture := `
		m := Picture(i, []int{1, 7, 19}[j], []int{1, 9, 17}[j], k)
		`
	add("image_png", pictures, picture+`var out bytes.Buffer
		c := png.Encoder{CompressionLevel: []png.CompressionLevel{png.DefaultCompression, png.NoCompression, png.BestSpeed}[k]}
		s.T(fmt.Sprint(c.Encode(&out, m)))
		s.L(out.String())
		back, err := png.Decode(bytes.NewReader(out.Bytes()))
		Seen(s, back, err)
		size, name, err := image.DecodeConfig(bytes.NewReader(out.Bytes()))
		s.T(fmt.Sprintf("%d %d %q %v", size.Width, size.Height, name, err))
		b := out.Bytes()
		b[len(b)-20] ^= 1
		_, err = png.Decode(bytes.NewReader(b))
		s.T(fmt.Sprintf("%T %v", err, err))
		_, err = png.Decode(bytes.NewReader(b[:len(b)/2]))
		s.T(fmt.Sprintf("%T %v", err, err))`)
	add("image_gif", pictures, picture+`var out bytes.Buffer
		s.T(fmt.Sprint(gif.Encode(&out, m, &gif.Options{NumColors: []int{256, 16, 2}[k]})))
		s.L(out.String())
		back, err := gif.Decode(bytes.NewReader(out.Bytes()))
		Seen(s, back, err)
		all, err := gif.DecodeAll(bytes.NewReader(out.Bytes()))
		if err == nil {
			all.Image, all.Delay, all.LoopCount = append(all.Image, all.Image[0]), []int{5, 10}, j
			all.Disposal = []byte{gif.DisposalNone, gif.DisposalBackground}
			out.Reset()
			s.T(fmt.Sprint(gif.EncodeAll(&out, all)))
			s.L(out.String())
		}
		_, err = gif.Decode(bytes.NewReader(out.Bytes()[:out.Len()/2]))
		s.T(fmt.Sprint(err))`)
	add("image_jpeg", pictures, picture+`var out bytes.Buffer
		s.T(fmt.Sprint(jpeg.Encode(&out, m, &jpeg.Options{Quality: []int{1, 75, 100}[k]})))
		s.L(out.String())
		back, err := jpeg.Decode(bytes.NewReader(out.Bytes()))
		Seen(s, back, err)
		_, err = jpeg.Decode(bytes.NewReader(out.Bytes()[:out.Len()/2]))
		s.T(fmt.Sprintf("%T %v", err, err))`)
	add("image_draw", []string{"i", "17", "j", "17", "k", "4"}, `
		dst, ok := Picture(i, 9, 7, 1).(draw.Image)
		if !ok {
			return
		}
		src := Picture(j, 8, 8, 2)
		op := draw.Op(k % 2)
		if k < 2 {
			draw.Draw(dst, image.Rect(1, 1, 8, 9), src, image.Pt(1, 2), op)
		} else {
			draw.DrawMask(dst, image.Rect(-1, 1, 8, 9), src, image.Pt(0, 0), Picture(12, 9, 9, 3), image.Pt(1, 0), op)
		}
		Seen(s, dst, nil)`)
	add("image_color", []string{"c", "Colors", "d", "Colors"}, `
		r, g, b, a := c.RGBA()
		s.T(fmt.Sprintf("%T %v %d %d %d %d", c, c, r, g, b, a))
		for _, m := range []color.Model{color.RGBAModel, color.RGBA64Model, color.NRGBAModel, color.NRGBA64Model, color.AlphaModel, color.Alpha16Model, color.GrayModel, color.Gray16Model, color.CMYKModel, color.YCbCrModel, color.NYCbCrAModel} {
			s.T(fmt.Sprintf("%T %[1]v", m.Convert(c)))
		}
		p := color.Palette{c, d, color.Gray{128}}
		s.T(fmt.Sprint(p.Index(d), p.Index(color.White), p.Convert(d), color.Palette(palette.Plan9).Index(c)))`)
	add("image_shapes", []string{"i", "6", "j", "6"}, `
		list := []image.Rectangle{image.Rect(0, 0, 0, 0), image.Rect(3, 4, 1, 2), image.Rect(0, 0, 10, 10), image.Rect(-5, 2, 3, 20), {image.Pt(5, 5), image.Pt(1, 1)}, image.Rect(2, 2, 3, 3)}
		a, b := list[i], list[j]
		s.T(fmt.Sprint(a, b, a.Union(b), a.Intersect(b), a.Eq(b), a.In(b), a.Overlaps(b), a.Empty(), a.Dx(), a.Dy(), a.Size(), a.Inset(j-2), a.Add(b.Min), a.Sub(b.Max), a.Canon()))
		s.T(fmt.Sprint(b.Min.In(a), b.Max.Mod(list[2]), a.Min.Mul(3).Div(2), a.Min.Eq(b.Min), a.At(1, 1), a.Bounds() == a))
		u := image.NewUniform(color.Gray{uint8(i)})
		s.T(fmt.Sprint(u.At(i, j), u.Bounds(), u.Opaque()))
		s.T(Caught(func() { image.NewRGBA(image.Rect(0, 0, 1<<40, 1<<40)) }))`)
	add("bufio_reader", []string{"x", "Contents()", "i", "4", "j", "4"}, `
		r := bufio.NewReaderSize(&Slow{Text: x, K: []int{1, 5, 40, 2000}[j], Err: []error{nil, errors.New("cut")}[j%2]}, []int{0, 16, 20, 4096}[i])
		roll := Dice(len(x) + 7*i + j)
		for range 25 {
			switch roll(11) {
			case 0:
				b, err := r.ReadByte()
				s.T(fmt.Sprint(b, err))
			case 1:
				s.T(fmt.Sprint(r.UnreadByte()))
			case 2:
				c, k, err := r.ReadRune()
				s.T(fmt.Sprint(c, k, err))
			case 3:
				s.T(fmt.Sprint(r.UnreadRune()))
			case 4:
				b, err := r.Peek(roll(30))
				s.T(fmt.Sprintf("%q %v", b, err))
			case 5:
				k, err := r.Discard(roll(20))
				s.T(fmt.Sprint(k, err))
			case 6:
				line, more, err := r.ReadLine()
				s.T(fmt.Sprintf("%q %v %v", line, more, err))
			case 7:
				b, err := r.ReadSlice(' ')
				s.T(fmt.Sprintf("%q %v", b, err))
			case 8:
				text, err := r.ReadString('\n')
				s.T(fmt.Sprintf("%q %v", text, err))
			case 9:
				b := make([]byte, roll(40))
				k, err := r.Read(b)
				s.T(fmt.Sprintf("%q %v", b[:k], err))
			case 10:
				s.T(fmt.Sprint(r.Buffered(), r.Size()))
			}
		}
		var out strings.Builder
		k, err := r.WriteTo(&out)
		s.L(fmt.Sprintf("%q %d %v", out.String(), k, err))`)
	add("bufio_scanner", []string{"x", "Contents()", "i", "4", "j", "4"}, `
		z := bufio.NewScanner(&Slow{Text: x, K: []int{1, 7, 100, 5000}[j]})
		z.Split([]bufio.SplitFunc{bufio.ScanLines, bufio.ScanWords, bufio.ScanRunes, bufio.ScanBytes}[i])
		if j%2 == 1 {
			z.Buffer(make([]byte, 0, 10), 60)
		}
		k := 0
		for z.Scan() {
			if k++; k < 8 {
				s.T(z.Text())
			}
		}
		s.T(fmt.Sprintf("%d %v %q", k, z.Err(), z.Text()))`)
	add("bufio_split", []string{"x", "FewContents", "i", "7"}, `
		calls := 0
		z := bufio.NewScanner(strings.NewReader(x))
		z.Split(func(b []byte, end bool) (int, []byte, error) {
			calls++
			s.T(fmt.Sprintf("%q %v", b[:min(len(b), 20)], end))
			switch {
			case i == 0 && len(b) > 0:
				return 1, b[:1], nil
			case i == 1:
				return -1, nil, nil
			case i == 2:
				return len(b) + 1, nil, nil
			case i == 3 && calls > 2:
				return 0, []byte("last"), bufio.ErrFinalToken
			case i == 4 && calls > 1:
				return 0, nil, errors.New("enough")
			case i == 5:
				return 0, []byte{}, nil
			case i == 6 && end:
				return len(b), b, nil
			}
			return min(len(b), 1), nil, nil
		})
		s.T(Caught(func() {
			for calls < 300 && z.Scan() {
				s.T(z.Text())
			}
		}))
		s.T(fmt.Sprint(z.Err()))`)
	add("bufio_writer", []string{"x", "Contents()", "i", "4"}, `
		full := &Full{N: []int{0, 10, 100, 1 << 20}[i]}
		w := bufio.NewWriterSize(full, 16)
		k, err := w.WriteString(x)
		s.T(fmt.Sprint(k, err, w.Buffered(), w.Available(), w.Size()))
		s.T(fmt.Sprint(w.WriteByte('b')))
		k, err = w.WriteRune('é')
		s.T(fmt.Sprint(k, err))
		k, err = w.Write([]byte(x))
		s.T(fmt.Sprint(k, err))
		many, err := w.ReadFrom(&Slow{Text: x, K: 9})
		s.T(fmt.Sprint(many, err))
		b := append(w.AvailableBuffer(), "zz"...)
		w.Write(b)
		s.T(fmt.Sprint(w.Flush()))
		s.L(full.String())
		both := bufio.NewReadWriter(bufio.NewReader(strings.NewReader(x)), w)
		w.Reset(full)
		_, err = both.WriteString("a")
		text, wrong := both.ReadString(' ')
		s.L(fmt.Sprint(err, text, wrong))`)
	add("suffixarray", []string{"x", "Contents()"}, `
		index := suffixarray.New([]byte(x))
		for _, find := range []string{"", "a", "ab", "o", "\x00", "zz", "The", x} {
			all := index.Lookup([]byte(find), -1)
			slices.Sort(all)
			s.L(fmt.Sprint(all, len(index.Lookup([]byte(find), 2))))
		}
		var out bytes.Buffer
		s.T(fmt.Sprint(index.Write(&out)))
		s.L(out.String())
		var other suffixarray.Index
		s.T(fmt.Sprint(other.Read(&out), string(other.Bytes()) == x))
		s.T(fmt.Sprint(other.Read(strings.NewReader([]string{"", "\x08abcd", "\x08", "\x01"}[len(x)%4]))))`)
	add("log", []string{"x", "FewContents", "i", "8", "j", "3"}, `
		var out strings.Builder
		l := log.New(&out, []string{"", "p: ", "é"}[j], []int{0, log.Lmsgprefix, 0, log.Lmsgprefix, 0, 0, 0, 0}[i])
		s.T(fmt.Sprint(l.Flags(), l.Prefix(), l.Writer() == &out))
		l.Print(x, 1, 2, "a", "b", 3)
		l.Println(x, 1, "a")
		l.Printf("%q %d", x, i)
		l.SetPrefix(x)
		s.T(fmt.Sprint(l.Output(1, x+"\n")))
		s.T(Caught(func() { l.Panic(x, i) }))
		s.T(Caught(func() { l.Panicf("%d", i) }))
		s.T(Caught(func() { l.Panicln("a", i) }))
		l.SetFlags(log.LstdFlags)
		l.SetOutput(&Full{N: 5})
		s.T(fmt.Sprint(l.Output(1, "too long")))
		old, flags := log.Writer(), log.Flags()
		log.SetOutput(&out)
		log.SetFlags(0)
		log.SetPrefix("std:")
		log.Print(x)
		log.Default().Print("same")
		s.T(fmt.Sprint(log.Prefix(), log.Flags(), log.Writer() == &out))
		log.SetPrefix("")
		log.SetFlags(flags)
		log.SetOutput(old)
		s.L(out.String())`)
	add("log_lines", []string{"i", "128", "x", "FewContents"}, `
		i &^= log.Llongfile
		var out strings.Builder
		l := log.New(&out, "p: ", i)
		l.Print(x)
		l.Printf("%d\n", i)
		l.Println()
		s.T(fmt.Sprint(l.Output(1, "o")))
		s.T(Caught(func() { l.Panicf("%q", x) }))
		text := out.String()
		if i&(log.Ldate|log.Ltime|log.Lmicroseconds) == 0 {
			s.L(text)
			return
		}
		s.L(strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return '0'
			}
			return r
		}, text))
		if i&log.Ldate != 0 && i&log.Ltime != 0 {
			zone := time.Local
			if i&log.LUTC != 0 {
				zone = time.UTC
			}
			t, err := time.ParseInLocation("2006/01/02 15:04:05", strings.TrimPrefix(text, "p: ")[:19], zone)
			gone := time.Since(t)
			s.T(fmt.Sprint(err, gone > -time.Second, gone < time.Minute))
		}`)
	plain := `
		var out strings.Builder
		opts := &slog.HandlerOptions{Level: slog.LevelDebug, ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		}}
		var h slog.Handler = slog.NewTextHandler(&out, opts)
		if i%2 == 1 {
			h = slog.NewJSONHandler(&out, opts)
		}
		`
	add("slog_values", []string{"v", "Show", "i", "4"}, plain+`l := slog.New(h)
		if i > 1 {
			l = l.With("first", v).WithGroup("g")
		}
		l.Info("a", "v", v, slog.Any("w", v))
		s.L(out.String())
		s.L(slog.AnyValue(v).String())
		s.T(slog.AnyValue(v).Kind().String())
		s.T(fmt.Sprintf("%T", slog.AnyValue(v).Any()))`)
	add("slog_words", []string{"x", "FewContents", "i", "2", "j", "9"}, plain+`l := slog.New(h)
		switch j {
		case 0:
			l.Warn(x, x, x)
		case 1:
			l.Log(context.Background(), slog.Level(len(x)-5), "level", x, 1, 2)
		case 2:
			l.With().With(x, 1).WithGroup("").WithGroup(x).With("b", 2).WithGroup("h").Error("m", "c", 3)
		case 3:
			l.LogAttrs(context.Background(), slog.LevelInfo, "m", slog.Group("g", slog.Int("a", 1), slog.Group("", slog.Bool("in", true)), slog.Group("empty")), slog.String(x, x), slog.Time("t", time.Unix(1700000000, 5).UTC()), slog.Duration("d", time.Duration(len(x))), slog.Uint64("u", 1<<63), slog.Float64("f", 1/float64(len(x))))
		case 4:
			slog.NewLogLogger(h, slog.LevelWarn).Print(x)
		case 5:
			r := slog.NewRecord(time.Unix(1700000000, 0).UTC(), slog.LevelInfo, x, 0)
			r.Add("a", 1, slog.Int("b", 2), "c", 3, "d", 4, "e", 5, "f", 6, "odd")
			c := r.Clone()
			c.AddAttrs(slog.Int("g", 7))
			s.T(fmt.Sprint(h.Handle(context.Background(), r), h.Handle(context.Background(), c), r.NumAttrs(), c.NumAttrs()))
			r.Attrs(func(a slog.Attr) bool { s.T(a.String()); return a.Key != "c" })
		case 6:
			slog.New(slog.DiscardHandler).Info(x)
			s.T(fmt.Sprint(l.Enabled(context.Background(), slog.Level(-5)), slog.Level(len(x)-6)))
		case 7:
			var level slog.LevelVar
			s.T(fmt.Sprint(level.UnmarshalText([]byte(x)), level.UnmarshalText([]byte("warn+2")), level.String()))
			b, err := level.MarshalText()
			s.T(fmt.Sprint(string(b), err))
		case 8:
			old := slog.Default()
			slog.SetDefault(l)
			slog.Info(x, "k", x)
			log.Print(x)
			slog.SetDefault(old)
			log.SetFlags(log.LstdFlags)
			log.SetOutput(os.Stderr)
		}
		s.L(out.String())`)
	add("net_ip", []string{"x", "Addresses", "y", "Addresses"}, `
		a, b := net.ParseIP(x), net.ParseIP(y)
		s.T(fmt.Sprint(a, b, a.Equal(b), len(a), a.To4() == nil, a.To16() == nil, a.Mask(net.CIDRMask(len(y), 32)), a.Mask(net.IPMask(b)), a.DefaultMask()))
		_, block, err := net.ParseCIDR(y)
		s.T(fmt.Sprint(block, err, err == nil && block.Contains(a)))`)
	add("net_texts", []string{"x", "Addresses"}, `
		a := net.ParseIP(x)
		s.T(fmt.Sprint(a.IsLoopback(), a.IsPrivate(), a.IsMulticast(), a.IsUnspecified(), a.IsGlobalUnicast(), a.IsLinkLocalUnicast(), a.IsLinkLocalMulticast(), a.IsInterfaceLocalMulticast()))
		text, err := a.MarshalText()
		s.T(fmt.Sprintf("%s %v", text, err))
		var back net.IP
		s.T(fmt.Sprint(back.UnmarshalText([]byte(x)), back))
		ip, block, err := net.ParseCIDR(x)
		s.T(fmt.Sprintf("%v %v %v %T", ip, block, err, err))
		if err == nil {
			ones, bits := block.Mask.Size()
			s.T(fmt.Sprint(ones, bits, block.Mask, block.Network()))
		}
		host, port, err := net.SplitHostPort(x)
		s.T(fmt.Sprintf("%q %q %v %s", host, port, err, net.JoinHostPort(x, "80")))
		mac, err := net.ParseMAC(x)
		s.T(fmt.Sprintf("%v %v %v", mac, err, []byte(mac)))
		data, err := json.Marshal(map[string]any{"ip": a, "mac": mac})
		s.T(fmt.Sprint(string(data), err))
		tcp := &net.TCPAddr{IP: a, Port: len(x), Zone: "z"}
		s.T(fmt.Sprint(tcp, tcp.Network(), tcp.AddrPort(), (*net.TCPAddr)(nil), &net.IPAddr{IP: a}, net.UDPAddrFromAddrPort(tcp.AddrPort()), &net.UnixAddr{Name: x, Net: "unix"}, net.Flags(len(x))))
		var parts net.Buffers = [][]byte{[]byte(x), nil, []byte("ab")}
		var out strings.Builder
		b := make([]byte, 3)
		k, err := parts.Read(b)
		many, wrong := parts.WriteTo(&out)
		s.T(fmt.Sprintf("%d %v %q %d %v %q %d", k, err, b, many, wrong, out.String(), len(parts)))`)
	add("net_masks", []string{"i", "35", "j", "3"}, `
		mask := net.CIDRMask(i-1, []int{32, 128, 7}[j])
		ones, bits := mask.Size()
		s.T(fmt.Sprint(mask, len(mask), ones, bits))
		if len(mask) == 4 {
			mask[i%4] ^= 8
			ones, bits = mask.Size()
			s.T(fmt.Sprint(mask, ones, bits, &net.IPNet{IP: net.IPv4(1, 2, 3, 4), Mask: mask}))
		}`)
	add("filepath", []string{"x", "PathTexts"}, `
		dir, file := filepath.Split(x)
		s.T(fmt.Sprintf("%q %q %q %q %q %q %q", filepath.Base(x), filepath.Dir(x), filepath.Ext(x), filepath.Clean(x), dir, file, filepath.SplitList(x)))
		local, err := filepath.Localize(x)
		s.T(fmt.Sprintf("%v %v %q %v %q %q %q", filepath.IsAbs(x), filepath.IsLocal(x), local, err, filepath.ToSlash(x), filepath.FromSlash(x), filepath.VolumeName(x)))
		s.T(fmt.Sprint(fs.ValidPath(x), os.IsPathSeparator('/')))
		s.T(os.Expand("$x ${y} $$ ${ $1a ${x", func(name string) string { return "<" + name + x + ">" }))`)
	add("filepath_two", []string{"x", "PathTexts", "y", "PathTexts"}, `
		s.T(filepath.Join(x, y) + " " + filepath.Join("", x, "", y))
		rel, err := filepath.Rel(x, y)
		s.T(fmt.Sprint(rel, err, filepath.HasPrefix(x, y)))`)
	add("filepath_match", []string{"x", "PathTexts", "y", "PathGlobs"}, `
		ok, err := filepath.Match(y, x)
		s.T(fmt.Sprint(ok, err))`)
	add("faults", []string{"fault", "Faults()"}, `
		err := fault
		s.T(fmt.Sprintf("%T %v", err, err))
		s.T(fmt.Sprint(os.IsNotExist(err), os.IsExist(err), os.IsPermission(err), os.IsTimeout(err), errors.Is(err, fs.ErrNotExist), errors.Is(err, os.ErrPermission)))
		if t, ok := err.(net.Error); ok {
			s.T(fmt.Sprint(t.Timeout(), t.Temporary()))
		}
		var in *fs.PathError
		s.T(fmt.Sprint(errors.As(err, &in), in != nil && in.Timeout(), errors.Unwrap(err)))
		s.T(fmt.Sprint(os.NewSyscallError("open", err), &os.LinkError{Op: "link", Old: "a", New: "b", Err: errors.New("x")}))`)
	add("files", []string{"x", "FileNames"}, `
		data, err := fs.ReadFile(OnShelf, x)
		s.T(fmt.Sprintf("%q %v", data, err))
		list, err := fs.ReadDir(OnShelf, x)
		s.T(fmt.Sprint(list, err))
		for _, d := range list {
			info, err := d.Info()
			s.T(fs.FormatDirEntry(d) + fs.FormatFileInfo(info) + fmt.Sprint(err, d.Type(), info.Mode()))
		}
		info, err := fs.Stat(OnShelf, x)
		s.T(fmt.Sprint(info == nil, err))
		s.T(fmt.Sprint(fs.WalkDir(OnShelf, x, func(path string, d fs.DirEntry, err error) error {
			s.T(fmt.Sprint(path, d == nil, err))
			switch {
			case err != nil && x == "":
				return nil
			case path == "b/d":
				return fs.SkipDir
			case path == "f":
				return fs.SkipAll
			}
			return err
		})))
		sub, err := fs.Sub(OnShelf, x)
		s.T(fmt.Sprint(err))
		if err == nil {
			data, err := fs.ReadFile(sub, "c.txt")
			s.T(fmt.Sprintf("%q %v", data, err))
			all, err := fs.Glob(sub, "*")
			s.T(fmt.Sprint(all, err))
		}`)
	add("files_found", []string{"x", "FileGlobs"}, `
		list, err := fs.Glob(OnShelf, x)
		s.T(fmt.Sprint(list, err))`)
	add("file_modes", []string{"i", "33"}, `
		mode := fs.FileMode(0o4755 | 1<<i>>1)
		s.T(fmt.Sprint(mode, mode.Perm(), mode.Type(), mode.IsDir(), mode.IsRegular(), uint32(mode)))`)
	add("mail", []string{"x", "Mails"}, `
		a, err := mail.ParseAddress(x)
		s.T(fmt.Sprint(a, err))
		if a != nil {
			s.T(fmt.Sprintf("%q %q", a.Name, a.Address))
		}
		list, err := mail.ParseAddressList(x)
		s.T(fmt.Sprint(list, err))
		p := mail.AddressParser{WordDecoder: &mime.WordDecoder{CharsetReader: func(name string, r io.Reader) (io.Reader, error) { return r, nil }}}
		a, err = p.Parse(x)
		s.T(fmt.Sprint(a, err))
		s.T((&mail.Address{Name: x, Address: "a b@c.d"}).String() + (&mail.Address{Address: x}).String())`)
	add("mail_dates", []string{"x", "Dates"}, `
		d, err := mail.ParseDate(x)
		s.T(fmt.Sprint(d.UTC(), err))
		_, offset := d.Zone()
		s.I(offset)`)
	add("mail_heads", []string{"x", "Heads", "i", "3"}, `
		m, err := mail.ReadMessage(&Slow{Text: x, K: []int{1, 10, 1000}[i]})
		s.T(fmt.Sprint(err))
		if err == nil {
			body, err := io.ReadAll(m.Body)
			s.T(fmt.Sprintf("%q %q %v", m.Header, body, err))
			d, err := m.Header.Date()
			s.T(fmt.Sprint(d.UTC(), err))
			list, err := m.Header.AddressList("to")
			s.T(fmt.Sprint(list, err))
		}
		r := textproto.NewReader(bufio.NewReader(strings.NewReader(x)))
		h, err := r.ReadMIMEHeader()
		s.T(fmt.Sprintf("%q %v %q %q", h, err, h.Get("a"), h.Values("A-b")))
		h.Add("x-y", "1")
		h.Set("X-Y", "2")
		h.Add("x-Y", "3")
		h.Del("A")
		s.T(fmt.Sprintf("%q", h))
		b, err := io.ReadAll(r.DotReader())
		s.T(fmt.Sprintf("%q %v", b, err))
		r = textproto.NewReader(bufio.NewReader(strings.NewReader(x)))
		code, line, err := r.ReadResponse(200)
		s.T(fmt.Sprintf("%d %q %v", code, line, err))
		r = textproto.NewReader(bufio.NewReader(strings.NewReader(x)))
		code, line, err = r.ReadCodeLine(2)
		s.T(fmt.Sprintf("%d %q %v", code, line, err))
		line, err = r.ReadContinuedLine()
		s.T(fmt.Sprintf("%q %v", line, err))
		line, err = r.ReadLine()
		s.T(fmt.Sprintf("%q %v", line, err))
		lines, err := r.ReadDotLines()
		s.T(fmt.Sprintf("%q %v", lines, err))
		s.T(textproto.CanonicalMIMEHeaderKey(x) + textproto.TrimString(x) + string(textproto.TrimBytes([]byte(x))))
		var out strings.Builder
		w := textproto.NewWriter(bufio.NewWriter(&out))
		s.T(fmt.Sprint(w.PrintfLine("%s", "a")))
		d := w.DotWriter()
		io.WriteString(d, x)
		s.T(fmt.Sprint(d.Close(), w.PrintfLine("b")) + out.String())`)
	if hasUUID {
		add("uuid", []string{"x", "Names128", "y", "Names128"}, `
		a, err := uuid.Parse(x)
		s.T(fmt.Sprint(a, err))
		b, _ := uuid.Parse(y)
		s.T(fmt.Sprint(a == b, a.Compare(b), a == uuid.Nil(), b == uuid.Max()))
		text, err := a.MarshalText()
		s.T(fmt.Sprintf("%s %v", text, err))
		var c uuid.UUID
		s.T(fmt.Sprint(c.UnmarshalText([]byte(y)), c, Caught(func() { uuid.MustParse(x) })))
		data, err := json.Marshal(map[uuid.UUID]uuid.UUID{a: b})
		s.T(fmt.Sprint(string(data), err))`)
	}
}
