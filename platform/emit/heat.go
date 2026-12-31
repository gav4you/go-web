package emit

import (
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Some pieces of the runtime have a second form, which is quicker in what runs often. It is
// larger, or stands beside the usual one, so only pages that calculate get it.

// firstForm has the first form of each second one.
var firstForm = map[string]string{
	// Operations with 64 bits. The second form is for numbers that are small most of the time.
	"$plus": "$add", "$minus": "$dif", "$times": "$mul",
	// Reading and storing a number in a list. The second form is the same code at another
	// place. An engine that has seen lists of numbers and of something else at one place puts
	// each fraction that it reads there into a box, and Chrome turns a list of fractions into
	// one of boxes when it stores something there.
	"$atInt": "$at", "$setInt": "$set", "$aatInt": "$aat", "$asetInt": "$aset",
	"$atFloat": "$at", "$setFloat": "$set", "$aatFloat": "$aat", "$asetFloat": "$aset",
}

func init() {
	addPieces(map[string]string{
		"$plus":  `const $plus=(a,b,u)=>{let n;return typeof a=="number"&&typeof b=="number"&&((n=a+b)|0)===n?n:$far(0,n,a,b,u)}`,
		"$minus": `const $minus=(a,b)=>{let n;return typeof a=="number"&&typeof b=="number"&&((n=a-b)|0)===n?n:$far(1,n,a,b)}`,
		// n can be -0 here.
		"$times": `const $times=(a,b,u)=>{let n;return typeof a=="number"&&typeof b=="number"&&((n=a*b)|0)===n?n|0:$far(2,n,a,b,u)}`,
		// $far has the results with more than 32 bits. In the three above, this would make a loop
		// slower in Firefox that never comes here. n is undefined if a or b lies beyond 2⁵³.
		"$far": `const $far=(k,n,a,b,u)=>n<=9007199254740991&&n>=-9007199254740991?n:$big(k,a,b,u)`,
	})
	for second, first := range firstForm {
		if runtime[second] == "" {
			addPieces(map[string]string{second: strings.Replace(runtime[first], first, second, 1)})
		}
	}
}

// often stands for the piece that second is a form of. warm chooses the form, and gets the
// number of loops around this place.
func (f *fn) often(second string) string {
	return "\x01" + second[1:] + " " + strconv.Itoa(min(f.loops(), 9)) + "\x01"
}

// The number of a line stands between two \x01, too, see lines.go.
var formMark = regexp.MustCompile("\x01([a-zA-Z]+) ([0-9])\x01")

// loops returns how many loops are around the current code. A function in the code counts
// as one if it is there to be called again and again.
func (f *fn) loops() int {
	n := 0
	for _, a := range f.around {
		if a != nil && a.loop {
			n++
		}
	}
	for _, at := range f.starts {
		if f.ranges().often[at] {
			n++
		}
	}
	return n
}

// step translates an operation with 64 bits that needs help.
func (f *fn) step(op token.Token, k intKind, l, r js) js {
	second := map[token.Token]string{token.ADD: "$plus", token.SUB: "$minus", token.MUL: "$times"}[op]
	if second == "" || op == token.SUB && !k.signed {
		return f.wide(wideOps[op], k, l, r)
	}
	return call(f.often(second) + f.wide("", k, l, r).s)
}

// accessor returns the function name for t, a slice or an array: one of the four that read
// and store elements.
func (f *fn) accessor(name string, t types.Type) string {
	if classOf(t) == pointer {
		t = pointee(t)
	}
	switch classOf(inner(t)) {
	case integer:
		return f.often(name + "Int")
	case floating:
		return f.often(name + "Float")
	}
	return f.use(name)
}

// warm chooses the form of each piece. In a page, the second one is for loops in loops, so
// that a page that only adds up a few prices doesn't get larger. Go's library has such loops
// everywhere, and only gets the forms that the page's own code brings along. A job is there to
// calculate, so all of its loops count, and also functions that they call.
func (b *builder) warm(job bool) {
	need := 2
	if job {
		need = 1
		for more := true; more; {
			more = false
			for _, d := range b.decls {
				for r, n := range d.loops {
					if d.heat+n > 0 && r.heat == 0 {
						r.heat, more = 1, true
					}
				}
			}
		}
	}
	library := func(d *decl) bool { return d.pkg != nil && b.prog.lib[d.pkg.path] == d.pkg }
	// read returns the second form that m stands for, whether it is one for lists, and whether
	// it runs often.
	read := func(d *decl, m string) (second string, list, hot bool) {
		x := formMark.FindStringSubmatch(m)
		return "$" + x[1], strings.HasSuffix(x[1], "Int") || strings.HasSuffix(x[1], "Float"), d.heat+int(x[2][0]-'0') >= need
	}
	lists := job // Numbers are apart from the rest at all places or at none.
	for _, d := range b.decls {
		for _, m := range formMark.FindAllString(d.code+d.value, -1) {
			_, list, hot := read(d, m)
			lists = lists || list && hot && !library(d)
		}
	}
	for _, last := range []bool{false, true} {
		for _, d := range slices.Clone(b.decls) {
			if library(d) != last {
				continue
			}
			b.now = d.pos
			for _, code := range []*string{&d.code, &d.value} {
				*code = formMark.ReplaceAllStringFunc(*code, func(m string) string {
					second, list, hot := read(d, m)
					if list && lists || !list && hot && (job || !last || b.byKey[second] != nil) {
						return b.use(d, second)
					}
					return b.use(d, firstForm[second])
				})
			}
		}
	}
	change := func(all map[string][]string) {
		for name, edits := range all {
			if d := b.byKey[name]; d != nil {
				d.code = strings.NewReplacer(edits...).Replace(d.code)
			}
		}
	}
	if lists {
		change(apart)
	}
	if job {
		change(jobEdits)
	}
}

// jobEdits has quicker code for what pages hardly ever do.
var jobEdits = map[string][]string{
	"$wrap": {"const x=Number(n);return Number.isSafeInteger(x)?x:n", "return n>9007199254740991n||n<-9007199254740991n?n:Number(n)"},
}

// apart changes other pieces that make a list or store something in one, so that they keep
// numbers apart from the rest, too.
var apart = map[string][]string{
	"$fill":   {"const a=[];", "const a=[],b=[];if(n&&z()===0){for(let i=0;i<n;i++)b[i]=0;return b}"},
	"$append": {":s.a[k]=v[i]", ":k<s.a.length?s.a[k]=v[i]:s.a.push(v[i])"},
}
