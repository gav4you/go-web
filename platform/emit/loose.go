package emit

import (
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Loose bytes.
//
// A text of Go is a list of bytes, and some of them can be no letter: those of "é"[:1], of
// string([]byte{0xff}) or of "\xc3". A text of JavaScript is a list of units of UTF-16.
// There, page code has a loose byte as the unit 0xdc00 plus the byte. That is the second
// half of a pair without the first one, so it is no letter of UTF-16 either. Each text still
// has one form only, and nothing changes for ==, switch and the keys of a map. But something
// does for
//
//   - what puts texts together: a loose byte at the end of one and those at the beginning of
//     the next can be a letter,
//   - what counts bytes or goes from letter to letter: Go takes a loose byte for U+FFFD,
//   - what looks for a text in another one: Go finds "\xa9" in "é", and so has to look at the
//     bytes of the letters if a loose one is the first or the last,
//   - and what leaves page code. There, a loose byte becomes U+FFFD, as in Go's JSON.
//
// Most pages never have such a text, and don't need code for it. Whatever makes loose bytes
// needs the piece $stray for that, and constants that have some use it, too. So a page is
// translated without them first. If $stray is a part of it then, it is translated once more, see
// Page. The second time, builder.loose is set, and the pieces of the runtime have the code
// that loosened gives. The same happens if a list of bytes becomes a text and it isn't sure that
// the list has only whole letters, see cuts.
func init() {
	addPieces(map[string]string{
		// $decode makes a text out of bytes. It takes a letter where there is one in UTF-8: the
		// first byte says how many there are, and there is no longer way to write it than
		// needed, no half of a pair, and nothing beyond U+10FFFF. The others become loose bytes if
		// it gets $stray, and U+FFFD if it gets 1. Without either there should be none, see cuts.
		"$stray":  `const $stray=56320`,
		"$decode": `const $decode=(a,o)=>{let t="";for(let i=0;i<a.length;){const c=a[i],n=c<192||c>247?0:c<224?1:c<240?2:3;let k=1,p=c&63>>n;while(k<=n&&a[i+k]>>6==2)p=p<<6|a[i+k++]&63;if(!n||k<=n||p<[,128,2048,65536][n]||p>1114111||p>>11==27){k=1;p=c<128?c:o?o>1?o+c:65533:$limit("Go Web cut a letter in two here. Please report this")}i+=k;t+=String.fromCodePoint(p)}return t}`,
		"$loose":  `const $loose=a=>$decode(a,$stray)`,
		// For short texts, this is faster than a TextDecoder.
		"$text": `const $text=(a,o)=>{if(a.length>99)try{return new TextDecoder("utf-8",{fatal:true,ignoreBOM:true}).decode(Uint8Array.from(a))}catch{}return $decode(a,o)}`,

		// $cat is a+b. Only a byte that isn't the first one of a letter goes on with one.
		"$cat":   `const $cat=(a,b)=>b.charCodeAt(0)>>6==882?$joint(a,b):a+b`,
		"$joint": `const $joint=(a,b)=>{const x=$tail(a),y=/^[\udc80-\udcbf]{0,3}/.exec(b)[0];return a.slice(0,a.length-x.length)+$loose($bytes(x+y))+b.slice(y.length)}`,
		// $knit does the same everywhere in a text.
		"$knit": `const $knit=s=>s.replace(/[\ud800-\udbff].|[\udcc2-\udcf4][\udc80-\udcbf]{1,3}/g,x=>$loose($bytes(x)))`,
		// $tail gives the loose bytes at the end of a text, or the last three of them, and $stained
		// reports whether a text has any.
		"$tail":    `const $tail=s=>/(?:[\ud800-\udbff].)?([\udc80-\udcff]{0,3})$/.exec(s.slice(-4))[1]`,
		"$stained": `const $stained=s=>/(?:^|[^\ud800-\udbff])[\udc80-\udcff]/.test(s)`,
		// $burst turns every byte of the letters into a loose one, and $edge says whether that is
		// needed to look for a text.
		"$burst":  `const $burst=s=>s.replace(/[^\x00-\x7f]/gu,c=>String.fromCharCode(...$bytes(c).map(c=>56320+c)))`,
		"$edge":   `const $edge=s=>s.charCodeAt(0)>>7==441||s.charCodeAt(s.length-1)>>7==441`,
		"$either": `const $either=f=>(s,t)=>{if(!$edge(t))return f(s,t);const g=x=>typeof x=="string"?$knit(x):x,x=f($burst(s),$burst(t));return Array.isArray(x)?x.map(g):g(x)}`,
		"$divide": `const $divide=(s,p)=>$edge(p)?$burst(s).split($burst(p)).map(x=>$knit(x)):p?s.split(p):[...s]`,

		// $point gives the first letter of a text.
		"$point": `const $point=s=>{const p=s.codePointAt(0);return p>>10==55?65533:p}`,

		// $span gives the part of a text from byte x to byte y, see $utf8 below. u says for the
		// first byte of each letter where it is in JavaScript. Between the first and the last
		// place where a letter begins or ends, the part is one of the whole text, and the
		// bytes around that are loose.
		"$span": `const $span=(t,x,y)=>{const u=t.u||=(()=>{const u=[];let x=0,i=0;for(const c of t.s){u[x]=i;x+=$width(c);i+=c.length}u[x]=i;return u})();let p=x,q=y;while(p<y&&u[p]===undefined)p++;while(q>p&&u[q]===undefined)q--;return $loose(t.b.slice(x,p))+(p<q?t.s.slice(u[p],u[q]):"")+$loose(t.b.slice(q,y))}`,
		"$sub":  `const $sub=(s,k,i,j)=>{const{t,o,n}=$utf8(s,k);j=$bound(n,i,j);if(i==j)return"";const r=t.b?$span(t,o+i,o+j):s.slice(i,j);if(r.length>64)$utf8(r,"",t,o+i,j-i);return r}`,
		// And this is faster than a TextEncoder.
		"$encode": `const $encode=s=>s.length<99||$stained(s)?$bytes(s):new TextEncoder().encode(s)`,
	})
}

// loosens reports whether some text of the page can have loose bytes.
func (l *layout) loosens() bool {
	roots := append([]*decl{l.entry}, l.roots...)
	for _, f := range l.features {
		roots = append(roots, f.roots...)
	}
	return reach(roots, nil)[l.b.byKey["$stray"]] || l.b.hopes && l.b.cuts()
}

// hopeful has the pieces that make a text out of a list of bytes and don't use $stray for it. If
// that is right depends on the rest of the page's code, see cuts.
var hopeful = map[string]bool{"$readList": true, "$unmarshalBytes": true, "$wraw": true, "$checked": true}

// cuts reports whether the page's code can have a list of bytes in which a letter isn't whole.
// The lists come from texts, which have whole letters as long as nothing else makes loose
// bytes, and from functions of the library. So this looks for code that changes a single byte or
// takes a part of a list, and for functions that do so or give any bytes. And shares looks for lists
// that overwrite a part of each other.
func (b *builder) cuts() bool {
	if b.numbers {
		return true
	}
	for _, d := range b.decls {
		for _, x := range d.bodies() {
			if b.prog.lib[x.p.path] != x.p && b.cutsIn(x) {
				return true
			}
		}
	}
	return b.shares()
}

// hasBytes reports whether t is a list or an array of bytes, or a pointer to such an array.
func hasBytes(t types.Type) bool {
	if a := arrayIn(t); a != nil {
		return isByte(a.Elem())
	}
	s, ok := types.Unalias(t).Underlying().(*types.Slice)
	return ok && isByte(s.Elem())
}

func (b *builder) cutsIn(in body) (yes bool) {
	info := in.p.info
	number := func(e ast.Expr) int64 { // or -1 if nobody knows it
		if v := info.Types[e].Value; v != nil {
			if n, ok := constant.Int64Val(constant.ToInt(v)); ok {
				return n
			}
		}
		return -1
	}
	letter := func(e ast.Expr) bool { n := number(e); return n >= 0 && n < utf8.RuneSelf }
	set := func(e ast.Expr) {
		if x, ok := ast.Unparen(e).(*ast.IndexExpr); ok && hasBytes(info.TypeOf(x.X)) {
			yes = true
		}
	}
	fine := map[*ast.Ident]bool{} // the arguments of these calls say that they do no harm
	ast.Inspect(in.node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				set(l)
			}
		case *ast.IncDecStmt:
			set(x.X)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				set(x.Key)
				set(x.Value)
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				set(x.X)
			}
		case *ast.CompositeLit:
			if hasBytes(in.p.literal(x)) {
				for _, e := range x.Elts {
					if kv, ok := e.(*ast.KeyValueExpr); ok {
						e = kv.Value
					}
					yes = yes || !letter(e)
				}
			}
		case *ast.SliceExpr:
			// A part of a text can go into a list without being a text in between, see bytesOf.
			// A list that begins again leaves a part of what was there before.
			if t := info.TypeOf(x.X); hasBytes(t) || classOf(t) == text {
				yes = yes || x.Low != nil && number(x.Low) != 0 || x.High != nil && (number(x.High) != 0 || classOf(t) != text && (x.Max == nil || number(x.Max) != 0))
			}
		case *ast.CallExpr:
			switch tv := info.Types[x.Fun]; {
			case tv.IsType():
				yes = yes || classOf(tv.Type) == array && hasBytes(tv.Type) && classOf(info.TypeOf(x.Args[0])) == slice
			case tv.IsBuiltin():
				list := len(x.Args) > 0 && hasBytes(info.TypeOf(x.Args[0]))
				switch nameIn(x.Fun).Name {
				case "append":
					if list && !x.Ellipsis.IsValid() {
						yes = yes || slices.ContainsFunc(x.Args[1:], func(e ast.Expr) bool { return !letter(e) })
					}
				case "copy":
					yes = yes || list
				case "make":
					yes = yes || list && len(x.Args) > 1 && number(x.Args[1]) != 0
				}
			default:
				if sig, ok := types.Unalias(tv.Type).Underlying().(*types.Signature); ok && sig.Variadic() && !x.Ellipsis.IsValid() {
					// The last arguments become a list.
					if n := sig.Params().Len() - 1; hasBytes(sig.Params().At(n).Type()) {
						yes = yes || slices.ContainsFunc(x.Args[min(n, len(x.Args)):], func(e ast.Expr) bool { return !letter(e) })
					}
				}
				fn := named(in.p, x.Fun)
				if fn == nil || len(x.Args) == 0 {
					break
				}
				switch t := info.TypeOf(x.Args[0]); fn.FullName() {
				case "(*bytes.Buffer).WriteByte", "(*strings.Builder).WriteByte":
					fine[nameIn(x.Fun)] = letter(x.Args[0])
				case "sort.Slice", "sort.SliceStable":
					fine[nameIn(x.Fun)] = len(x.Args) == 2 && classOf(t) != dynamic && !hasBytes(t)
				case "encoding/base64.NewEncoding", "(encoding/base64.Encoding).WithPadding":
					// Their signs are bytes, and can be some that are no letters.
					v := info.Types[x.Args[0]].Value
					fine[nameIn(x.Fun)] = v != nil && !strings.ContainsFunc(signs(v), func(r rune) bool { return r >= utf8.RuneSelf })
				}
			}
		case *ast.Ident:
			if fn, ok := info.Uses[x].(*types.Func); ok && !fine[x] {
				t := fn.Type()
				if of, ok := info.Instances[x]; ok {
					t = of.Type
				}
				yes = yes || b.cutter(fn, t.(*types.Signature))
			}
		}
		return !yes
	})
	return yes
}

