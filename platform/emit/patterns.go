package emit

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Patterns of package regexp.
//
// Nearly all patterns stand in the code as constants. Go's own regexp/syntax reads them here, when
// the page is built, so that the page doesn't need the 2,000 lines that do so. What it gets is
// the program that Go's regexp would run, as a list of
//
//   - texts: one letter of a class. The text has the first and the last letter of each part of the
//     class, in their order. A part without a last one goes on to the end of Unicode,
//   - pairs [x,y]: go on x places further in the list, or y if that leads to nothing,
//   - numbers from 2 on: note the place in the text, as the beginning or the end of a group,
//   - numbers below 0: only go on if a condition is true, see conditions,
//   - and 0: a match.
//
// $seek runs it as Go's regexp does without its shortcuts: it follows all ways at once, letter by
// letter. So it takes a time that only grows with the text, also where the browser's own RegExp
// would take forever, and finds the same of several matches as Go.
func init() {
	addPieces(map[string]string{
		// $seek looks for the first match in s from the place i on, and gives the places of the
		// match and its groups, as many numbers as k says, or null. For l, see Regexp.Longest. m and
		// e are the match and its end, a and c the letters before and behind i, and v says for each part
		// of the program at which place it was reached last. The ways that are open come in the order in
		// which Go prefers them. While none is, p.r finds the next place where one can begin, see ahead.
		"$seek": `const $seek=(p,l,s,i,k)=>{const v=Array(p.length),w=[];let q=[],m=null,e;for(;;){if(p.r&&!m&&!q[0]){p.r.lastIndex=i;const x=p.r.exec(s);if(!x)return x;i=x.index}const a=i?s.charCodeAt(i-1):-1,c=s.codePointAt(i)??-1,n=[];if(!m)q.push(0,[i]);all:for(let j=0;j<q.length;j+=2){let x=q[j],h=q[j+1];for(;;){if(!m||m[0]>=h[0])for(;v[x]!==i;x++){v[x]=i;const o=p[x];if(o.e){$within(o.e,c)&&n.push(x+1,h);break}if(o.length){w.push(h,x+o[1]);x+=o[0]-1}else if(o>0){if(o<k){h=h.slice();h[o]=i}}else if(o<0){const t=o%2?a:c;if(!(o>-5?t<0||o<-2&&t==10:$wordy(a)==$wordy(c)^o>-6))break}else{if(!l||!m||e<i){m=h;e=i}if(l)break;w.length=0;break all}}if(!w.length)break;x=w.pop();h=w.pop()}}if(c<0||m&&!k||!n.length&&(m||p[0]==-1))return m&&[m[0],e,...m.slice(2)];q=n;i+=c>65535?2:1}}`,
		// $within reports whether the letter c is in a class.
		"$within": `const $within=(e,c)=>{let i=0,j=e.length;while(i<j){const m=i+j>>1;e[m]<c?i=m+1:j=m}return i&1||e[i]==c}`,
		"$wordy":  `const $wordy=c=>c>47&&c<58||c>64&&c<91||c==95||c>96&&c<123`,
		// $program makes a program out of what program writes, and the next three what
		// library/regexp/compile.go has.
		"$program":  `const $program=(l,r)=>Object.assign(l.map(o=>typeof o=="string"?{e:[...o].map(c=>c.codePointAt(0))}:o),{r:r&&RegExp(r,"gm")})`,
		"$oneOf":    `const $oneOf=e=>({e:$items(e)})`,
		"$ways":     `const $ways=(x,y)=>[x,y]`,
		"$note":     `const $note=n=>n`,
		"$together": `const $together=(l,r)=>$program($items(l),r)`,

		// $matches gives the first n matches as Go's FindAll does: one that is empty can't come
		// directly behind another one.
		"$matches": `const $matches=function*(p,l,s,n,k){let e=-1;for(let i=0;n&&i<=s.length;){const m=$seek(p,l,s,i,k);if(!m)return;const t=m[1]==i;if(!t||m[0]!=e){n--;yield m}e=m[1];i=t?i+(s.codePointAt(i)>65535?2:1):e}}`,
		// $grown is a list to which its elements were appended one by one.
		"$grown": `const $grown=(a,z)=>{let c=0;while(c<a.length)c=$room(c+1,c,z);return c?new $Slice(a,0,a.length,c,1):$nil}`,

		"$matched":        `const $matched=(p,s)=>!!$seek(p,0,s,0,0)`,
		"$foundText":      `const $foundText=(p,l,s)=>{const m=$seek(p,l,s,0,2);return m?s.slice(m[0],m[1]):""}`,
		"$foundTexts":     `const $foundTexts=(p,l,s,n)=>$grown([...$matches(p,l,s,n,2)].map(m=>s.slice(m[0],m[1])),-16)`,
		"$textsOf":        `const $textsOf=(s,m,k)=>$list([...Array(k)].map((_,i)=>m[i+=i]>=0?s.slice(m[i],m[i+1]):""))`,
		"$foundGroups":    `const $foundGroups=(p,l,s,k)=>{const m=$seek(p,l,s,0,2*k);return m?$textsOf(s,m,k):$nil}`,
		"$foundAllGroups": `const $foundAllGroups=(p,l,s,k,n)=>$grown([...$matches(p,l,s,n,2*k)].map(m=>$textsOf(s,m,k)),-24)`,
		// $tally counts in bytes. It gets one match after the other, so it only goes through the text once.
		"$tally":          `const $tally=(s,k)=>{let i=0,b=0;return m=>{b+=$byteLen(s.slice(i,i=m[0]));return $wide([...Array(2*k)].map((_,j)=>m[j]>=0?b+$byteLen(s.slice(i,m[j])):-1),8)}}`,
		"$foundPlaces":    `const $foundPlaces=(p,l,s,k)=>{const m=$seek(p,l,s,0,2*k);return m?$tally(s,k)(m):$nil}`,
		"$foundAllPlaces": `const $foundAllPlaces=(p,l,s,k,n)=>$grown([...$matches(p,l,s,n,2*k)].map($tally(s,k)),-24)`,
		// $splitAt gets n as Split does. e says whether the pattern is empty.
		"$splitAt": `const $splitAt=(p,l,s,n,e)=>{if(!n)return $nil;if(!s&&!e)return $list([""]);const a=[...$matches(p,l,s,n,2)],r=[];let b=0,z=0;for(const m of a){if(n>0&&r.length+1>=n)break;z=m[0];if(m[1])r.push(s.slice(b,z));b=m[1]}if(z!=s.length)r.push(s.slice(b));const c=a.length;return r.length>c?new $Slice(r,0,r.length,$room(r.length,c,-16),1):new $Slice(r,0,r.length,c)}`,
		// $filled gets a template as parts makes it. g are the names of the groups.
		"$filled":    `const $filled=(p,l,s,f,g)=>{f=$items(f);g=f[1]?$items(g):[0];let t="",e=0;for(const m of $matches(p,l,s,-1,2*g.length)){t+=s.slice(e,m[0]);f.forEach((x,i)=>{if(i%2){i=2*g.findIndex((n,i)=>(i==x||"$"+n==x)&&m[2*i]>=0);x=i<0?"":s.slice(m[i],m[i+1])}t+=x});e=m[1]}return t+s.slice(e)}`,
		"$foundNext": `const $foundNext=(p,l,s,i)=>{const m=i>s.length?null:$seek(p,l,s,i,2);if(!m)return $nil;m[2]=Math.max(m[1],i+(s.codePointAt(i)>65535?2:1));return $list(m)}`,
		"$QuoteMeta": `const $QuoteMeta=s=>s.replace(/[\\.+*?()|[\]{}^$]/g,"\\$&")`,

		"$foundIn": `const $foundIn=(p,l,b,i,k)=>{const m=$seekBytes(p,l,b,i,2*k);return m?$wide([...Array(2*k)].map((_,j)=>m[j]??-1),8):$nil}`,
	})
	// $seekBytes looks into a list of bytes, and counts in them.
	runtime["$seekBytes"] = strings.Replace(edited("$seek",
		"if(p.r&&!m&&!q[0]){p.r.lastIndex=i;const x=p.r.exec(s);if(!x)return x;i=x.index}const a=i?s.charCodeAt(i-1):-1,c=s.codePointAt(i)??-1,",
		"let c=i<s.n?s.a[s.o+i]:-1,z=1;if(c>127)[c,z]=$go{unicode/utf8.DecodeRune}(new $Slice(s.a,s.o+i,s.n-i,s.n-i));const a=i?s.a[s.o+i-1]:-1,",
		"c>65535?2:1", "z"), "$seek", "$seekBytes", 1)
	// To Go, a byte that is no letter is U+FFFD.
	looseEdits["$seek"] = []string{"const a=i?s.charCodeAt(i-1):-1,c=s.codePointAt(i)??-1,", "let c=s.codePointAt(i)??-1;if(c>>10==55)c=65533;const a=i?s.charCodeAt(i-1):-1,"}
	looseEdits["$filled"] = []string{"return t+s.slice(e)", "return $knit(t+s.slice(e))"}
}

