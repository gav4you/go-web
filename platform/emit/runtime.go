package emit

import "regexp"

// runtimeName finds references between the pieces of the runtime.
var runtimeName = regexp.MustCompile(`\$[a-zA-Z]\w*`)

// runtime holds the JavaScript that translated code needs. Every piece is only
// downloaded by pages that use it.
//
// Rules that all pieces keep: integers never become -0, strings never hold half
// a character, and what can't be done exactly throws an Error instead of giving
// a different answer than Go.
var runtime = map[string]string{
	// Failing. The texts are those of Go's own panics where Go has one.
	"$panic": `const $panic=m=>{throw Error(m)}`,
	"$range": `const $range=(i,n)=>$panic("index out of range ["+i+"] with length "+n)`,

	// Integers with 64 bits: int, int64, uint and uint64.
	"$int":  `const $int=n=>Number.isSafeInteger(n)?n+0:$panic("integer too large for exact arithmetic in a browser")`,
	"$uint": `const $uint=n=>n<0?$panic("unsigned integer below zero, which wraps around in Go but not in a browser"):$int(n)`,
	"$fit":  `const $fit=(n,a,b)=>n>=a&&n<=b?n+0:$panic("this float doesn't fit the integer type, and Go doesn't say what comes out")`,
	"$div":  `const $div=(a,b)=>b?Math.trunc(a/b)+0:$panic("integer divide by zero")`,
	"$mod":  `const $mod=(a,b)=>b?a%b+0:$panic("integer divide by zero")`,
	"$shl":  `const $shl=(a,n)=>n<0?$panic("negative shift amount"):a&&$int(a*2**n)`,
	"$shr":  `const $shr=(a,n)=>n<0?$panic("negative shift amount"):Math.floor(a/2**Math.min(n,99))`,
	"$lsh":  `const $lsh=(a,n)=>n<0?$panic("negative shift amount"):n<32?a<<n:0`,
	"$bits": `const $bits=(op,a,b)=>{const x=BigInt(a),y=BigInt(b);return Number(op=="&"?x&y:op=="|"?x|y:op=="^"?x^y:x&~y)+0}`,
	"$and":  `const $and=(a,b)=>(a|0)==a&&(b|0)==b?a&b:$bits("&",a,b)`,
	"$or":   `const $or=(a,b)=>(a|0)==a&&(b|0)==b?a|b:$int($bits("|",a,b))`,
	"$xor":  `const $xor=(a,b)=>(a|0)==a&&(b|0)==b?a^b:$int($bits("^",a,b))`,
	"$clr":  `const $clr=(a,b)=>(a|0)==a&&(b|0)==b?a&~b:$bits("&^",a,b)`,

	// Slices. A $Slice is a window on an Array: offset o, length n, capacity c.
	"$Slice": `class $Slice{constructor(a,o,n,c){this.a=a;this.o=o;this.n=n;this.c=c}toJSON(){return this===$nil?null:this.a.slice(this.o,this.o+this.n)}}`,
	"$nil":   `const $nil=new $Slice([],0,0,0)`,
	"$list":  `const $list=a=>new $Slice(a,0,a.length,a.length)`,
	"$make":  `const $make=(n,c,z)=>n<0||c<n?$panic("makeslice: len out of range"):new $Slice(Array.from({length:n},z),0,n,c)`,
	"$at":    `const $at=(s,i)=>i>=0&&i<s.n?s.a[s.o+i]:$range(i,s.n)`,
	"$set":   `const $set=(s,i,v)=>{i>=0&&i<s.n||$range(i,s.n);s.a[s.o+i]=v}`,
	"$aat":   `const $aat=(a,i)=>i>=0&&i<a.length?a[i]:$range(i,a.length)`,
	"$aset":  `const $aset=(a,i,v)=>{i>=0&&i<a.length||$range(i,a.length);a[i]=v}`,
	"$cut":   `const $cut=(s,i,j=s.n)=>j<0||j>s.c?$panic("slice bounds out of range [:"+j+"] with capacity "+s.c):i<0||i>j?$panic("slice bounds out of range ["+i+":"+j+"]"):j>s.n?$panic("slicing past the length of a slice is not supported in a browser"):s===$nil?s:new $Slice(s.a,s.o+i,j-i,s.c-i)`,
	// $append takes the new elements as an Array, and the size of one, see $room.
	// dup copies an element when the elements move to a new Array and could be
	// changed in place.
	"$append": `const $append=(s,v,z,dup)=>{const n=s.n+v.length;if(!v.length)return s;if(n<=s.c){for(let i=0;i<v.length;i++)s.a[s.o+s.n+i]=v[i];return new $Slice(s.a,s.o,n,s.c)}const a=s.a.slice(s.o,s.o+s.n);if(dup)for(let i=0;i<a.length;i++)a[i]=dup(a[i]);for(const x of v)a.push(x);return new $Slice(a,0,n,$room(n,s.c,z))}`,
	// Whether two slices share their elements after an append depends on how much
	// room there was. $room gives the capacity that Go gives a slice with n
	// elements that had room for c: the next step of its growth, rounded up to one
	// of the sizes in which Go divides memory. z is the size of an element in
	// bytes, below zero if there are pointers in it.
	"$room":  `const $room=(n,c,z)=>{let r=n>2*c?n:2*c;if(n<=2*c&&c>255)for(r=c;(r+=r+768>>2)<n;);const w=Math.abs(z),b=r*w,h=z<0&&b>512?8:0;return b?Math.floor((b>32760?Math.ceil(b/8192)*8192:$sizes.find(x=>x>=b+h)-h)/w):n}`,
	"$sizes": `const $sizes=(()=>{let n=0;const f=(k,s)=>[...s].map(c=>n+=k*parseInt(c,36));return[...f(8,"111122222222222222444444448888"),...f(128,"11111122233125646321aa245ba6gg5bamlbw")]})()`,
	"$wide":  `const $wide=(a,z)=>new $Slice(a,0,a.length,$room(a.length,0,z))`,
	"$copy":  `const $copy=(d,s,dup)=>{const n=Math.min(d.n,s.n),v=s.a.slice(s.o,s.o+n);for(let i=0;i<n;i++)d.a[d.o+i]=dup?dup(v[i]):v[i];return n}`,
	"$items": `const $items=(s,dup)=>{const v=s.a.slice(s.o,s.o+s.n);return dup?v.map(x=>dup(x)):v}`,

	// Maps.
	"$get":  `const $get=(m,k,z)=>m&&m.has(k)?m.get(k):z`,
	"$get2": `const $get2=(m,k,z)=>m&&m.has(k)?[m.get(k),true]:[z,false]`,
	"$put":  `const $put=(m,k,v)=>{m?m.set(k,v):$panic("assignment to entry in nil map")}`,

	// Strings. Go counts bytes of UTF-8. JavaScript counts pieces of UTF-16.
	"$width": `const $width=c=>{const p=c.codePointAt(0);return p<128?1:p<2048?2:p<65536?3:4}`,
	"$ascii": `const $ascii=s=>/^[\x00-\x7f]*$/.test(s)`,
	"$len":   `const $len=s=>{if($ascii(s))return s.length;let n=0;for(const c of s)n+=$width(c);return n}`,
	"$bytes": `const $bytes=s=>[...new TextEncoder().encode(s)]`,
	"$text":  `const $text=a=>{try{return new TextDecoder("utf-8",{fatal:true,ignoreBOM:true}).decode(Uint8Array.from(a))}catch{$panic("these bytes are not valid UTF-8, which a browser can't keep in a string")}}`,
	"$byte":  `const $byte=(s,i)=>{if($ascii(s))return i>=0&&i<s.length?s.charCodeAt(i):$range(i,s.length);const b=$bytes(s);return i>=0&&i<b.length?b[i]:$range(i,b.length)}`,
	"$sub":   `const $sub=(s,i,j=$len(s))=>{const n=$len(s);j<0||j>n?$panic("slice bounds out of range [:"+j+"] with length "+n):(i<0||i>j)&&$panic("slice bounds out of range ["+i+":"+j+"]");return n==s.length?s.slice(i,j):$text($bytes(s).slice(i,j))}`,
	"$rune":  `const $rune=r=>r>=0&&r<55296||r>57343&&r<1114112?String.fromCodePoint(r):"\ufffd"`,
	"$less":  `const $less=(a,b)=>{const x=a[Symbol.iterator](),y=b[Symbol.iterator]();for(;;){const p=x.next(),q=y.next();if(q.done)return false;if(p.done)return true;const d=p.value.codePointAt(0)-q.value.codePointAt(0);if(d)return d<0}}`,
	"$min":   `const $min=a=>a.reduce((x,y)=>$less(y,x)?y:x)`,
	"$max":   `const $max=a=>a.reduce((x,y)=>$less(x,y)?y:x)`,

	// Errors.
	"$error": `const $error=m=>({Error:m})`,
	"$why":   `const $why=e=>e?e.Error:$panic("invalid memory address or nil pointer dereference")`,

	// Packages strings and strconv.
	"$space":  `const $space="\\t-\\r \\x85\\xa0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000"`,
	"$trim":   `const $trim=s=>s.replace(RegExp("^["+$space+"]+|["+$space+"]+$","g"),"")`,
	"$fields": `const $fields=s=>$list(s.split(RegExp("["+$space+"]+")).filter(x=>x))`,
	"$split":  `const $split=(s,p)=>$list(p?s.split(p):[...s])`,
	"$join":   `const $join=(s,p)=>$items(s).join(p)`,
	"$index":  `const $index=(s,p)=>{const i=s.indexOf(p);return i<0?i:$len(s.slice(0,i))}`,
	"$swap":   `const $swap=(s,a,b)=>a?s.split(a).join(b):b+[...s].map(c=>c+b).join("")`,
	// Browsers turn some letters into two when they change case. Go never does: it
	// has other capitals for Greek letters with a small iota, and keeps the rest.
	"$case":  `const $case=(s,f)=>$ascii(s)?f(s):[...s].map(c=>{const t=f(c);if([...t].length<2)return t;if(c=="\u0130")return"i";const x=String.fromCharCode(c.charCodeAt(0)+(c<"\u1fb0"?8:9));return x.toLowerCase()==c?x:c}).join("")`,
	"$lower": `const $lower=s=>$case(s,x=>x.toLowerCase())`,
	"$upper": `const $upper=s=>$case(s,x=>x.toUpperCase())`,
	"$atoi":  `const $atoi=s=>{const n=+s,m=Number.MAX_SAFE_INTEGER,e=t=>$error("strconv.Atoi: parsing "+JSON.stringify(s)+": "+t);return/^[+-]?[0-9]+$/.test(s)?Number.isSafeInteger(n)?[n+0,null]:[n<0?-m:m,e("value out of range")]:[0,e("invalid syntax")]}`,

	// Package encoding/json. $parse returns what JSON.parse returns, or an error.
	"$parse": `const $parse=s=>{try{return[JSON.parse(s),null]}catch{return[null,$error("invalid JSON")]}}`,
	"$str":   `const $str=s=>s.toWellFormed?s.toWellFormed():s.replace(/[\ud800-\udbff](?![\udc00-\udfff])|(?<![\ud800-\udbff])[\udc00-\udfff]/g,"\ufffd")`,
	"$print": `const $print=v=>JSON.stringify(v).replace(/[<>&\u2028\u2029]/g,c=>"\\u"+c.charCodeAt(0).toString(16).padStart(4,"0"))`,
}