// signs returns the text or the letter that the constant v is.
func signs(v constant.Value) string {
	if v.Kind() == constant.String {
		return constant.StringVal(v)
	}
	if n, ok := constant.Int64Val(constant.ToInt(v)); ok && n < utf8.RuneSelf {
		return "" // or no sign at all, which is -1
	}
	return string(utf8.RuneError)
}

// cutter reports whether a function can give or fill a list of bytes in which a letter isn't
// whole, although it only gets others. sig is its signature where it is used. Functions of the
// page aren't meant, but an interface of its own can lead to a type of the library.
func (b *builder) cutter(fn *types.Func, sig *types.Signature) bool {
	if fn.Pkg() == nil || !b.prog.standard(fn.Pkg()) {
		recv := fn.Signature().Recv()
		return recv != nil && classOf(recv.Type()) == dynamic && cutters.MatchString(fn.Name())
	}
	switch fn.FullName() {
	case "sort.Slice", "sort.SliceStable", "(*strings.Builder).WriteByte":
		return true // for all that anybody knows here
	}
	reads := func(t types.Type) bool { // it is a reader
		m, _, _ := types.LookupFieldOrMethod(t, false, nil, "Read")
		return m != nil
	}
	hands := func(t types.Type) bool { return contains(t, hasBytes) }
	touches := slices.Contains([]string{"bytes", "bufio", "io", "encoding/base64"}, fn.Pkg().Path())
	for v := range sig.Params().Variables() {
		touches = touches || hands(v.Type())
	}
	for v := range sig.Results().Variables() {
		touches = touches || hands(v.Type()) || reads(v.Type())
	}
	if recv := fn.Signature().Recv(); recv != nil {
		touches = touches || fn.Pkg().Path() == "strings" && reads(recv.Type())
	}
	return touches && !wholeBytes.MatchString(fn.Origin().FullName())
}