// pattern translates the functions of package regexp that take a pattern, if that is a constant.
func (f *fn) pattern(x *ast.CallExpr, callee *types.Func) (js, bool) {
	mode, longest := syntax.Perl, false
	switch callee.Name() {
	case "CompilePOSIX", "MustCompilePOSIX":
		mode, longest = syntax.POSIX, true
	case "Compile", "MustCompile", "MatchString", "Match":
	default:
		return js{}, false
	}
	value := f.p.info.Types[x.Args[0]].Value
	if value == nil {
		return js{}, false
	}
	expr := constant.StringVal(value)
	do := func(name string, args ...string) js {
		own := f.b.prog.libraryFunction("regexp." + name)
		return f.await(own, call(f.ref(f.b.function(own))+"("+strings.Join(args, ",")+")"))
	}
	re, err := syntax.Parse(expr, mode)
	var names []string
	var prog *syntax.Prog
	if err == nil {
		names = re.CapNames()
		prog, err = syntax.Compile(re.Simplify())
	}
	if err != nil {
		wrong, ok := err.(*syntax.Error)
		if !ok || strings.HasPrefix(callee.Name(), "Must") {
			f.b.fail(x.Args[0].Pos(), "%v", err)
			return js{"null", precCall}, true
		}
		code := do("wrong", f.quoted(wrong.Code.String()).s, f.quoted(wrong.Expr).s).at(precAssign)
		if strings.HasPrefix(callee.Name(), "Compile") {
			return do("notCompiled", code), true
		}
		return do("notMatched", code), true
	}
	find := f.use("$program") + "(" + program(prog) + ")"
	switch callee.Name() {
	case "MatchString":
		return do("matchedText", find, f.value(x.Args[1], types.Typ[types.String])), true
	case "Match":
		return do("matchedBytes", find, f.value(x.Args[1], types.NewSlice(types.Typ[types.Byte]))), true
	}
	made := do("known", f.quoted(expr).s, find, strconv.Itoa(len(names)), strconv.FormatBool(longest))
	if strings.Join(names, "") != "" {
		for i, name := range names {
			names[i] = quote(name)
		}
		made = do("named", f.quoted(expr).s, find, f.use("$list")+"(["+strings.Join(names, ",")+"])", strconv.FormatBool(longest))
	}
	if strings.HasPrefix(callee.Name(), "Compile") {
		made = do("compiled", made.at(precAssign))
	}
	return made, true
}

