package emit

import (
	"regexp"
	goruntime "runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// runtimeName finds references between the pieces of the runtime, and to functions
// of the directory library.
var runtimeName = regexp.MustCompile(`\$go\{[^}]*\}|\$[a-zA-Z]\w*`)

// runtime holds the JavaScript that translated code needs. Every piece is only
// downloaded by pages that use it. In a piece, $go{errors.New} is a function of the
// directory library, and the names in special are properties of the classes that
// interfaces.go describes.
//
// Rules that all pieces keep: integers never become -0 and are a BigInt only
// where a number doesn't have all digits, strings never hold half a character,
// and what can't be done exactly throws an Error instead of giving a different
// answer than Go. None asks Object.is for -0: Firefox 79 can take 0 for -0 there
// just after it has compiled a function.
var runtime = map[string]string{
	// Failing. The texts are those of Go's own panics where Go has one.
	// A panic keeps in $ what recover would give: nothing for a text, 0 for an error of
	// Go's runtime, whose text begins with "runtime error: ", 1 for one of these without
	// that, and a value in an interface. null is a limit of a browser, which stops the
	// page where Go would go on, so nothing catches it.
	"$panic": `const $panic=m=>{throw Error(m)}`,
	"$fault": `const $fault=(m,k=0)=>{const e=Error(m);e.$=k;throw e}`,
	"$limit": `const $limit=m=>$fault(m,null)`,
	"$throw": `const $throw=x=>$fault(x?x.$say():"panic called with nil argument",x||` + nilPanic + `)`,
	// What Go says about places outside of a list. Below 0, it doesn't tell the length.
	"$range":   `const $range=(i,n)=>$fault("index out of range ["+i+"]"+(i<0?"":" with length "+n))`,
	"$outside": `const $outside=(s,what,n)=>$fault("slice bounds out of range ["+s+"]"+(what?" with "+what+" "+n:""))`,

	// Integers with 64 bits: int, int64, uint and uint64. A number holds them up to
	// 2^53-1 either way, and a BigInt beyond that, which is slower but has every
	// digit. So there is one form for each integer, and equal ones are === equal.
	// Operations overflow like in Go. u is set for unsigned types.
	"$wrap": `const $wrap=(n,u)=>{n=u?BigInt.asUintN(64,n):BigInt.asIntN(64,n);const x=Number(n);return Number.isSafeInteger(x)?x:n}`,
	"$big":  `const $big=(k,a,b,u)=>{if(k>2&&!b)$fault("integer divide by zero");a=BigInt(a);b=BigInt(b);return $wrap(k?k==1?a-b:k==2?a*b:k==3?a/b:a%b:a+b,u)}`,
	"$add":  `const $add=(a,b,u)=>{if(typeof a=="number"&&typeof b=="number"){const n=a+b;if(Number.isSafeInteger(n))return n}return $big(0,a,b,u)}`,
	"$dif":  `const $dif=(a,b,u)=>{if(typeof a=="number"&&typeof b=="number"){const n=a-b;if(Number.isSafeInteger(n)&&!(u&&n<0))return n}return $big(1,a,b,u)}`,
	"$mul":  `const $mul=(a,b,u)=>{if(typeof a=="number"&&typeof b=="number"){const n=a*b;if(Number.isSafeInteger(n))return n+0}return $big(2,a,b,u)}`,
	"$div":  `const $div=(a,b,u)=>typeof a=="number"&&typeof b=="number"&&b?Math.trunc(a/b)+0:$big(3,a,b,u)`,
	// With integers up to 2^53-1 no step of this is rounded, and % is slower.
	"$mod":   `const $mod=(a,b,u)=>typeof a=="number"&&typeof b=="number"&&b?a-Math.trunc(a/b)*b:$big(4,a,b,u)`,
	"$plain": `const $plain=(a,b)=>typeof a=="number"&&typeof b=="number"`,
	"$shl":   `const $shl=(a,n,u)=>{if(n<0)$fault("negative shift amount");if(n>63)return 0;const x=$plain(a,n)?a*2**n:.5;return Number.isSafeInteger(x)?x:$wrap(BigInt(a)<<BigInt(n),u)}`,
	"$shr":   `const $shr=(a,n)=>{if(n<0)$fault("negative shift amount");n=n>64?64:n;return $plain(a,n)?Math.floor(a/2**n):$wrap(a>>BigInt(n),a>0)}`,
	"$lsh":   `const $lsh=(a,n)=>n<0?$fault("negative shift amount"):n<32?a<<n:0`,
	"$short": `const $short=(a,b)=>a>=-2147483648&&a<=2147483647&&b>=-2147483648&&b<=2147483647`,
	"$and":   `const $and=(a,b,u)=>$short(a,b)?a&b:$wrap(BigInt(a)&BigInt(b),u)`,
	"$or":    `const $or=(a,b,u)=>$short(a,b)?a|b:$wrap(BigInt(a)|BigInt(b),u)`,
	"$xor":   `const $xor=(a,b,u)=>$short(a,b)?a^b:$wrap(BigInt(a)^BigInt(b),u)`,
	"$clr":   `const $clr=(a,b,u)=>$short(a,b)?a&~b:$wrap(BigInt(a)&~BigInt(b),u)`,
	"$least": `const $least=(...a)=>{let m=a[0];for(const x of a)if(x<m)m=x;return m}`,
	"$most":  `const $most=(...a)=>{let m=a[0];for(const x of a)if(x>m)m=x;return m}`,
	// Conversions: to another integer with 64 bits, to one with at most 32 of them,
	// from a float, and to a float32, which must not be rounded twice.
	"$as":     `const $as=(n,u)=>typeof n=="bigint"||u&&n<0?$wrap(BigInt(n),u):n`,
	"$low":    `const $low=n=>typeof n=="bigint"?Number(BigInt.asIntN(32,n)):n`,
	"$fit":    `const $fit=(n,a,b)=>n>=a&&n<=b?n+0:$limit("this float doesn't fit the integer type, and Go doesn't say what comes out")`,
	"$whole":  `const $whole=(x,u)=>{const n=$fit(Math.trunc(x),u?0:-(2**63),u?18446744073709549568:9223372036854774784);return Number.isSafeInteger(n)?n:BigInt(n)}`,
	"$single": `const $single=n=>Math.fround(typeof n=="bigint"?Number(n>>11n|(n&2047n?1n:0n))*2048:n)`,

	// Slices. A $Slice is a window on an Array: offset o, length n, capacity c. If the
	// Array comes from append or a conversion, Go doesn't promise how much room it has,
	// and u is 1.
	"$Slice": `class $Slice{constructor(a,o,n,c,u){this.a=a;this.o=o;this.n=n;this.c=c;this.u=u}toJSON(){return this===$nil?null:this.a.slice(this.o,this.o+this.n)}}`,
	"$nil":   `const $nil=new $Slice([],0,0,0)`,
	"$list":  `const $list=a=>new $Slice(a,0,a.length,a.length)`,
	"$make":  `const $make=(n,c,z)=>n<0||c<n?$fault("makeslice: "+(n<0?"len":"cap")+" out of range"):n>=2**32?$limit("a browser can't have a list with "+n+" elements"):new $Slice($fill(n,z),0,n,c)`,
	// Chrome gives an Array slow elements if it has to have more than 32 million at once.
	"$fill": `const $fill=(n,z)=>{const a=n<1e7?Array(n):[];for(let i=0;i<n;i++)a[i]=z();return a}`,
	"$at":   `const $at=(s,i)=>i>=0&&i<s.n?s.a[s.o+i]:$range(i,s.n)`,
	"$set":  `const $set=(s,i,v)=>{i>=0&&i<s.n||$range(i,s.n);s.a[s.o+i]=v}`,
	"$aat":  `const $aat=(a,i)=>i>=0&&i<a.length?a[i]:$range(i,a.length)`,
	"$aset": `const $aset=(a,i,v)=>{i>=0&&i<a.length||$range(i,a.length);a[i]=v}`,
	// A part of a slice, which can go on behind its length. The Array has no elements there
	// if nobody has made some yet: z is their value, or a function that gives it.
	"$cut":    `const $cut=(s,i,j=s.n,z,what="capacity")=>{const c=$upto(s,j);j<0?$outside(":"+j):j>c?$outside(":"+j,what,c):i<0?$outside(i+":"):i>j&&$outside(i+":"+j);return $window(s,i,j,c,z,s.u)}`,
	"$cut3":   `const $cut3=(s,i,j,k,z,what="capacity")=>{const c=$upto(s,k);k<0?$outside("::"+k):k>c?$outside("::"+k,what,c):j<0?$outside(":"+j+":"):j>k?$outside(":"+j+":"+k):i<0?$outside(i+"::"):i>j&&$outside(i+":"+j+":");return $window(s,i,j,k,z)}`,
	"$window": `const $window=(s,i,j,k,z,u)=>{for(const a=s.a,n=s.o+j;a.length<n;)a.push(typeof z=="function"?z():z);return s===$nil?s:new $Slice(s.a,s.o+i,j-i,k-i,u)}`,
	"$upto":   `const $upto=(s,j)=>s.u&&s.o+j>s.a.length?$limit("this slice goes on behind everything that was written to its list, and Go doesn't say how much room there is"):s.c`,
	"$cap":    `const $cap=s=>s.u?$limit("Go doesn't say how much room there is in a list that append or a conversion has made"):s.c`,
	// $append takes the new elements as an Array, and the size of one, see $room.
	// dup copies an element when the elements move to a new Array and could be
	// changed in place. set changes the element that is already in a place, if
	// something may point to it.
	"$append": `const $append=(s,v,z,dup,set)=>{const n=s.n+v.length;if(!v.length)return s;if(n<=s.c){for(let i=0,k=s.o+s.n;i<v.length;i++,k++)set&&s.a[k]?set(s.a[k],v[i]):s.a[k]=v[i];return new $Slice(s.a,s.o,n,s.c,s.u)}const a=s.a.slice(s.o,s.o+s.n);if(dup)for(let i=0;i<a.length;i++)a[i]=dup(a[i]);for(const x of v)a.push(x);return new $Slice(a,0,n,$room(n,s.c,z),1)}`,
	// Whether two slices share their elements after an append depends on how much
	// room there was. $room gives the capacity that Go gives a slice with n
	// elements that had room for c: the next step of its growth, rounded up to one
	// of the sizes in which Go divides memory. z is the size of an element in
	// bytes, below zero if there are pointers in it.
	"$room":  `const $room=(n,c,z)=>{let r=n>2*c?n:2*c;if(n<=2*c&&c>255)for(r=c;(r+=r+768>>2)<n;);const w=Math.abs(z),b=r*w,h=z<0&&b>512?8:0;return b?Math.floor((b>32760?Math.ceil(b/8192)*8192:$sizes.find(x=>x>=b+h)-h)/w):n}`,
	"$sizes": `const $sizes=(()=>{let n=0;const f=(k,s)=>[...s].map(c=>n+=k*parseInt(c,36));return[...f(8,"111122222222222222444444448888"),...f(128,"11111122233125646321aa245ba6gg5bamlbw")]})()`,
	"$wide":  `const $wide=(a,z)=>new $Slice(a,0,a.length,$room(a.length,0,z),1)`,
	"$copy":  `const $copy=(d,s,dup)=>{const n=Math.min(d.n,s.n),v=s.a.slice(s.o,s.o+n);for(let i=0;i<n;i++)d.a[d.o+i]=dup?dup(v[i]):v[i];return n}`,
	// $move is $copy for elements that something may point to. It starts at the
	// end where the two overlap, so that nothing is read after it was changed.
	"$move":  `const $move=(d,s,set)=>{const n=Math.min(d.n,s.n),down=s.a===d.a&&s.o<d.o;for(let i=0;i<n;i++){const k=down?n-1-i:i;set(d.a[d.o+k],s.a[s.o+k])}return n}`,
	"$wipe":  `const $wipe=(s,z,set)=>{for(let i=s.o,n=i+s.n;i<n;i++)set?set(s.a[i],z()):s.a[i]=z()}`,
	"$items": `const $items=(s,dup)=>{const v=s.a.slice(s.o,s.o+s.n);return dup?v.map(x=>dup(x)):v}`,

	// Maps.
	"$get":  `const $get=(m,k,z)=>m&&m.has(k)?m.get(k):z`,
	"$get2": `const $get2=(m,k,z)=>m&&m.has(k)?[m.get(k),true]:[z,false]`,
	// $each goes over the entries of a map to which the loop may add some. Go ends
	// after a while. A Map would go on as long as there are new ones.
	"$each": `function*$each(m){let n=m?.size;for(const e of m||[]){if(!n--)return;yield e}}`,
	// $iterate calls f with the body of a loop, which returns nothing to go on. state is 1
	// between two rounds, 2 while the body runs, 0 when it has ended the loop, and 3 later.
	"$iterate": `const $iterate=(f,body)=>{let state=1,next;f((a,b)=>{const s=state;state=2;if(s!=1)$ranged(s);next=body(a,b);state=next===undefined?1:0;return state>0});if(state==2)$ranged(4);state=3;return next}`,
	"$ranged":  `const $ranged=k=>$fault("range function "+(k>3?"recovered a loop body panic and did not resume panicking":"continued iteration after "+["function for loop body returned false",,"loop body panic","whole loop exit"][k]))`,
	"$put":     `const $put=(m,k,v)=>{m?m.set(k,v):$fault("assignment to entry in nil map",1)}`,

	// Strings. Go counts bytes of UTF-8, and JavaScript pieces of UTF-16. $utf8 gives
	// the bytes b of a text, or null if it has only ASCII, where both counts are the
	// same. Finding that out means reading all of the text, and a loop may ask for each
	// byte. So $utf8 remembers what it knows: for each place k in the program that
	// asks, see look, and for the last long texts. Just looking for a text among
	// others can take a while, too: a browser compares two texts of one length letter
	// by letter, unless they are one and the same. So each place also keeps the very
	// text that it asked for. The bytes can be given if they are known.
	"$width": `const $width=c=>{const p=c.codePointAt(0);return p<128?1:p<2048?2:p<65536?3:4}`,
	"$ascii": `const $ascii=s=>/^[\x00-\x7f]*$/.test(s)`,
	"$utf8":  `const $utf8=(()=>{const at={},last=[];return(s,k,b)=>{const x=at[k];if(x?.s===s){x.s=s;return x}const long=s.length>64,i=long?last.findIndex(e=>e.s===s):-1,e={s,b:i<0?b!==undefined?b:$ascii(s)?null:new TextEncoder().encode(s):last[i].b};if(long){i<0||last.splice(i,1);last.unshift(e)>8&&last.pop()}return at[k]=e}})()`,
	// $unit says where byte number i of a text is in JavaScript. For that it counts
	// once, at every 64th byte, and keeps this with the bytes, which are shared by
	// all parts of a text.
	"$unit":  `const $unit=(t,i)=>{const b=t.b,w=c=>c>>6==2?0:c>239?2:1;if(i<b.length&&b[i]>>6==2)$half();const u=b.buffer.units||=(()=>{const a=new Uint8Array(b.buffer),u=[a];let n=0;for(let i=0;i<=a.length;i++){i&63||u.push(n);n+=w(a[i])}return u})(),at=i=>{let n=u[1+(i>>6)];for(let k=i&~63;k<i;k++)n+=w(u[0][k]);return n};return at(b.byteOffset+i)-(t.o??=at(b.byteOffset))}`,
	"$half":  `const $half=()=>$limit("these bytes are not valid UTF-8, which a browser can't keep in a string")`,
	"$len":   `const $len=(s,k)=>($utf8(s,k).b??s).length`,
	"$bytes": `const $bytes=s=>[...new TextEncoder().encode(s)]`,
	"$text":  `const $text=a=>{try{return new TextDecoder("utf-8",{fatal:true,ignoreBOM:true}).decode(Uint8Array.from(a))}catch{$half()}}`,
	"$byte":  `const $byte=(s,k,i)=>{const b=$utf8(s,k).b,n=(b??s).length;return i>=0&&i<n?b?b[i]:s.charCodeAt(i):$range(i,n)}`,
	"$sub":   `const $sub=(s,k,i,j)=>{const t=$utf8(s,k),b=t.b,n=(b??s).length;j??=n;j<0?$outside(":"+j):j>n?$outside(":"+j,"length",n):i<0?$outside(i+":"):i>j&&$outside(i+":"+j);if(i==j)return"";const r=b?s.slice($unit(t,i),$unit(t,j)):s.slice(i,j);if(r.length>64)$utf8(r,"",b&&b.subarray(i,j));return r}`,
	"$rune":  `const $rune=r=>r>=0&&r<55296||r>57343&&r<1114112?String.fromCodePoint(r):"\ufffd"`,
	"$less":  `const $less=(a,b)=>{const x=a[Symbol.iterator](),y=b[Symbol.iterator]();for(;;){const p=x.next(),q=y.next();if(q.done)return false;if(p.done)return true;const d=p.value.codePointAt(0)-q.value.codePointAt(0);if(d)return d<0}}`,
	"$more":  `const $more=(a,b)=>$less(b,a)`,
	"$min":   `const $min=a=>{let m=a[0];for(const x of a)if($less(x,m))m=x;return m}`,
	"$max":   `const $max=a=>{let m=a[0];for(const x of a)if($less(m,x))m=x;return m}`,

	// Interfaces, see interfaces.go. $same is ==. In $to and the others, x is a value,
	// t a class, k the property that says whether a type has the methods of an interface,
	// and i and n are the names of types.
	"$type": `const $type=()=>class{constructor(v){this.$=v}}`,
	"$same": `const $same=(a,b)=>a&&b?a.constructor===b.constructor&&(a.$eq?a.$eq(b.$):a.$===b.$):a===b`,
	"$to":   `const $to=(x,t,i)=>x instanceof t?x.$:$fault("interface conversion: "+i+" is "+(x?x.$name:"nil")+", not "+t.prototype.$name,1)`,
	"$has":  `const $has=(x,t,z)=>x instanceof t?[x.$,true]:[z,false]`,
	"$into": `const $into=(x,k,n)=>x?x[k]===1?x:$fault("interface conversion: "+x.$name+" is not "+n+": missing method "+x[k],1):$some(x,n)`,
	"$some": `const $some=(x,n)=>x||$fault("interface conversion: interface is nil, not "+n,1)`,
	"$fits": `const $fits=(x,k)=>(k?x?.[k]===1:x!==null)?[x,true]:[null,false]`,
	"$bind": `const $bind=(x,m)=>x[m].bind(x)`,
	// Go looks at the arguments of a call before it notices that there is no value.
	"$none":       `const $none=new Proxy({},{get:()=>()=>$fault("invalid memory address or nil pointer dereference")})`,
	"$canCompare": `const $canCompare=x=>!x.$odd`,

	// Packages strings and strconv.
	"$space":  `const $space="\\t-\\r \\x85\\xa0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000"`,
	"$trim":   `const $trim=s=>{const w=RegExp("["+$space+"]");let i=0,j=s.length;while(i<j&&w.test(s[i]))i++;while(i<j&&w.test(s[j-1]))j--;return s.slice(i,j)}`,
	"$fields": `const $fields=s=>$list(s.split(RegExp("["+$space+"]+")).filter(x=>x))`,
	"$split":  `const $split=(s,p)=>$list(p?s.split(p):[...s])`,
	"$join":   `const $join=(s,p)=>$items(s).join(p)`,
	"$index":  `const $index=(s,p)=>{const i=s.indexOf(p);return i<0?i:$len(s.slice(0,i))}`,
	"$swap":   `const $swap=(s,a,b)=>a?s.split(a).join(b):b+[...s].map(c=>c+b).join("")`,
	// Every browser has the letters of its own version of Unicode, and turns some of
	// them into two when it changes their case. Go never does. So only ASCII is left
	// to the browser, and the other letters come from the tables of Go, see letters.
	"$case":  `const $case=(t,f)=>{let m;return s=>{if($ascii(s))return f.call(s);if(!m){m=new Map;const v=t.split(" ").map(x=>parseInt(x,36));for(let i=0,c=0;i<v.length;i+=3){c+=v[i];for(let n=v[i+1];n>1;n-=2,c+=1+n%2)m.set(String.fromCodePoint(c),String.fromCodePoint(c+v[i+2]))}}return[...s].map(c=>m.get(c)??c).join("")}}`,
	"$lower": `const $lower=$case("` + letters(unicode.ToLower) + `","".toLowerCase)`,
	"$upper": `const $upper=$case("` + letters(unicode.ToUpper) + `","".toUpperCase)`,
	"$atoi":  `const $atoi=s=>{const d=/^[+-]?[0-9]+/.exec(s)?.[0],n=+d;if(d===s&&Number.isSafeInteger(n))return[n+0,null];const b=BigInt(d??0),w=$wrap(b);return b*b>=2n**128n||d===s&&b!=w?[b<0?-(2n**63n):2n**63n-1n,$go{strconv.rangeError}("Atoi",s)]:d===s?[w,null]:[0,$go{strconv.syntaxError}("Atoi",s)]}`,
	"$once":  `const $once=(f,c=x=>x)=>{let s=0,v;return()=>{if(s==1)$limit("all goroutines are asleep - deadlock!");if(!s){s=1;v=f();s=2}return c(v)}}`,

	// Functions of package math whose results are exact in Go. An infinity counts more
	// than NaN for Max and Min.
	"$fmax":         `const $fmax=(a,b)=>a==1/0||b==1/0?1/0:Math.max(a,b)`,
	"$fmin":         `const $fmin=(a,b)=>a==-1/0||b==-1/0?-1/0:Math.min(a,b)`,
	"$fdim":         `const $fdim=(a,b)=>a-b<=0?0:a-b`,
	"$finf":         `const $finf=n=>n<0?-1/0:1/0`,
	"$fisinf":       `const $fisinf=(a,n)=>n>=0&&a==1/0||n<=0&&a==-1/0`,
	"$fmodf":        `const $fmodf=a=>[Math.trunc(a),a%1]`,
	"$fround":       `const $fround=a=>{const t=Math.trunc(a);return Math.abs(a-t)<.5?t:t+Math.sign(a)}`,
	"$froundtoeven": `const $froundtoeven=a=>{const t=Math.trunc(a),d=Math.abs(a-t);return d<.5||d==.5&&t%2==0?t:t+Math.sign(a)}`,
	"$fsignbit":     `const $fsignbit=a=>$real(a)<0||1/a<0`,
	"$fcopysign":    `const $fcopysign=(a,b)=>$fsignbit(b)?-Math.abs(a):Math.abs(a)`,
	// JavaScript has only one NaN, and an engine changes its bits as it likes.
	"$real":             `const $real=a=>a==a?a:$limit("page code can't know the bits of NaN")`,
	"$bits":             `const $bits=new DataView(new ArrayBuffer(8))`,
	"$ffloat64bits":     `const $ffloat64bits=a=>{$bits.setFloat64(0,$real(a));return $wrap(BigInt($bits.getUint32(0))*4294967296n+BigInt($bits.getUint32(4)),1)}`,
	"$ffloat64frombits": `const $ffloat64frombits=n=>{const b=BigInt(n);$bits.setUint32(0,Number(b/4294967296n));$bits.setUint32(4,Number(b%4294967296n));return $bits.getFloat64(0)}`,
	"$ffloat32bits":     `const $ffloat32bits=a=>{$bits.setFloat32(0,$real(a));return $bits.getUint32(0)}`,
	"$ffloat32frombits": `const $ffloat32frombits=n=>{$bits.setUint32(0,n);return $bits.getFloat32(0)}`,

	// println writes a float64 as in Go 1.27: in its shortest form, and with an
	// exponent for more than six digits before the point.
	// $f32 gives the shortest number that is the same float32. For that it looks for
	// the first digits between the two places where the next ones begin.
	"$f32":   `const $f32=v=>{let m=Math.abs(v)*2**149,e=-151;if(!(m&&m<1/0))return v;for(;m>=1<<24;m/=2)e++;m=BigInt(m);const s=e<0?5n**BigInt(-e):2n**BigInt(e),a=m*4n*s,l=a-(m==1n<<23n&&e>-151?1n:2n)*s,h=a+2n*s,i=m%2n<1n;for(let u=10n**BigInt((a+"").length-1);;u/=10n){const d=a/u*u,p=d+u,o=d>l||i&&d==l,q=p<h||i&&p==h;if(o||q)return Math.sign(v)*Number((o&&(!q||a-d<p-a||a-d==p-a&&d/u%2n<1n)?d:p)+"e"+Math.min(e,0))}}`,
	"$float": `const $float=v=>{const s=v.toExponential(),e=+s.slice(s.indexOf("e")+1);return!v&&1/v<0?"-0":v-v!==0?v!=v?"NaN":v>0?"+Inf":"-Inf":e<-4||e>5?s.replace(/e.(?=\d$)/,"$&0"):""+v}`,

	// Digits, for numbers.go in library/strconv. $shortest and $digits give them and the
	// exponent of the first one. $near gives the integer that is nearest to v*10**k, the
	// even one if two are. toFixed and its relatives would take the larger one there.
	"$based":     `const $based=(n,b)=>n.toString(b)`,
	"$basedUint": `const $basedUint=$based`,
	// No float64 has more than 1,074 digits behind the point, and Firefox can't have
	// integers with a million digits.
	"$near":     `const $near=(v,k)=>{if(k>1074)return $near(v,1074)+"0".repeat(k-1074);let e=0;for(;v%1;e++)v*=2;const n=BigInt(v)*10n**BigInt(Math.max(k,0)),d=2n**BigInt(e)*10n**BigInt(Math.max(-k,0)),q=n/d,r=n%d*2n;return""+(r>d||r==d&&q%2n?q+1n:q)}`,
	"$shortest": `const $shortest=(v,b)=>{const[m,e]=(b<64?$f32(v):v).toExponential().split("e");return[m.replace(".",""),+e]}`,
	// The shortest text of a number that is just below a power of ten can be this power.
	"$digits":     `const $digits=(v,n,b)=>{if(n<1)return $shortest(v,b);if(!v)return["0".repeat(n),0];let[m,e]=$shortest(v,64);m=="1"&&$near(v,n-e).length<=n&&e--;let s=$near(v,n-1-e);if(s.length>n){e++;s=s.slice(0,n)}return[s,e]}`,
	"$fixed":      `const $fixed=(v,p)=>{const s=$near(v,p).padStart(p+1,"0"),n=s.length-p;return p?s.slice(0,n)+"."+s.slice(n):s}`,
	"$positional": `const $positional=(s,e)=>e<0?"0."+"0".repeat(-1-e)+s:s.length-1>e?s.slice(0,e+1)+"."+s.slice(e+1):s+"0".repeat(e+1-s.length)`,
	"$scientific": `const $scientific=(s,e,c)=>s[0]+(s[1]?"."+s.slice(1):"")+String.fromCharCode(c)+(e<0?"-":"+")+(""+Math.abs(e)).padStart(2,"0")`,
	"$size":       `const $size=s=>s.length`,
	"$trimmed":    `const $trimmed=s=>s.replace(/(?!^)0+$/,"")`,
	"$capital":    `const $capital=s=>s.toUpperCase()`,
	// Which letters are printable depends on the version of Unicode. So this takes the
	// table of Go, and only reads it when there is a letter outside of Latin-1.
	"$quoted":  `const $quoted=(s,q,f)=>q+[...s].map(c=>{const p=c.codePointAt(0),h=(n,l)=>"\\"+l+p.toString(16).padStart(n,"0");return c==q||c=="\\"?"\\"+c:f(p)?c:p>6&&p<14?"\\"+"abtnvfr"[p-7]:p<32||p==127?h(2,"x"):p<65536?h(4,"u"):h(8,"U")}).join("")+q`,
	"$IsPrint": `const $IsPrint=(()=>{let t;return p=>{if(p<161)return p>31&&p<127;if(!t){let n=161,k=0;t=[];for(const c of"` + printable() + `"){const x=parseInt(c,36);k=k*18+x%18;x<18&&(t.push(n+=k),k=0)}}let i=0,j=t.length;while(i<j){const m=i+j>>1;t[m]>p?j=m:i=m+1}return i%2==0}})()`,
	"$broad":   `const $broad=r=>/\p{Zs}/u.test($rune(r))`,

	// Package fmt. The numbers of $kindOf, $accessTo and $try are those of show.go in
	// library/fmt.
	"$repeat":       `const $repeat=(s,n)=>n<0?$fault("strings: negative Repeat count",1):s&&s.repeat(Number(n))`,
	"$letters":      `const $letters=s=>[...s].length`,
	"$first":        `const $first=(s,n)=>n<0?s:[...s].slice(0,n).join("")`,
	"$after":        `const $after=(s,n)=>s.slice(n)`,
	"$portion":      `const $portion=(s,i,j)=>s.slice(i,j)`,
	"$unitAt":       `const $unitAt=(s,i)=>s.charCodeAt(i)`,
	"$pointAt":      `const $pointAt=(s,i)=>s.codePointAt(i)`,
	"$zeros":        `const $zeros=(s,n)=>s.padStart(n,"0")`,
	"$letter":       `const $letter=x=>$rune(x)`,
	"$unsigned":     `const $unsigned=x=>(x<0?BigInt.asUintN(64,BigInt(x)):x).toString(16).toUpperCase()`,
	"$kindOf":       `const $kindOf=x=>x.$kind`,
	"$partsOf":      `const $partsOf=x=>f=>{let i=0;for(const y of x.$parts())if(!f(i++,y))return}`,
	"$leadsTo":      `const $leadsTo=x=>x.$parts()[0]??null`,
	"$accessTo":     `const $accessTo=(x,i)=>+(x.$hide?.[i]??0)`,
	"$fieldName":    `const $fieldName=(x,i)=>x.$labels[i]`,
	"$faceName":     `const $faceName=(x,i)=>x.$faces[i]??x.$faces[0]`,
	"$typeOf":       `const $typeOf=x=>x.$name`,
	"$asInt":        `const $asInt=x=>x.$`,
	"$asFloat":      `const $asFloat=x=>x.$`,
	"$asText":       `const $asText=x=>x.$`,
	"$asBytes":      `const $asBytes=x=>Array.isArray(x.$)?$list(x.$):x.$`,
	"$word":         `const $word=x=>""+x.$`,
	"$target":       `const $target=x=>x.$aim&&x.$!==null?x.$aim===1?1:2:0`,
	"$reach":        `const $reach=(x,e)=>x.$aim(e)`,
	"$isNilPointer": `const $isNilPointer=x=>x.$===null&&x.$kind==8`,
	// Nothing has an address in JavaScript. So each thing gets one when it is asked for.
	"$addressOf": `const $addressOf=(()=>{const all=new WeakMap;let next=0xc000010000;return({$:v})=>{if(v===null||v===$nil)return 0;const s=v instanceof $Slice,a=s?v.a:v;if(!all.has(a)){all.set(a,next);next+=4096}return all.get(a)+(s?v.o*8:0)}})()`,
	"$entries":   `const $entries=(m,f=(a,b)=>a<b)=>[...m||[]].sort((p,q)=>f(p[0],q[0])?-1:1)`,
	"$try":       `const $try=(f,again)=>{try{return[f(),null,0]}catch(e){if(again)throw e;return $cause(e)}}`,
	// $cause says what a panic is: its text, or the value in an interface that the page
	// panicked with, and 1 or 2 for these.
	"$cause": `const $cause=e=>{const k=e.$;if(e instanceof TypeError)return["runtime error: invalid memory address or nil pointer dereference",null,1];if(e.constructor!==Error||k===null)throw e;return k&&k!==1?["",k,2]:[(k===0?"runtime error: ":"")+e.message,null,1]}`,
	// A browser's console only has whole lines. What Print leaves without an end is
	// shown when the page's code has ended.
	"$out": `const $out=(()=>{let r="";const f=()=>{r&&console.log(r);r=""};return s=>{r+=s;const i=r.lastIndexOf("\n");i<0||(console.log(r.slice(0,i)),r=r.slice(i+1));r&&Promise.resolve().then(f)}})()`,

	// Package encoding/json.
	"$str":   `const $str=s=>s.replace(/[\ud800-\udfff]/gu,"\ufffd")`,
	"$print": `const $print=v=>JSON.stringify(v).replace(/[<>&\u2028\u2029]/g,c=>"\\u"+c.charCodeAt(0).toString(16).padStart(4,"0"))`,
}

// addPieces adds pieces to the runtime. Two with the same name would be a mistake that
// only some pages show.
func addPieces(list map[string]string) {
	for name, code := range list {
		if runtime[name] != "" {
			panic("emit: two pieces of the runtime have the name " + name)
		}
		runtime[name] = strings.TrimSpace(code)
	}
}

// printable lists where the letters that Go can print begin and end, after the first
// 161: how far each place is from the one before, with base 18. All digits of a number
// but the last one have 18 more, so that nothing has to stand between two numbers.
func printable() string {
	const first, digits = 161, "0123456789abcdefghijklmnopqrstuvwxyz"
	var out []byte
	last, on := rune(first), true
	for r := rune(first); r <= unicode.MaxRune; r++ {
		if strconv.IsPrint(r) != on {
			number := []byte{digits[(r-last)%18]}
			for n := (r - last) / 18; n > 0; n /= 18 {
				number = append(number, digits[18+n%18])
			}
			slices.Reverse(number)
			out = append(out, number...)
			last, on = r, !on
		}
	}
	return string(out)
}

// nilPanic is what $fault gets for panic(nil). The text of this error has "runtime
// error: " in front since Go 1.27.
var nilPanic = func() string {
	if strings.HasPrefix(new(goruntime.PanicNilError).Error(), "runtime error: ") {
		return "0"
	}
	return "1"
}()

// letters lists the letters that f changes, as numbers with base 36. There are
// three for each run of letters that change by the same amount: how far it is
// from the end of the run before, twice the number of letters plus one if only
// every second one belongs to it, and the amount.
func letters(f func(rune) rune) string {
	type run struct{ from, letters, step, by int }
	var runs []run
	var all []rune
	for _, r := range unicode.CaseRanges {
		for c := r.Lo; c <= r.Hi; c++ {
			all = append(all, rune(c))
		}
	}
	slices.Sort(all)
	for _, c := range all {
		c, by := int(c), int(f(c)-c)
		if by == 0 {
			continue
		}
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
	var out []string
	end := 0
	for _, r := range runs {
		for _, n := range []int{r.from - end, 2*r.letters + r.step - 1, r.by} {
			out = append(out, strconv.FormatInt(int64(n), 36))
		}
		end = r.from + r.letters*r.step
	}
	return strings.Join(out, " ")
}