// cutters are the names of methods in the library that do.
var cutters = regexp.MustCompile(`^(Read|Next|Peek|WriteByte$|Encode|Decode|AppendDecode|MarshalBinary$|AppendBinary|GobEncode|AsSlice|Sum|WriteTo$)`)

// wholeBytes are the functions of the library that have to do with lists of bytes and only take
// letters as a whole.
var wholeBytes = regexp.MustCompile(`^(` + strings.Join([]string{
	`\(?\*?encoding/json[./].*`, `\(encoding\.Text\w+\)\.\w+`, `\(?\*?fmt\..*`, `strconv\.\w+`, `strings\.\w+`, `bytes\.\w+`, `maps\.\w+`,
	`\(\*bytes\.Buffer\)\.(Available|AvailableBuffer|Bytes|Cap|Grow|Len|ReadFrom|Reset|String|Write|WriteRune|WriteString)`,
	`\(\*strings\.Builder\)\.\w+`, `\(\*(bytes|strings)\.Reader\)\.(Len|Reset|Size)`, // but WriteTo can stop inside of a letter, if the writer takes no more
	`io\.(MultiReader|MultiWriter|NopCloser|ReadAll|WriteString)`, `\(io\.\w+\)\.(Close|ReadFrom|Write|WriteString)`,
	`slices\.(All|Clip|Clone|Compare|Concat|Contains|ContainsFunc|Equal|EqualFunc|Grow|Index|IndexFunc|Values)`,
	`unicode/utf8\.(AppendRune|DecodeLastRune|DecodeRune|FullRune|RuneCount|Valid)`,
	`\(\*?encoding/base64\.Encoding\)\.(AppendEncode|DecodedLen|EncodeToString|EncodedLen|Strict)`,
	`regexp\.\w+`, `\(\*regexp\.Regexp\)\.(AppendText|Find\w*|MarshalText|Match|ReplaceAll\w*|UnmarshalText)`, // a match has whole letters
	`\(\*?(time\.Time|net/netip\.\w+)\)\.(AppendFormat|AppendText|AppendTo|MarshalJSON|MarshalText|UnmarshalJSON|UnmarshalText)`,
}, "|") + `)$`)