// template translates the arguments of ReplaceAllString if the second one is a constant. The
// function that takes them gets it as library/regexp has it. That spares the page the tables
// that say what a letter is.
func (f *fn) template(x *ast.CallExpr, callee *types.Func) (*types.Func, string) {
	if callee.FullName() != "(*regexp.Regexp).ReplaceAllString" || len(x.Args) != 2 {
		return nil, ""
	}
	value := f.p.info.Types[x.Args[1]].Value
	if value == nil {
		return nil, ""
	}
	fill, _, _ := types.LookupFieldOrMethod(callee.Signature().Recv().Type(), true, callee.Pkg(), "fill")
	var list []string
	for _, s := range parts(constant.StringVal(value)) {
		list = append(list, f.quoted(s).s)
	}
	return fill.(*types.Func), f.value(x.Args[0], types.Typ[types.String]) + "," + f.use("$list") + "([" + strings.Join(list, ",") + "])"
}

// parts takes a template apart, as the function of the same name in library/regexp does.
func parts(template string) []string {
	list := []string{""}
	for {
		text, rest, found := strings.Cut(template, "$")
		list[len(list)-1] += text
		if !found {
			return list
		}
		if after, ok := strings.CutPrefix(rest, "$"); ok {
			list[len(list)-1] += "$"
			template = after
			continue
		}
		name := groupName.FindStringSubmatch(rest)
		if name == nil {
			list[len(list)-1] += "$"
			template = rest
			continue
		}
		template = rest[len(name[0]):]
		group := name[1] + name[2]
		if !groupNumber.MatchString(group) {
			group = "$" + group
		}
		list = append(list, group, "")
	}
}

