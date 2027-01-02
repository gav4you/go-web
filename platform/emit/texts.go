package emit

// The functions without a body in library/strings and library/unicode/utf8. In a text with
// whole letters, finding another one works with its pieces of UTF-16 as with the bytes of
// UTF-8, only that the places have other numbers. For pages that can have other texts, see
// loose.go.
func init() {
	addPieces(map[string]string{
		"$Contains":  `const $Contains=(s,t)=>s.includes(t)`,
		"$HasPrefix": `const $HasPrefix=(s,t)=>s.startsWith(t)`,
		"$HasSuffix": `const $HasSuffix=(s,t)=>s.endsWith(t)`,
		"$Compare":   `const $Compare=(a,b)=>a==b?0:$less(a,b)?-1:1`,
		"$Count":     `const $Count=(s,t)=>t?s.split(t).length-1:[...s].length+1`,
		"$Index":     `const $Index=(s,t)=>$place(s,s.indexOf(t))`,
		"$LastIndex": `const $LastIndex=(s,t)=>$place(s,s.lastIndexOf(t))`,
		// $place gives the place i in Go's bytes.
		"$place": `const $place=(s,i)=>i<0?i:$len(s.slice(0,i))`,

		"$Cut":        `const $Cut=(s,p)=>$apart(s,p,s.indexOf(p))`,
		"$CutLast":    `const $CutLast=(s,p)=>$apart(s,p,s.lastIndexOf(p))`,
		"$apart":      `const $apart=(s,p,i)=>i<0?[s,"",false]:[s.slice(0,i),s.slice(i+p.length),true]`,
		"$CutPrefix":  `const $CutPrefix=(s,p)=>s.startsWith(p)?[s.slice(p.length),true]:[s,false]`,
		"$CutSuffix":  `const $CutSuffix=(s,p)=>s.endsWith(p)?[s.slice(0,s.length-p.length),true]:[s,false]`,
		"$TrimPrefix": `const $TrimPrefix=(s,p)=>s.startsWith(p)?s.slice(p.length):s`,
		"$TrimSuffix": `const $TrimSuffix=(s,p)=>s.endsWith(p)?s.slice(0,s.length-p.length):s`,

		"$TrimLeft":  `const $TrimLeft=(s,c)=>{let i=0;for(const x of s){if(!c.includes(x))break;i+=x.length}return s.slice(i)}`,
		"$TrimRight": `const $TrimRight=(s,c)=>{let j=s.length;for(let x;j&&(x=$final(s,j),c.includes(x));)j-=x.length;return s.slice(0,j)}`,
		// $final gives the letter that ends at the place j. The first half of one that has
		// two in UTF-16 is between 0xd800 and 0xdbff.
		"$final":     `const $final=(s,j)=>s.slice(j-(s.charCodeAt(j-2)>>10==54?2:1),j)`,
		"$TrimSpace": `const $TrimSpace=s=>{const w=RegExp("["+$space+"]");let i=0,j=s.length;while(i<j&&w.test(s[i]))i++;while(i<j&&w.test(s[j-1]))j--;return s.slice(i,j)}`,
		"$space":     `const $space="\\t-\\r \\x85\\xa0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000"`,

		"$FieldsFunc": `const $FieldsFunc=(s,f)=>{const l=[];let w="";for(const c of s)f(c.codePointAt(0))?w&&(l.push(w),w=""):w+=c;w&&l.push(w);return $list(l)}`,
		"$Fields":     `const $Fields=s=>$list(s.split(RegExp("["+$space+"]+")).filter(x=>x))`,
		"$Split":      `const $Split=(s,p)=>$list(p?s.split(p):[...s])`,
		// SplitN makes a list for n parts, but for no more than there can be in s.
		"$splits": `const $splits=(s,p,q,n)=>{if(!n)return $nil;const l=p?s.split(p):[...s],m=p?$len(s)+1:l.length;if(n>0&&l.length>n)l.push(l.splice(n-1).join(p));for(let i=0;i<l.length-1;i++)l[i]+=q;return new $Slice(l,0,l.length,n<0?l.length:n<m?n:m)}`,
		"$Join":   `const $Join=(s,p)=>$items(s).join(p)`,
		"$Repeat": `const $Repeat=(s,n)=>n<0?$panic("strings: negative Repeat count"):s.length*Number(n)<2**29-24?s.repeat(Number(n)):$long(s,n)`,
		// Chrome has no longer texts than this. Go counts bytes, and has other reasons to stop.
		"$long":       `const $long=(s,n)=>{const z=BigInt($byteLen(s))*BigInt(n);z>>63n?$panic("strings: Repeat output length overflow"):z>2n**48n?$fault("makeslice: len out of range"):$limit("a browser can't have a text with "+z+" bytes")}`,
		"$ReplaceAll": `const $ReplaceAll=(s,a,b)=>a?s.split(a).join(b):b+[...s].map(c=>c+b).join("")`,
		"$Replace":    `const $Replace=(s,a,b,n)=>{const l=a?s.split(a):["",...s,""];if(n<0||n>=l.length)n=l.length-1;return l.slice(0,n+1).join(b)+(n<l.length-1?a+l.slice(n+1).join(a):"")}`,

		"$ToValidUTF8": `const $ToValidUTF8=s=>s`,
		"$ValidString": `const $ValidString=s=>true`,
		// $byteLen counts the bytes of a text without keeping anything, see $utf8.
		"$byteLen": `const $byteLen=s=>{let n=s.length;for(let i=0;i<s.length;i++){const c=s.charCodeAt(i);if(c>127)n+=c>2047&&c>>11!=27?2:1}return n}`,

		"$RuneCountInString":      `const $RuneCountInString=s=>[...s].length`,
		"$DecodeRuneInString":     `const $DecodeRuneInString=s=>s?[s.codePointAt(0),$width(s)]:[65533,0]`,
		"$DecodeLastRuneInString": `const $DecodeLastRuneInString=s=>$DecodeRuneInString($final(s,s.length))`,
		"$overlaps":               `const $overlaps=(a,b)=>a.a===b.a&&a.o<b.o+b.n&&b.o<a.o+a.n`,
		"$startIdx":               `const $startIdx=(a,b)=>b.o-a.o`,
		"$sortBy":                 `const $sortBy=(s,f)=>{const{a,o,n}=s;a.slice(o,o+n).sort(f).forEach((x,i)=>{a[o+i]=x})}`,
		"$sortIntegers":           `const $sortIntegers=s=>$sortBy(s,(x,y)=>x<y?-1:x>y?1:0)`,
		"$sortTexts":              `const $sortTexts=s=>$sortBy(s,$Compare)`,
		"$Len32":                  `const $Len32=x=>32-Math.clz32(x)`,
		"$lengthOf":               `const $lengthOf=x=>x?.$ instanceof $Slice?x.$.n:$limit("package sort takes only slices here")`,
		"$anyLength":              `const $anyLength=x=>{const v=x?.$;return typeof v=="string"?$len(v):Array.isArray(v)&&x.$kind!=8?v.length:v instanceof Map?v.size:$lengthOf(x)}`,
		// $replacer looks at each place for the first of the strings that is there. A regular
		// expression does the same, unless one of them is empty: see fn.replacer.
		"$replacer": `const $replacer=l=>{const m=new Map;l=$items(l);for(let i=0;i<l.length;i+=2)m.has(l[i])||m.set(l[i],l[i+1]);const k=[...m.keys()];if(!k.length)return s=>s;const r=RegExp(k.map(x=>x.replace(/[\\^$.*+?()[\]{}|]/g,"\\$&")).join("|"),"g");return s=>s.replace(r,x=>m.get(x))}`,
		"$swapper":  `const $swapper=x=>x?.$swap?x.$swap():$limit("package sort takes only slices here")`,
	})
	slowly("$FieldsFunc", "const $FieldsFunc=(s,f)=>{", "function*$FieldsFuncs(s,f){", "f(c.codePointAt(0))", "(yield*$may(f(c.codePointAt(0))))")
}