// tidy are functions of the library in which every text that they make of bytes has whole letters,
// if what they get has. Nobody looks into the others, see textOf.
var tidy = regexp.MustCompile(`^(` + strings.Join([]string{
	`\(\*bytes\.Buffer\)\.String`, `\(\*strings\.Builder\)\.Write`, `strings\.finish`, `\(\*fmt\.pp\)\.list`,
	`\(encoding/json/jsontext\.Value\)\.String`, `\(\*encoding/base64\.Encoding\)\.EncodeToString`, `crypto/rand\.Text`,
	`net/url\.escape`, `path\.Join`, `\(\*path\.lazybuf\)\.string`, `html\.(unescapeEntity|UnescapeString)`,
	`\(net/netip\.\w+\)\.\w+`, `\(\*net/netip\.\w+\)\.UnmarshalText`,
	`\(time\.Time\)\.(String|GoString|Format)`, `time\.(byteString|parseStrictRFC3339|LoadLocationFromTZData)`,
}, "|") + `)$`)

// loosened returns the code of a piece for a page that can have loose bytes in its texts.
func loosened(name string) string {
	if code := withLoose[name]; code != "" {
		return code
	}
	code := runtime[name]
	if edits := looseEdits[name]; edits != nil {
		return strings.NewReplacer(edits...).Replace(code)
	}
	if looseEither[name] {
		return strings.Replace(code, "=", "=$either(", 1) + ")"
	}
	return code
}