var (
	groupName   = regexp.MustCompile(`^(?:\{([\pL\p{Nd}_]+)\}|([\pL\p{Nd}_]+))`)
	groupNumber = regexp.MustCompile(`^(?:0|[1-9][0-9]{0,8})$`)
)

// conditions are those of Go's regexp in the order in which $seek has them. The first one is -1.
var conditions = []syntax.EmptyOp{
	syntax.EmptyBeginText, syntax.EmptyEndText, syntax.EmptyBeginLine, syntax.EmptyEndLine,
	syntax.EmptyWordBoundary, syntax.EmptyNoWordBoundary,
}

// program returns a pattern as $program takes it.
func program(p *syntax.Prog) string {
	var list []string
	place := map[uint32]int{} // of an instruction in list
	pairs := map[int][2]uint32{}
	// next leaves out what does nothing.
	next := func(pc uint32) uint32 {
		for p.Inst[pc].Op == syntax.InstNop {
			pc = p.Inst[pc].Out
		}
		return pc
	}
	pair := func(x, y uint32) {
		pairs[len(list)] = [2]uint32{x, y}
		list = append(list, "")
	}
	// The first of two ways comes right behind them, so that hardly any other jumps are needed.
	for later := []uint32{next(uint32(p.Start))}; len(later) > 0; {
		pc := later[len(later)-1]
		later = later[:len(later)-1]
		if _, ok := place[pc]; ok {
			continue
		}
		for {
			in := p.Inst[pc]
			alt := in.Op == syntax.InstAlt || in.Op == syntax.InstAltMatch
			_, again := place[pc]
			if again && alt { // where a loop goes on, it can as well do here
				pair(next(in.Out), next(in.Arg))
				break
			} else if again && in.Op != syntax.InstMatch {
				pair(pc, pc)
				break
			}
			if !again {
				place[pc] = len(list)
			}
			if in.Op == syntax.InstMatch {
				list = append(list, "0")
				break
			}
			switch in.Op {
			case syntax.InstFail:
				list = append(list, `""`)
			case syntax.InstCapture:
				list = append(list, strconv.Itoa(int(in.Arg)))
			case syntax.InstEmptyWidth:
				list = append(list, strconv.Itoa(^slices.Index(conditions, syntax.EmptyOp(in.Arg))))
			case syntax.InstRuneAny:
				list = append(list, classText([]rune{0, unicode.MaxRune}))
			case syntax.InstRuneAnyNotNL:
				list = append(list, classText([]rune{0, '\n' - 1, '\n' + 1, unicode.MaxRune}))
			case syntax.InstRune, syntax.InstRune1:
				list = append(list, classText(letters(&in)))
			}
			if in.Op == syntax.InstFail {
				break
			}
			out := next(in.Out)
			if alt {
				arg := next(in.Arg)
				pair(out, arg)
				if _, ok := place[out]; ok {
					out = arg
				} else {
					later = append(later, arg)
				}
			}
			pc = out
		}
	}
	for at, to := range pairs {
		list[at] = "[" + strconv.Itoa(place[to[0]]-at) + "," + strconv.Itoa(place[to[1]]-at) + "]"
	}
	if p.StartCond()&syntax.EmptyBeginText != 0 && list[0] != "-1" { // here $seek looks for it
		list = slices.Insert(list, 0, "-1")
	}
	code := "[" + strings.Join(list, ",") + "]"
	if next := ahead(p); next != "" {
		code += "," + quote(next)
	}
	return code
}

