//go:build goweb

package regexp

import (
	"strconv"
	"unicode/utf8"
)

// foundIn looks for a match in b from the place at on, and returns the places of the match and of
// groups-1 groups.
func foundIn(find program, longest bool, b []byte, at, groups int) []int

func (re *Regexp) Match(b []byte) bool { return foundIn(re.find, false, b, 0, 0) != nil }

func (re *Regexp) FindIndex(b []byte) []int { return foundIn(re.find, re.longest, b, 0, 1) }

func (re *Regexp) FindSubmatchIndex(b []byte) []int {
	return foundIn(re.find, re.longest, b, 0, len(re.names))
}

func (re *Regexp) FindAllIndex(b []byte, n int) [][]int { return re.all(b, n, 1) }

func (re *Regexp) FindAllSubmatchIndex(b []byte, n int) [][]int { return re.all(b, n, len(re.names)) }

func (re *Regexp) all(b []byte, n, groups int) (list [][]int) {
	for at, end := 0, -1; n != 0 && at <= len(b); {
		m := foundIn(re.find, re.longest, b, at, groups)
		if m == nil {
			break
		}
		empty := m[1] == at
		if !empty || m[0] != end { // an empty match can't follow another one directly
			list = append(list, m)
			n--
		}
		end = m[1]
		at = end
		if empty {
			_, size := utf8.DecodeRune(b[at:])
			at += max(1, size)
		}
	}
	return list
}

func (re *Regexp) Find(b []byte) []byte {
	if m := re.FindIndex(b); m != nil {
		return group(b, m, 0)
	}
	return nil
}

// group returns what the group i is in b, or nil if it is no part of the match m.
func group(b []byte, m []int, i int) []byte {
	if 2*i+1 < len(m) && m[2*i] >= 0 {
		return b[m[2*i]:m[2*i+1]:m[2*i+1]]
	}
	return nil
}

func submatches(b []byte, m []int) [][]byte {
	list := make([][]byte, len(m)/2)
	for i := range list {
		list[i] = group(b, m, i)
	}
	return list
}

func (re *Regexp) FindSubmatch(b []byte) [][]byte {
	if m := re.FindSubmatchIndex(b); m != nil {
		return submatches(b, m)
	}
	return nil
}

func (re *Regexp) FindAll(b []byte, n int) (list [][]byte) {
	for _, m := range re.FindAllIndex(b, n) {
		list = append(list, group(b, m, 0))
	}
	return list
}

func (re *Regexp) FindAllSubmatch(b []byte, n int) (list [][][]byte) {
	for _, m := range re.FindAllSubmatchIndex(b, n) {
		list = append(list, submatches(b, m))
	}
	return list
}

func (re *Regexp) ReplaceAll(src, repl []byte) []byte {
	list := parts(string(repl))
	n := 1
	if len(list) > 1 {
		n = len(re.names)
	}
	return re.replaced(src, n, func(dst []byte, m []int) []byte { return re.expand(dst, list, src, "", m) })
}

func (re *Regexp) ReplaceAllLiteral(src, repl []byte) []byte {
	return re.replaced(src, 1, func(dst []byte, m []int) []byte { return append(dst, repl...) })
}

func (re *Regexp) ReplaceAllFunc(src []byte, repl func([]byte) []byte) []byte {
	return re.replaced(src, 1, func(dst []byte, m []int) []byte { return append(dst, repl(src[m[0]:m[1]])...) })
}

// replaced calls put for each match, to add to the list what comes in its place.
func (re *Regexp) replaced(src []byte, groups int, put func(list []byte, m []int) []byte) (list []byte) {
	end := 0
	for at := 0; at <= len(src); {
		m := foundIn(re.find, re.longest, src, at, groups)
		if m == nil {
			break
		}
		list = append(list, src[end:m[0]]...)
		if m[1] > end || m[0] == 0 {
			list = put(list, m)
		}
		end = m[1]
		_, size := utf8.DecodeRune(src[at:])
		at = max(at+max(1, size), end)
	}
	return append(list, src[end:]...)
}

func (re *Regexp) Expand(dst []byte, template []byte, src []byte, match []int) []byte {
	return re.expand(dst, parts(string(template)), src, "", match)
}

func (re *Regexp) ExpandString(dst []byte, template string, src string, match []int) []byte {
	return re.expand(dst, parts(template), nil, src, match)
}

// expand adds to dst a template that parts has taken apart. The match is one in b, or in s if b is
// nil.
func (re *Regexp) expand(dst []byte, template []string, b []byte, s string, m []int) []byte {
	put := func(i int) bool {
		if 2*i+1 >= len(m) || m[2*i] < 0 {
			return false
		}
		if b != nil {
			dst = append(dst, b[m[2*i]:m[2*i+1]]...)
		} else {
			dst = append(dst, s[m[2*i]:m[2*i+1]]...)
		}
		return true
	}
	for i, x := range template {
		if i%2 == 0 {
			dst = append(dst, x...)
		} else if i, err := strconv.Atoi(x); err == nil {
			put(i)
		} else {
			for i, name := range re.names {
				if "$"+name == x && put(i) {
					break
				}
			}
		}
	}
	return dst
}
