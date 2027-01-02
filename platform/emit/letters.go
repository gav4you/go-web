package emit

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Every browser has the letters of its own version of Unicode, and turns some of them into
// two when it changes their case. Go never does. So only ASCII is left to the browser, and
// all other letters come from tables of Go, written as numbers in a short text.
func init() {
	addPieces(map[string]string{
		// $numbers reads what digits has written.
		"$numbers": `const $numbers=t=>{const l=[];let k=0;for(const c of t){const x=parseInt(c,36);k=k*18+x%18;if(x<18){l.push(k);k=0}}return l}`,

		// $cases makes a function out of what changes has written. f has the letters that aren't
		// in the table.
		"$cases":  `const $cases=(t,f=r=>r)=>{let m;return r=>{if(!m){m=new Map;const v=$numbers(t);for(let i=0,c=0;i<v.length;i+=3){c+=v[i];for(let n=v[i+1];;c+=1+n%2){m.set(c,c+(v[i+2]%2?-1:1)*(v[i+2]>>1));if((n-=2)<2)break}}}return m.get(r)??f(r)}}`,
		"$lower":  `const $lower=$cases("` + changes(unicode.ToLower, nil) + `")`,
		"$upper":  `const $upper=$cases("` + changes(unicode.ToUpper, nil) + `")`,
		"$title":  `const $title=$cases("` + changes(unicode.ToTitle, unicode.ToUpper) + `",$upper)`,
		"$folded": `const $folded=$cases("` + changes(folded, unicode.ToLower) + `",$lower)`,

		"$recased":   `const $recased=(s,f)=>[...s].map(c=>String.fromCodePoint(f(c.codePointAt(0)))).join("")`,
		"$ToLower":   `const $ToLower=s=>$ascii(s)?s.toLowerCase():$recased(s,$lower)`,
		"$ToUpper":   `const $ToUpper=s=>$ascii(s)?s.toUpperCase():$recased(s,$upper)`,
		"$EqualFold": `const $EqualFold=(s,t)=>{const f=s=>$ascii(s)?s.toLowerCase():$recased(s,$folded);return s==t||f(s)==f(t)}`,

		// $IsPrint only reads its table when there is a letter outside of Latin-1.
		"$IsPrint": `const $IsPrint=(()=>{let t;return p=>{if(p<161)return p>31&&p<127;if(!t){let n=161;t=$numbers("` + printable() + `").map(k=>n+=k)}let i=0,j=t.length;while(i<j){const m=i+j>>1;t[m]>p?j=m:i=m+1}return i%2==0}})()`,
		"$broad":   `const $broad=r=>/\p{Zs}/u.test($rune(r))`,

		// $ranges makes a unicode.RangeTable, see table.
		"$ranges": `const $ranges=(t,n)=>{const a=[],b=[],v=$numbers(t);for(let i=0,c=0;i<v.length;){const Lo=c+v[i++],k=v[i++],Stride=k%2?v[i++]:1;c=Lo+(k>>1)*Stride;(c>65535?b:a).push({Lo,Hi:c,Stride})}return{R16:$list(a),R32:$list(b),LatinOffset:n}}`,
	})
}

// lettered are the pieces that have a table of goweb, and not of the Go that is installed.
var lettered = map[string]bool{"$lower": true, "$upper": true, "$title": true, "$folded": true, "$IsPrint": true}

// digits writes a number with base 18. All of its digits but the last one have 18 more, so
// that nothing has to stand between two numbers.
func digits(n int) string {
	const all = "0123456789abcdefghijklmnopqrstuvwxyz"
	out := []byte{all[n%18]}
	for n /= 18; n > 0; n /= 18 {
		out = append(out, all[18+n%18])
	}
	slices.Reverse(out)
	return string(out)
}

// printable lists where the letters that Go can print begin and end, after the first 161:
// how far each place is from the one before.
func printable() string {
	const first = 161
	var out strings.Builder
	last, on := rune(first), true
	for r := rune(first); r <= unicode.MaxRune; r++ {
		if strconv.IsPrint(r) != on {
			out.WriteString(digits(int(r - last)))
			last, on = r, !on
		}
	}
	return out.String()
}

// changes lists what f does with the letters that than, if it isn't nil, changes in another
// way. There are three numbers for each run of letters that f changes by the same amount:
// how far it is from the last letter of the run before, twice the number of letters plus one
// if only every second one belongs to it, and twice the amount, plus one if it is negative.
func changes(f, than func(rune) rune) string {
	if than == nil {
		than = func(r rune) rune { return r }
	}
	type run struct{ from, letters, step, by int }
	var runs []run
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if f(r) == than(r) {
			continue
		}
		c, by := int(r), int(f(r)-r)
		if len(runs) > 0 {
			r := &runs[len(runs)-1]
			gap := c - r.from - (r.letters-1)*r.step
			if by == r.by && (gap == r.step || r.letters == 1 && gap == 2) {
				r.letters++
				r.step = gap
				continue
			}
		}
		runs = append(runs, run{c, 1, 1, by})
	}
	var out strings.Builder
	last := 0
	for _, r := range runs {
		by := 2 * r.by
		if by < 0 {
			by = 1 - by
		}
		for _, n := range []int{r.from - last, 2*r.letters + r.step - 1, by} {
			out.WriteString(digits(n))
		}
		last = r.from + (r.letters-1)*r.step
	}
	return out.String()
}

// folded returns the letter that stands for all that strings.EqualFold takes for the same
// as r.
func folded(r rune) rune {
	least := r
	all := []rune{r}
	for s := unicode.SimpleFold(r); s != r; s = unicode.SimpleFold(s) {
		least = min(least, s)
		all = append(all, s)
	}
	if l := unicode.ToLower(least); slices.Contains(all, l) {
		return l
	}
	return least
}

// table returns a short form of a table of letters in package unicode, or "" if e is
// something else.
func (b *builder) table(d *decl, p *pkg, e ast.Expr) string {
	x, ok := e.(*ast.UnaryExpr)
	if !ok || p.path != "unicode" || b.prog.lib[p.path] != p {
		return ""
	}
	list, ok := x.X.(*ast.CompositeLit)
	if n, named := p.info.TypeOf(x.X).(*types.Named); !ok || !named || n.Obj().Name() != "RangeTable" {
		return ""
	}
	number := func(e ast.Expr) int {
		n, ok := constant.Int64Val(constant.ToInt(p.info.Types[e].Value))
		if !ok {
			return -1
		}
		return int(n)
	}
	var out strings.Builder
	latin, last := 0, 0
	for _, e := range list.Elts {
		field := e.(*ast.KeyValueExpr)
		name := field.Key.(*ast.Ident).Name
		if name == "LatinOffset" {
			latin = number(field.Value)
			continue
		}
		for _, e := range field.Value.(*ast.CompositeLit).Elts {
			r := e.(*ast.CompositeLit).Elts
			lo, hi, stride := number(r[0]), number(r[1]), number(r[2])
			if lo < last || hi < lo || stride < 1 || (hi-lo)%stride != 0 || (name == "R16") != (hi <= 0xffff) {
				return "" // $ranges would make another table of this
			}
			out.WriteString(digits(lo - last))
			n := 2 * ((hi - lo) / stride)
			if stride == 1 {
				out.WriteString(digits(n))
			} else {
				out.WriteString(digits(n+1) + digits(stride))
			}
			last = hi
		}
	}
	return b.use(d, "$ranges") + `("` + out.String() + `",` + strconv.Itoa(latin) + ")"
}