// ahead returns a pattern for the browser that finds the next place where a match can begin, or
// nothing where that wouldn't help. It may find other places, too, but never miss one. $seek asks
// it while no way is open, which spares it the letters between two matches. This function and the
// next three are the same in library/regexp.
func ahead(p *syntax.Prog) string {
	if p.StartCond()&syntax.EmptyBeginText != 0 {
		return "" // only the first place counts
	}
	if text, _ := p.Prefix(); text != "" {
		return regexp.QuoteMeta(text)
	}
	var sets [2]string // the first letters of a match, and those that only count at the beginning of a line
	usual := 0
	seen := make([]bool, 2*len(p.Inst))
	for open := []int{2 * p.Start}; len(open) > 0; {
		at := open[len(open)-1]
		open = open[:len(open)-1]
		if seen[at] {
			continue
		}
		seen[at] = true
		in, line := p.Inst[at/2], at%2
		switch in.Op {
		case syntax.InstMatch, syntax.InstRuneAny, syntax.InstRuneAnyNotNL:
			return ""
		case syntax.InstAlt, syntax.InstAltMatch:
			open = append(open, 2*int(in.Arg)+line)
		case syntax.InstEmptyWidth:
			if syntax.EmptyOp(in.Arg)&(syntax.EmptyBeginText|syntax.EmptyBeginLine) != 0 {
				line = 1
			}
		case syntax.InstRune, syntax.InstRune1:
			list := letters(&in)
			for i := 0; i < len(list); i += 2 {
				sets[line] += firstUnits(list[i], list[i+1])
				if line == 0 {
					usual += max(0, int(min(list[i+1], 'z')-max(list[i], 'a'))+1)
				}
			}
			continue
		case syntax.InstFail:
			continue
		}
		open = append(open, 2*int(in.Out)+line)
	}
	if usual > 13 {
		return "" // more than half of the small letters
	}
	var list []string
	if sets[0] != "" {
		list = append(list, "["+sets[0]+"]")
	}
	if !strings.Contains(sets[0], sets[1]) {
		list = append(list, "^["+sets[1]+"]")
	}
	return strings.Join(list, "|")
}

// firstUnits returns the letters from one to another as a part of a class for the browser. It takes the
// two halves of a letter above U+FFFF for two, and the first one stands for the letter there. A byte
// that is no letter is a half, too, and counts as U+FFFD.
func firstUnits(from, to rune) string {
	list := ""
	if to >= utf8.RuneError {
		list = `\ud800-\udfff`
	}
	to = min(to, 0xffff)
	if from>>11 == 27 { // the program takes no halves, see classText
		from = 0xe000
	}
	if to>>11 == 27 {
		to = 0xd7ff
	}
	if from < to {
		list += unit(from) + "-"
	}
	if from <= to {
		list += unit(to)
	}
	return list
}

func unit(c rune) string {
	if c == '-' {
		return `\-`
	}
	return regexp.QuoteMeta(string(c))
}

// letters returns the letters that an instruction takes, as pairs of the first and the last one.
func letters(in *syntax.Inst) []rune {
	if len(in.Rune) != 1 {
		return in.Rune
	}
	r := in.Rune[0]
	list := []rune{r, r}
	if syntax.Flags(in.Arg)&syntax.FoldCase != 0 {
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			list = append(list, f, f)
		}
		slices.Sort(list)
	}
	return list
}

// classText returns the text that $within takes for these letters. No text has a half of a pair, so
// a class can as well end before these and go on behind them.
func classText(pairs []rune) string {
	type part struct{ from, to rune }
	var parts []part
	for i := 0; i < len(pairs); i += 2 {
		x := part{pairs[i], pairs[i+1]}
		if unicode.Is(unicode.Cs, x.from) {
			x.from = 0xe000
		}
		if unicode.Is(unicode.Cs, x.to) {
			x.to = 0xd7ff
		}
		if x.from <= x.to {
			parts = append(parts, x)
		}
	}
	slices.SortFunc(parts, func(a, b part) int { return int(a.from - b.from) })
	var ends []rune
	for _, x := range parts {
		ends = append(ends, x.from)
		if x.to < unicode.MaxRune {
			ends = append(ends, x.to)
		}
	}
	return quote(string(ends))
}
