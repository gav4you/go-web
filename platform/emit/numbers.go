package emit

// The functions without a body in library/strconv/parse.go: numbers that are read from a
// text, and quoted texts.
func init() {
	addPieces(map[string]string{
		// A base in front counts only if there is something behind it. A zero alone stands for 8.
		"$prefixed":    `const $prefixed=s=>{const m=/^0(?:([box])(?=.)|)/is.exec(s);return m?[{b:2,o:8,x:16}[(m[1]??"o").toLowerCase()],s.slice(m[0].length)]:[10,s]}`,
		"$underscored": `const $underscored=s=>!s.includes("_")||!(/^[+-]?0x/i.test(s)?/(^|[^\da-fx])_|_([^\da-f]|$)/i:/^[+-]?0[bo]/i.test(s)?/(^|[^\dbo])_|_(\D|$)/i:/(^|\D)_|_(\D|$)/).test(s)`,

		// A browser reads the digits of a decimal number as Go does, see $number. The rest is
		// written here: numbers with the base 16, and rounding only once for a float32. The
		// second result is 1 for a number that is too large, and 2 for a text that is no number.
		// Go takes five digits of an exponent, and leaves out the others.
		"$readFloat": `const $readFloat=(s,f)=>{let t=s.replace(/_/g,""),m;const n=s[0]=="-"?-1:1;if(/^nan$/i.test(s))return[NaN,0];if(/^[+-]?inf(inity)?$/i.test(s))return[n/0,0];if(!$underscored(s))return[0,2];if(m=/^[+-]?0x([\da-f]*)\.?([\da-f]*)p([+-]?0*\d{1,5})\d*$/i.exec(t)){const d=m[1]+m[2];if(!d)return[0,2];t=n*$nearest(BigInt("0x"+d),m[3]-4*m[2].length,f)}else{if(!/^[+-]?(\d+\.?\d*|\.\d+)(e[+-]?\d+)?$/i.test(t))return[0,2];t=t.replace(/(e[+-]?0*[1-9]\d{4})\d+/i,"$1");const v=$number(t);t=f&&v&&Math.abs(v)<2**129?n*$float32(t):f?Math.fround(v):v}return[t,+!isFinite(t)]}`,
		// $number reads a decimal number as a float64. Firefox 79 rounds down when a number lies
		// exactly between two of the smallest floats, where Go takes the even one. Such a number
		// has more than 750 digits, and a slightly larger one shows whether this is one.
		"$number": `const $number=t=>{const v=Number(t);return t.length>750&&Math.abs(v)<2**-1022&&v/5e-324%2?+t.replace(/^[^e]*/i,m=>m+(m.includes(".")?"":".")+"0".repeat(1075)+1):v}`,
		// $float32 reads a decimal number as a float32: the digits are the number d, divided by
		// 10 to the power of k. The last bit tells $nearest whether something is left behind
		// all others.
		"$float32": `const $float32=t=>{const[,a,b,e]=/^[+-]?(\d*)\.?(\d*)(?:e(.*))?/i.exec(t),d=BigInt(a+b),k=b.length-(e??0);if(k<=0)return $nearest(d*10n**BigInt(-k),0,1);const p=10n**BigInt(k),i=4*k+32,x=d<<BigInt(i);return $nearest(x/p<<1n|(x%p?1n:0n),-i-1,1)}`,
		// $nearest gives the float64 or the float32 that is nearest to m, an integer, times 2 to
		// the power of e. It leaves out k bits: as many as there are too much, and those
		// that are too small.
		"$nearest": `const $nearest=(m,e,f)=>{if(!m)return 0;const k=Math.max(0,m.toString(2).length-(f?24:53),(f?-149:-1074)-e),b=BigInt(k);let q=m>>b;const r=2n*(m-(q<<b)),h=1n<<b;if(r>h||r==h&&q&1n)q++;const v=Number(q)*2**Math.min(e+k,1024);return f?Math.fround(v):v}`,

		// $escape reads the letter at the place i of a quoted text, which can be written with a
		// backslash. It gives the letter, whether it can have several bytes, and where the next
		// one begins, or a number below zero.
		"$escape": `const $escape=(s,q,i)=>{const e=/\\(?:([abfnrtv])|([\\'"])|x([\da-fA-F]{2})|([0-3][0-7]{2})|u([\da-fA-F]{4})|U([\da-fA-F]{8}))|[\ud800-\udbff].|[^\\]/y;e.lastIndex=i;const[t,c,k,x,o,u,v]=e.exec(s)||[],l=u||v,a=(k||t||"").codePointAt(0),r=!t?-1:c?"abtnvfr".indexOf(c)+7:x?parseInt(x,16):o?parseInt(o,8):l?parseInt(l,16):k?a==q||a==92?a:-1:a==q&&(q==34||q==39)?-1:a;return l&&(r>1114111||r>>11==27)?[-1]:[r,!!l||!x&&!o&&r>127,e.lastIndex]}`,
		// $quote reads the quoted text at the beginning of s. It gives a text or a list of
		// bytes, and where the quoted text ends.
		"$quote":     "const $quote=s=>{const q=s[0],l=[];let i=1;if(q==\"`\"){i=s.indexOf(q,1);return i>0&&[s.slice(1,i).replace(/\\r/g,\"\"),i+1]}if(q!='\"'&&q!=\"'\")return;while(s[i]!=q){if(s[i]==\"\\n\")return;const[r,m,j]=$escape(s,q.charCodeAt(),i);if(r<0)return;m?l.push(...$bytes(String.fromCodePoint(r))):l.push(r);i=j;if(q==\"'\")break}return s[i]==q&&[l,i+1]}",
		"$unquote":   `const $unquote=s=>{const[l,n]=$quote(s)||[];return n==s.length?[typeof l=="string"?l:$text(l,$stray),true]:["",false]}`,
		"$quotation": `const $quotation=s=>{const l=$quote(s);return l?s.slice(0,l[1]):""}`,
		"$unescape":  `const $unescape=(s,q)=>{const[r,m,i]=$escape(s,q,0);return[r,m,s.slice(i)]}`,
	})
}