// withLoose has the pieces that do something else then.
var withLoose = map[string]string{
	// $utf8 gives the text t that s is a part of, where s begins in the bytes of t, and how
	// many of them it has. t has its bytes b, if there are others than ASCII. Two places can have
	// texts that are alike, but not one and the same, so each has an entry of its own.
	"$utf8":  `const $utf8=(()=>{const at={},last=[];return(s,k,t,o=0,n)=>{let e=at[k];if(e?.s===s){e.s=s;return e}const long=s.length>64,i=long?last.findIndex(e=>e.s===s):-1;if(i<0){t??=$ascii(s)?{s}:{s,b:$encode(s)};e={s,t,o,n:n??(t.b??s).length}}else e={...last.splice(i,1)[0],s};if(long)last.unshift(e)>8&&last.pop();return at[k]=e}})()`,
	"$bytes": `const $bytes=s=>{const a=[];for(let i=0;i<s.length;i++){const c=s.codePointAt(i);if(c<128)a.push(c);else if(c>>10==55)a.push(c&255);else if(c<2048)a.push(192|c>>6,128|c&63);else{if(c>65535){i++;a.push(240|c>>18,128|c>>12&63)}else a.push(224|c>>12);a.push(128|c>>6&63,128|c&63)}}return a}`,
	"$len":   `const $len=(s,k)=>$utf8(s,k).n`,
	"$byte":  `const $byte=(s,k,i)=>{const{t,o,n}=$utf8(s,k);return i>=0&&i<n?t.b?t.b[o+i]:s.charCodeAt(i):$range(i,n)}`,
	"$slab":  `const $slab=(s,k,i,j)=>{const{t,o,n}=$utf8(s,k);j=$bound(n,i,j);return t.b?[...t.b.slice(o+i,o+j)]:$bytes(s.slice(i,j))}`,
	"$pour":  `const $pour=(d,s,k,i,j)=>{const{t,o,n:l}=$utf8(s,k),n=Math.min(d.n,$bound(l,i,j)-i);for(let m=0;m<n;m++)d.a[d.o+m]=t.b?t.b[o+i+m]:s.charCodeAt(i+m);return n}`,
	// Two texts differ in the first four bytes behind what is the same at their beginnings.
	"$less":        `const $less=(a,b)=>{let i=0,c,d;while((c=a.charCodeAt(i))==(d=b.charCodeAt(i)))i++;if(c>>11!=27&&d>>11!=27)return c!=c?d==d:c<d;if(a.charCodeAt(i-1)>>10==54)i--;const x=$bytes(a.slice(i,i+4)),y=$bytes(b.slice(i,i+4));for(i=0;x[i]==y[i];)i++;return x[i]===undefined||x[i]<y[i]}`,
	"$byteLen":     `const $byteLen=s=>{let n=s.length;for(let i=0;i<s.length;i++){const c=s.charCodeAt(i);if(c>>10==54){n+=2;i++}else if(c>127&&c>>10!=55)n+=c>2047?2:1}return n}`,
	"$ValidString": `const $ValidString=s=>!$stained(s)`,
	"$ToValidUTF8": `const $ToValidUTF8=(s,r)=>$knit(s.replace(/[\ud800-\udbff].|[\udc80-\udcff]+/g,x=>x<"\udc00"?x:r))`,
	"$print":       `const $print=v=>JSON.stringify(v).replace(/\\(?:udc..|[^])|[<>&\u2028\u2029]/g,c=>c[3]?` + looseJSON + `:c[1]?c:"\\u"+c.charCodeAt().toString(16).padStart(4,0))`,
	// An empty string is found between all bytes, also inside of a letter.
	"$replacer": `const $replacer=l=>{const m=new Map;l=$items(l);for(let i=0;i<l.length;i+=2)m.has(l[i])||m.set(l[i],l[i+1]);const k=[...m.keys()];if(!k.length)return s=>s;if(k.every(x=>x&&!$edge(x))){const r=RegExp(k.map(x=>x.replace(/[\\^$.*+?()[\]{}|]/g,"\\$&")).join("|"),"g");return s=>$knit(s.replace(r,x=>m.get(x)))}const q=k.map(x=>[$burst(x),m.get(x)]);return s=>{let t="",e;s=$burst(s);for(let i=0;i<=s.length;){const x=q.find(([x])=>(x||e!=i)&&s.substr(i,x.length)==x);if(x){t+=x[1];x[0]?i+=x[0].length:e=i}else t+=s.charAt(i++)}return $knit(t)}}`,
}

