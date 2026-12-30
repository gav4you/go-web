package values

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"unique"
)

// What the functions of packages path, html and net/url get.
var (
	Files   = sync.OnceValue(func() []string { return AllWords([]string{"/", ".", "..", "a", "é.x", "\xff"}, 4) })
	Globs   = sync.OnceValue(func() []string { return AllWords([]string{"*", "?", "[", "]", "^", "-", "a", "é", `\`, "/"}, 4) })
	Matched = []string{"", "a", "-", "é", "/", "^", "aa", "a/a", "aéa", "\xff", `\`, "a-é"}
	Escapes = sync.OnceValue(func() []string {
		return AllWords([]string{"%", "2", "f", "C", "3", "+", "a", "é", "%41", "%c3", "%a9", "%2F"}, 3)
	})
	Settings = sync.OnceValue(func() []string { return AllWords([]string{"a", "=", "&", ";", "%41", "%", "+", "é", "b=c&"}, 4) })
	Entities = sync.OnceValue(func() []string {
		return AllWords([]string{"&", "#", "x", "3", "8", "a", "amp", "lt", ";", "notit", "=", "é", "0", "D800"}, 4)
	})
)

// Links puts an address together and asks everything that package url has for it.
func Links(s *State, roll func(int) int) {
	one := func(list ...string) string { return list[roll(len(list))] }
	address := func() string {
		switch roll(20) {
		case 0:
			return one(Texts...)
		case 1:
			return one(Settings()...)
		}
		scheme := one("", "http:", "https:", "HTTP:", "mailto:", "a+b.c-1:", "1a:", ":", "é:", "a b:", "http", "postgres:")
		host := one("", "", "//", "//a", "//example.com", "//EXAMPLE.com:80", "//joe@h", "//joe:pa%20ss@h:8080", "//:@h", "//a@b@c", "//a:b:c", "//h:x", "//h:", "//[::1]", "//[::1]:80", "//[fe80::1%25en0]", "//[fe80::1%25%41]:1", "//[1.2.3.4]", "//[::1", "//::1]", "//a%20b", "//%C3%A9", "//é.x", "//a b", "//a<b", "//\x7f", "//a,b:1,c:2", "//[::1]x", "//ünï@h", "//%zz@h", "//u%2f:p%40@h", "///", "////h")
		path := one("", "/", "/a", "/a/b", "/a%2Fb/c", "a/../b", "./a:b", "a:b", "/a b", "/%zz", "/é", "/%C3%A9", "/%c3%a9", "/%61", "*", "/*", "//x", "/a;b", "/a,b", "/a/./../b/", "/(x)!$&'+=@", "/%", "/\xff", "/[a]", "/%5Ba%5D", "x@y.z", "/..", "../..//c", "?", "/a?")
		query := one("", "", "?", "?a=1", "?a=1&b=2&a=3", "?a=%zz", "?a b", "?a;b", "?é", "?%C3%A9=+", "??", "?a=b#c?d")
		fragment := one("", "", "", "#", "#a", "#a b", "#%zz", "#%41", "#é", "#a#b", "#(x)!$&'+=@", "#%28x%29", "#\xff")
		return scheme + host + path + query + fragment
	}
	ask := func(u *url.URL) {
		if u == nil {
			s.T("nil")
			return
		}
		s.Show(u.Scheme, u.Opaque, u.Host, u.Path, u.RawPath, u.ForceQuery, u.RawQuery, u.Fragment, u.RawFragment, u.OmitHost)
		s.Show(u.String(), u.Hostname(), u.Port(), u.IsAbs(), u.EscapedPath(), u.EscapedFragment(), u.RequestURI(), u.Redacted())
		s.T(fmt.Sprint(u.Query()))
		password, ok := u.User.Password()
		s.Show(u.User.String(), u.User.Username(), password, ok)
		s.Show(u.MarshalBinary())
	}
	text := address()
	u, err := url.Parse(text)
	s.Show(err)
	if e, ok := err.(*url.Error); ok {
		s.Show(e.Op, e.URL, e.Err, e.Timeout(), e.Temporary())
		var bad url.EscapeError
		s.B(errors.As(err, &bad))
		s.T(string(bad))
	}
	ask(u)
	v, err := url.ParseRequestURI(text)
	s.Show(err)
	ask(v)
	if u == nil {
		u = new(url.URL)
	}
	for range 2 {
		v, err := u.Parse(address())
		s.Show(err)
		if v != nil {
			s.T(v.String())
			s.T(v.ResolveReference(u).String())
			s.T(u.ResolveReference(v).String())
		}
	}
	elems := []string{one("", "a", "/a", "..", "a/", "../../b", "é", "%2F", "%zz", "//"), one("", "c", "/", ".", "../d", "e/")}
	s.T(u.JoinPath(elems[:roll(3)]...).String())
	s.Show(url.JoinPath(text, elems[:roll(3)]...))
	// An address that somebody has put together, or changed.
	switch roll(6) {
	case 0:
		u.Path, u.RawPath = one("", "/a/b", "a:b", "//x", "/é b", "*", "/a?b#c%"), one("", "/a%2Fb", "/%zz", "/a/b", "%")
	case 1:
		u.Host, u.Scheme = one("", "h", "h:1", "é", "a b", "[::1%25x]", "[fe80::1%en0]:1", "a%b"), one("", "https", "mailto")
	case 2:
		u.User = url.User(one("", "joe", "é", "a:b", "a@b/c?", "\xff"))
	case 3:
		u.User = url.UserPassword(one("", "joe", "a:b"), one("", "secret", "a@b/c?", "é%"))
	case 4:
		u.Opaque, u.OmitHost = one("", "//x/y", "a b", "é"), roll(2) == 0
	case 5:
		u.Fragment, u.RawFragment = one("", "a b", "é", "a%b"), one("", "a%20b", "%zz", "x")
		u.ForceQuery, u.RawQuery = roll(2) == 0, one("", "x=y", "é")
	}
	ask(u)
	w := new(url.URL)
	s.Show(w.UnmarshalBinary([]byte(address())))
	ask(w)
	s.Show(w.AppendBinary([]byte("x")))
}

// Queries works with the values behind the question mark of an address.
func Queries(s *State, roll func(int) int) {
	one := func(list ...string) string { return list[roll(len(list))] }
	key := func() string { return one("", "a", "b", "é", "a b", "&", "=", "\xff", "a+b", ";") }
	v, err := url.ParseQuery(one(Settings()...) + one(Escapes()...))
	s.Show(err)
	for range 5 {
		k := key()
		switch roll(6) {
		case 0:
			v.Set(k, one(Pieces...))
		case 1, 2:
			v.Add(k, one(Pieces...))
		case 3:
			v.Del(k)
		case 4:
			s.Show(v.Get(k), v.Has(k), len(v[k]))
		case 5:
			v = url.Values{k: nil, "x": {"1", "2"}}
		}
		s.T(v.Encode())
	}
	var none url.Values
	s.Show(none.Encode(), none.Get("a"), none.Has("a"))
	none.Del("a")
	s.T(url.InvalidHostError(key()).Error())
	s.T(url.EscapeError(key()).Error())
}

// Timed is an error that says of itself what url.Error asks for.
type Timed struct{ Late, Short bool }

func (t Timed) Error() string   { return "timed" }
func (t Timed) Timeout() bool   { return t.Late }
func (t Timed) Temporary() bool { return t.Short }

// Reasons asks errors of package url.
func Reasons(s *State, which int) {
	for i, err := range []error{errors.New("a"), Timed{true, false}, Timed{false, true}, nil, &url.Error{Op: "b", URL: "c", Err: Timed{true, true}}} {
		if i == which {
			e := &url.Error{Op: "Get", URL: "http://é \xff", Err: err}
			s.T(e.Error())
			s.Show(e.Unwrap(), e.Timeout(), e.Temporary(), errors.Is(e, err))
		}
	}
	_ = (*url.Error)(nil).Timeout()
}

// Hosts puts IP addresses together and asks everything that package netip has for them.
func Hosts(s *State, roll func(int) int) {
	one := func(list ...string) string { return list[roll(len(list))] }
	address := func() string {
		switch roll(8) {
		case 0:
			return one("", "a", "1", "1.2.3", "1.2.3.4.5", "256.1.1.1", "01.2.3.4", "1..2.3", ".1.2.3", "1.2.3.", "1.2.3.x", "é", ":", ":::", "1:2:3:4:5:6:7", "1:2:3:4:5:6:7:8:9", "1::2::3", "12345::", "g::", "::1.2.3", "1:2:3:4:5:6:7:1.2.3.4", "1.2.3.4::", "::%", "%a", "1.2.3.4%a", "::1:", ":1::")
		case 1, 2:
			return fmt.Sprintf("%d.%d.%d.%d", roll(256), roll(4)*85, roll(256), roll(256))
		case 3:
			return one("0.0.0.0", "10.1.2.3", "127.0.0.1", "169.254.1.1", "172.16.0.1", "192.168.1.1", "224.0.0.1", "224.0.1.1", "255.255.255.255", "255.255.255.254", "239.1.2.3")
		case 4:
			return one("::", "::1", "fe80::1", "fc00::", "fd12::3", "ff01::1", "ff02::1", "ff05::2", "2001:db8::", "::ffff:1.2.3.4", "::ffff:0:0", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff", "::ffff:ffff:ffff:ffff", "0:0:0:1::", "1:0:0:2:0:0:0:3", "1:0:0:2:3:0:0:4", "ABCD::00ef")
		}
		parts := make([]string, 8)
		for i := range parts {
			parts[i] = fmt.Sprintf("%x", []int{0, 0, 1, 0xffff, 0x8000, roll(1 << 16)}[roll(6)])
		}
		text := strings.Join(parts, ":")
		if roll(4) == 0 {
			i, j := roll(4), 4+roll(4)
			text = strings.Join(parts[:i], ":") + "::" + strings.Join(parts[j:], ":")
		}
		return text + one("", "", "", "%eth0", "%é", "%")
	}
	ask := func(a netip.Addr) {
		s.Show(a.String(), a.StringExpanded(), a.Zone(), a.BitLen(), a.IsValid(), a.Is4(), a.Is6(), a.Is4In6())
		s.Show(a.IsGlobalUnicast(), a.IsInterfaceLocalMulticast(), a.IsLinkLocalMulticast(), a.IsLinkLocalUnicast(), a.IsLoopback(), a.IsMulticast(), a.IsPrivate(), a.IsUnspecified())
		s.Show(a.Next().String(), a.Prev().String(), a.Unmap().String(), a.WithZone("x").String(), a.WithZone("").String())
		s.Show(a.AsSlice(), a.AppendTo([]byte("a ")))
		s.Show(a.AppendText(nil))
		s.Show(a.MarshalText())
		s.Show(a.MarshalBinary())
		s.Show(a.AppendBinary([]byte{1}))
		all := a.As16()
		s.Show(all[:], netip.AddrFrom16(all).String())
	}
	a, err := netip.ParseAddr(address())
	s.Show(err)
	if a.IsValid() || roll(5) == 0 {
		ask(a)
	}
	b, err := netip.ParseAddr(address())
	s.Show(err)
	s.Show(a.Compare(b), a.Less(b), b.Less(a), a == b, a == a.Unmap(), a.WithZone("x") == b.WithZone("x"))
	var c netip.Addr
	s.Show(c.UnmarshalText([]byte(address())))
	s.Show(c.UnmarshalBinary(slices.Concat(b.AsSlice(), []byte(one("", "", "zone")))))
	s.Show(c.String(), c == b)
	c, ok := netip.AddrFromSlice([]byte("0123456789abcdef")[:[]int{0, 3, 4, 5, 15, 16}[roll(6)]])
	s.Show(c.String(), ok)

	port := netip.AddrPortFrom(a, []uint16{0, 80, 65535}[roll(3)])
	s.Show(port.String(), port.Addr().String(), port.Port(), port.IsValid(), port.AppendTo(nil))
	s.Show(port.MarshalText())
	s.Show(port.AppendText([]byte("x")))
	s.Show(port.MarshalBinary())
	s.Show(port.AppendBinary(nil))
	for _, text := range []string{port.String(), address() + one("", ":", ":80", ":x", ":65536", ":-1", ":08"), "[" + address() + "]" + one("", ":", ":80", "x:1")} {
		p, err := netip.ParseAddrPort(text)
		s.Show(p.String(), err, p.Compare(port), p == port)
		s.Show(p.UnmarshalText([]byte(text)))
		data, _ := port.MarshalBinary()
		s.Show(p.UnmarshalBinary(data[:max(0, len(data)-roll(3))]))
		s.Show(p.String())
	}

	bits := []int{-1, 0, 1, 7, 8, 9, 24, 31, 32, 33, 64, 65, 127, 128, 129}[roll(15)]
	n, err := a.Prefix(bits)
	s.Show(n.String(), err)
	n = netip.PrefixFrom(a, bits)
	s.Show(n.String(), n.Addr().String(), n.Bits(), n.IsValid(), n.IsSingleIP(), n.Masked().String(), n.Contains(b), n.Contains(a), n.Contains(a.Next()), n.AppendTo(nil))
	s.Show(n.MarshalText())
	s.Show(n.AppendText(nil))
	s.Show(n.MarshalBinary())
	s.Show(n.AppendBinary([]byte{2}))
	for _, text := range []string{n.String(), address() + one("", "/", "/0", "/8", "/32", "/33", "/08", "/-1", "/+1", "/x", "/128", "/129", "/8/8")} {
		p, err := netip.ParsePrefix(text)
		s.Show(p.String(), err, p.Overlaps(n), n.Overlaps(p), p.Compare(n), p == n)
		s.Show(p.UnmarshalText([]byte(text)))
		data, _ := n.MarshalBinary()
		s.Show(p.UnmarshalBinary(data[:max(0, len(data)-roll(3))]))
		s.Show(p.String())
	}
	switch text := address(); roll(4) {
	case 0:
		s.T(netip.MustParseAddr(text).String())
	case 1:
		s.T(netip.MustParseAddrPort(text + ":80").String())
	case 2:
		s.T(netip.MustParsePrefix(text + "/8").String())
	}
	four := a.As4() // this stops for a long one
	s.Show(four[:], netip.AddrFrom4(four).String())
}

// Handles has handles of package unique, and what netip gives without asking for anything.
func Handles(s *State) {
	for _, a := range []netip.Addr{netip.IPv4Unspecified(), netip.IPv6LinkLocalAllNodes(), netip.IPv6LinkLocalAllRouters(), netip.IPv6Loopback(), netip.IPv6Unspecified(), {}} {
		s.Show(a.String(), a == netip.Addr{})
	}
	x, y := unique.Make("ab"), unique.Make(strings.Join([]string{"a", "b"}, ""))
	s.Show(x == y, x.Value(), x == unique.Make("a"), x == unique.Handle[string]{})
	p := new(int)
	s.Show(unique.Make(p) == unique.Make(p), unique.Make(p) == unique.Make(new(int)), unique.Make[any](1) == unique.Make[any]("1"), unique.Make[any](1) == unique.Make[any](1))
	z := unique.Make(struct {
		A int
		B string
	}{1, "b"})
	s.Show(z.Value().A, z.Value().B, z == unique.Make(z.Value()))
	var none unique.Handle[string]
	s.B(none == unique.Handle[string]{})
	s.T(none.Value())
}
