package emit

import (
	"go/token"
	"go/types"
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

// A heat says what runs often in a page or a job. The first round of the translation finds that
// out, and the second one needs it.
type heat struct {
	job    bool
	of     map[types.Object]int // how many loops are around the calls of a function, up to most
	second map[string]bool      // the second forms that are worth it
	lists  bool                 // whether those for lists are
}

// most is the number of loops around code that is as hot as it gets.
const most = 3

// enough reports whether code runs so often that second forms are worth it. outside is the number
// of loops around the calls of its function, and inside that of the loops around it in there.
//
// A job is there to calculate, so all of its loops count. In a page, most loops are for a few
// rows, and so are the functions that they call. So it takes a loop in a loop, or one more with
// calls in between.
func enough(job bool, outside, inside int) bool {
	if job {
		return outside+inside >= 1
	}
	return inside >= 2 || outside+inside >= 3
}

// often returns the piece that second is a form of, or second itself where that is worth it.
func (f *fn) often(second string) string {
	f.wish(second)
	h := f.b.heat
	if h != nil && (listForm(second) && h.lists || !listForm(second) && h.second[second] && enough(h.job, f.d.heat, f.loops())) {
		return f.use(second)
	}
	return f.use(firstForm[second])
}

// listForm reports whether a second form is for lists. Numbers are apart from the rest at all
// places or at none.
func listForm(second string) bool {
	return strings.HasSuffix(second, "Int") || strings.HasSuffix(second, "Float")
}

// wish notes that the code at this place could have a second form, or "" for code in place of a
// call.
func (f *fn) wish(second string) { f.wished(second, f.loops()) }

// wished notes that for a place with that many loops around it.
func (f *fn) wished(second string, loops int) {
	if n, ok := f.d.wishes[second]; !ok || n < loops {
		f.d.wishes[second] = loops
	}
}

// hot reports whether the current code runs so often that it is worth to have what small pieces
// do in place of calls.
func (f *fn) hot() bool {
	f.wish("")
	return f.busy(f.loops())
}

// busy is hot for code with that many loops around it in the function. Go's library and package web
// have loops in loops everywhere. In a page, they stay as they are, since most pages use little
// of them.
func (f *fn) busy(loops int) bool {
	switch h := f.b.heat; {
	case h == nil:
		return false
	case h.job:
		return f.d.heat+loops >= 2
	default:
		return enough(false, f.d.heat, loops) && !f.b.library(f.d)
	}
}

// library reports whether d is a part of Go's library, or of package web.
func (b *builder) library(d *decl) bool {
	return d.pkg != nil && (b.prog.lib[d.pkg.path] == d.pkg || strings.HasPrefix(d.pkg.path+"/", WebPath+"/"))
}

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

// warm returns what runs often in the code of b, or nil if nothing there is worth another round.
func (b *builder) warm(job bool) *heat {
	h := &heat{job: job, of: map[types.Object]int{}, second: map[string]bool{}, lists: job}
	for more := true; more; {
		more = false
		for _, d := range b.decls {
			for r, n := range d.loops {
				if r != d { // a function that calls itself does it in one more loop, but only once
					n += d.heat
				}
				if n = min(n, most); n > r.heat {
					r.heat, more = n, true
				}
			}
		}
	}
	for o, d := range b.byObj {
		h.of[o] = d.heat
	}
	found := false
	for _, d := range b.decls {
		for second, n := range d.wishes {
			// A library only gets the forms that the page's own code brings along.
			if !enough(job, d.heat, n) || !job && b.library(d) {
				continue
			}
			found = true
			h.second[second] = true
			h.lists = h.lists || listForm(second)
		}
	}
	if !found {
		return nil
	}
	return h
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

// edited returns the code of a piece as it is where something runs often.
func (h *heat) edited(name, code string) string {
	if h != nil && h.lists && apart[name] != nil {
		code = strings.NewReplacer(apart[name]...).Replace(code)
	}
	if h != nil && h.job && jobEdits[name] != nil {
		code = strings.NewReplacer(jobEdits[name]...).Replace(code)
	}
	return code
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