// looseJSON is what package encoding/json writes for a loose byte: the letter U+FFFD since
// Go 1.27, and \ufffd before.
var looseJSON = func() string {
	text, _ := json.Marshal("\xff")
	return strings.ReplaceAll(string(text), `\`, `\\`)
}()

// looseEdits has the pieces that only do something else in some places, which come before
// what stands there then.
var looseEdits = map[string][]string{
	"$quoted":             {`:f(p)?c`, `:p>>10==55?"\\x"+(p&255).toString(16):f(p)?c`},
	"$escape":             {`(k||t||"").codePointAt(0)`, `$point(k||t||"-")`},
	"$pointAt":            {`s.codePointAt(i)`, `$point(s.slice(i,i+2))`},
	"$DecodeRuneInString": {`s.codePointAt(0)`, `$point(s)`},
	"$recased":            {`c.codePointAt(0)`, `$point(c)`},
	"$FieldsFunc":         {`c.codePointAt(0)`, `$point(c)`},
	"$FieldsFuncs":        {`c.codePointAt(0)`, `$point(c)`},
	"$out":                {`r+=s`, `r=$cat(r,s)`, `log(r)`, `log($str(r))`, `log(r.slice(0,i))`, `log($str(r.slice(0,i)))`},
	"$Join":               {`$items(s).join(p)`, `$knit($items(s).join(p))`},
	"$Repeat":             {`s.repeat(Number(n))`, `$knit(s.repeat(Number(n)))`},
	"$Split":              {`p?s.split(p):[...s]`, `$divide(s,p)`},
	"$splits":             {`p?s.split(p):[...s]`, `$divide(s,p)`, `l.splice(n-1).join(p)`, `$knit(l.splice(n-1).join(p))`, `l[i]+=q`, `l[i]=$cat(l[i],q)`},
	"$ReplaceAll":         {`=>a?s.split(a).join(b):b+[...s].map(c=>c+b).join("")`, `=>$knit(a?$divide(s,a).join(b):b+[...s].map(c=>c+b).join(""))`},
	"$Replace":            {`s.split(a)`, `$divide(s,a)`, `return `, `return $knit(`, `:"")}`, `:""))}`},
	"$width":              {`p<128?`, `p<128||p>>10==55?`},
	// All loose bytes are the same here.
	"$TrimLeft":  {`{let i=0`, `{c=$str(c);let i=0`, `c.includes(x)`, `c.includes($str(x))`},
	"$TrimRight": {`{let j=`, `{c=$str(c);let j=`, `c.includes(x)`, `c.includes($str(x))`},

	// Only a Decoder gets a text in parts. h is where $scan can go on: at the place i, which has a
	// name if key is true, or comes behind a value if on is. A number can go on in the next part.
	"$scan": {`d=0)=>{const o=[]`, `d=0,h={o:[]})=>{const{o}=h`, `let key,m,j`, `let{key,on}=h,c,m,j`, `for(;;){let c=blank();`, `for(;;on=0){h.i=i;h.key=key;h.on=on;if(!on){c=blank();`,
		`if(blank()!=c+2)`, `m=blank();if(m!=m)return[0,i];if(m!=c+2)`, `key=false;continue}`, `key=false;continue}}`, `if(!t)return i;`, `if(!t)return i;h.i=i;h.on=1;`,
		`i=j}`, `if(j==s.length&&o[0])return[0,j];i=j}`},
	"$readList":       {`$items(b)`, `$items(b),$stray`},
	"$unmarshalBytes": {`$items(b)`, `$items(b),$stray`},
	"$wraw":           {`$items(b)`, `$items(b),$stray`},
	"$checked":        {`$items(b)`, `$items(b),$stray`},
	// JSON has U+FFFD for each of them. An escape such as \ud83d in front of one must not become
	// a letter together with it.
	"$string":    {`$str(JSON.parse('"'+x+'"')):x`, `$str(JSON.parse('"'+$str(x)+'"')):$str(x)`},
	"$unquoted":  {`JSON.parse(s)`, `JSON.parse($str(s))`},
	"$unescaped": {`JSON.stringify(v)`, `JSON.stringify($str(v))`},
	"$wsame":     {`=>k`, `=>$str(k)`},
	// If a text ends with a part of a letter, Go names the place where that begins.
	"$syntax": {`if(i==s.length)w=0;`, `if(i==s.length){w=0;i-=(/(?:[\udcc2-\udcf4]|\udce0[\udca0-\udcbf]|[\udce1-\udcec\udcee\udcef][\udc80-\udcbf]|\udced[\udc80-\udc9f]|(?:\udcf0[\udc90-\udcbf]|[\udcf1-\udcf3][\udc80-\udcbf]|\udcf4[\udc80-\udc8f])[\udc80-\udcbf]?)$/.exec($tail(s))||[""])[0].length}`},
}

// looseEither has the pieces that only look for the second text in the first one, and give
// parts of that.
var looseEither = map[string]bool{
	"$Contains": true, "$HasPrefix": true, "$HasSuffix": true, "$Count": true, "$Index": true, "$LastIndex": true, "$Cut": true, "$CutLast": true,
	"$CutPrefix": true, "$CutSuffix": true, "$TrimPrefix": true, "$TrimSuffix": true,
}

// A border says what is known about the ends of a text: whether it can begin with a byte
// that goes on with a letter, end with a letter that lacks bytes, and be empty. It is open
// if it can be only bytes in the middle of a letter, so that one from the text before it
// goes on behind it.
type border struct{ begins, ends, empty, open bool }

func borderOf(s string) border {
	b := border{begins: s != "" && !utf8.RuneStart(s[0]), empty: s == ""}
	for i := len(s) - 1; i > len(s)-utf8.UTFMax; i-- {
		if i < 0 {
			b.open = true
			break
		}
		if utf8.RuneStart(s[i]) {
			b.ends = !utf8.FullRuneInString(s[i:])
			break
		}
	}
	return b
}

// then returns the border of a text that a text with the border b begins with, and one
// with the border c ends with.
func (b border) then(c border) border {
	return border{b.begins || b.empty && c.begins, c.ends || c.open && b.ends, b.empty && c.empty, b.open && c.open}
}

// wholeTexts are functions that return texts without loose bytes, and no empty ones.
var wholeTexts = map[string]bool{
	"strconv.Itoa": true, "strconv.FormatInt": true, "strconv.FormatUint": true, "strconv.FormatFloat": true, "strconv.FormatBool": true,
	"strconv.Quote": true, "strconv.QuoteToASCII": true, "strconv.QuoteRune": true,
}

// border returns what the text e says about its ends.
func (f *fn) border(e ast.Expr) border {
	e = ast.Unparen(e)
	if v := f.p.info.Types[e].Value; v != nil && v.Kind() == constant.String {
		return borderOf(constant.StringVal(v))
	}
	switch x := e.(type) {
	case *ast.BinaryExpr:
		return f.border(x.X).then(f.border(x.Y))
	case *ast.CallExpr:
		if f.p.info.Types[x.Fun].IsType() {
			switch from := f.typeOf(x.Args[0]); classOf(from) {
			case text:
				return f.border(x.Args[0])
			case integer:
				return border{}
			case slice:
				if !isByte(elemOf(from)) { // it has runes
					return border{empty: true, open: true}
				}
			}
		} else if fn := f.fromLibrary(x); fn != nil && wholeTexts[fn.FullName()] {
			return border{}
		}
	}
	return anyBorder
}

// anyBorder is that of a text of which nothing is known.
var anyBorder = border{true, true, true, true}

// cat translates l+r for two texts with these borders.
func (f *fn) cat(l, r js, a, b border) js {
	if f.b.loose && a.ends && b.begins {
		return call(f.use("$cat") + "(" + l.at(precAssign) + "," + r.at(precAssign) + ")")
	}
	return binary(l, "+", precAdd, r)
}

// quoted translates a text that is known when the page is built.
func (f *fn) quoted(s string) js {
	if !utf8.ValidString(s) {
		f.use("$stray")
	}
	return call(quote(s))
}

// point translates the letter that the text c, which has only one, is in Go.
func (f *fn) point(c string) string {
	if f.b.loose {
		return f.use("$point") + "(" + c + ")"
	}
	return c + ".codePointAt(0)"
}

// edgy reports whether somebody who looks for the text e in another one has to look at
// bytes: it can begin or end with a loose one.
func (f *fn) edgy(e ast.Expr) bool {
	if !f.b.loose {
		return false
	}
	v := f.p.info.Types[e].Value
	if v == nil {
		return true
	}
	s := constant.StringVal(v)
	first, n := utf8.DecodeRuneInString(s)
	last, m := utf8.DecodeLastRuneInString(s)
	return first == utf8.RuneError && n == 1 || last == utf8.RuneError && m == 1
}

// replacer looks at a use of strings.NewReplacer, or at a call of it. It finds an empty string
// between all bytes, also between those of a letter. Page code that names other ones only
// doesn't need $stray for that.
func (f *fn) replacer(callee *types.Func, x *ast.CallExpr) {
	if callee.FullName() != "strings.NewReplacer" {
		return
	}
	known := x != nil && !x.Ellipsis.IsValid()
	for i := 0; known && i < len(x.Args); i += 2 {
		v := f.p.info.Types[x.Args[i]].Value
		known = v != nil && constant.StringVal(v) != ""
	}
	if !known {
		f.use("$stray")
	}
}

// textOf translates the conversion of a list of bytes to a text.
func (f *fn) textOf(e ast.Expr) js {
	more, page := "", f.b.prog.lib[f.p.path] != f.p
	switch {
	case f.b.loose: // also for JSON, in which a json.RawMessage can have any bytes
		more = "," + f.use("$stray")
	case page && f.isJSON(e):
	case page || f.tidy():
		f.b.hopes = true // see cuts
	default:
		f.use("$stray") // so the page is translated once more
	}
	return call(f.use("$text") + "(" + f.use("$items") + "(" + f.expr(e).s + ")" + more + ")")
}

func (f *fn) tidy() bool {
	return f.d.src != nil && tidy.MatchString(f.p.info.Defs[f.d.src.Name].(*types.Func).FullName())
}

// bytewise looks for a call in the library that writes a letter byte by byte. In the page's code
// it is cuts that finds it.
func (f *fn) bytewise(x *ast.CallExpr) {
	if fn := named(f.p, x.Fun); f.b.prog.lib[f.p.path] == f.p && fn != nil && fn.FullName() == "(*strings.Builder).WriteByte" && !f.tidy() {
		if v := f.p.info.Types[x.Args[0]].Value; v == nil || !constant.Compare(v, token.LSS, constant.MakeInt64(utf8.RuneSelf)) {
			f.use("$stray")
		}
	}
}

// isJSON reports whether the list of bytes e has what json.Marshal gave, which has no loose
// bytes. It is a variable of the function then that gets nothing else, and nobody else gets
// the list. Parameters, results and variables of the package get values elsewhere, too.
//
//	data, err := json.Marshal(all)
//	b.Save("all", string(data))
func (f *fn) isJSON(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok || f.d.src == nil || f.d.src.Body == nil {
		return false
	}
	info, inside, given, others := f.p.info, false, false, false
	v := info.ObjectOf(id)
	is := func(e ast.Expr) *ast.Ident {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok && info.ObjectOf(id) == v {
			return id
		}
		return nil
	}
	known := map[*ast.Ident]bool{nil: true}
	ast.Inspect(f.d.src.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if c, ok := ast.Unparen(n.Rhs[0]).(*ast.CallExpr); ok && len(n.Lhs) == 2 && len(n.Rhs) == 1 {
				if fn := named(f.p, c.Fun); fn != nil && fn.FullName() == "encoding/json.Marshal" {
					id := is(n.Lhs[0])
					known[id], given = true, given || id != nil
				}
			}
		case *ast.ValueSpec:
			for _, id := range n.Names {
				known[id] = n.Values == nil
			}
		case *ast.CallExpr:
			if t := info.Types[n.Fun]; len(n.Args) == 1 && t.IsType() && classOf(t.Type) == text {
				known[is(n.Args[0])] = true
			}
		case *ast.Ident:
			inside = inside || info.Defs[n] == v
			others = others || info.ObjectOf(n) == v && !known[n]
		}
		return true
	})
	return inside && given && !others
}
