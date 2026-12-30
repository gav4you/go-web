package emit

// These pieces read JSON as encoding/json of Go 1.27 does. First $scan goes over the whole
// text and says whether it is JSON. If it isn't, nothing is read. Then a reader takes the
// value that stands at the place f.i of the text f.s, and puts it into h[k].
//
// Each type gets a reader that is put together from the pieces below. A part that doesn't
// fit is left out, the rest is still read, and the first mistake is the error in the end.
//
// Go reads 10,000 levels of values inside values. That is more than a browser can do with
// functions that call themselves. So a reader of something with parts only puts an object
// into the list f.o: go reads the next part, end comes after the last one, and k is the name
// or the number of the part, for the path in an error. $read does one part after the other,
// in the order of the text.
func init() {
	addPieces(map[string]string{
		// $scan returns where the value ends that begins at i. If it isn't JSON, it returns a
		// number for the reason, see $words, the place, and what belongs there, if it is in
		// null, true or false. A text that ends too early has the reason 0, and there the place
		// can be before the end. d is how many arrays and objects are open already.
		"$scan": `const $scan=(s,i,d=0)=>{const o=[],run=/[^"\\\x00-\x1f]*/y,esc=/\\(?:["\\/bfnrt]|u[\da-fA-F]{4})/y,num=/-?(?:(?:0|[1-9]\d*)(?:\.(?!\d)|(?:\.\d+)?(?:e[-+]?\d*)?))?/iy;let key,m,j;const blank=()=>{let c;while((c=s.charCodeAt(i))==32||c==10||c==13||c==9)i++;return c};for(;;){let c=blank();if(key&&c!=34)return[2,i];if(c==34){for(i++;;){run.lastIndex=i;run.test(s);i=esc.lastIndex=run.lastIndex;if(s[i]=='"')break;if(s[i]!="\\")return[3,i];if(!esc.test(s))return[/^\\(u[\da-fA-F]{0,3})?$/.test(s.slice(i,i+9))?0:4,i];i=esc.lastIndex}i++}else if(c==45||c>47&&c<58){num.lastIndex=i;m=num.exec(s)[0];j=i+m.length;if(/\D$/.test(m))return j<s.length?[5,j]:[0,i];i=j}else if(m={110:"null",116:"true",102:"false"}[c]){for(j=0;j<m.length;j++,i++)if(s[i]!=m[j])return[6,i,"in literal "+m+" (expecting '"+m[j]+"')"]}else if(c==123||c==91){if(o.length+d>9999)return[7,i];i++;if(blank()!=c+2){o.push(c+2);key=c==123;continue}i++}else return[1,i];if(key){if(blank()!=58)return[8,i];i++;key=false;continue}for(;;){const t=o[o.length-1];if(!t)return i;c=blank();if(c==44){i++;key=t==125;break}if(c!=t)return[t==125?9:10,i];o.pop();i++}}}`,
		// $check does so for a whole text s, and returns null if it is JSON.
		"$check": `const $check=(s,d)=>{let x=$scan(s,0,d);if(x>=0){const q=/[^ \t\r\n]/g;q.lastIndex=x;x=(x=q.exec(s))&&[12,x.index]}return x}`,
		// $syntax makes the error for what $scan returned. The words come when somebody asks
		// for them. a is how many bytes Go has seen before s.
		"$syntax": `const $syntax=(s,[w,i,l=""],a=0)=>{if(i==s.length)w=0;const c=w==4?s.slice(i,i+(l?13:7)):w?String.fromCodePoint(s.codePointAt(i)):"",n=$byteLen(c);return $go{encoding/json.syntaxError}(w||13,a+$byteLen(s.slice(0,i))+(w==4?Math.min(n,c[1]=="u"?6:2):n),c,l)}`,
		"$words":  `const $words=(w,c,l)=>{if(w==4){const t=[...$decode($bytes(c).slice(0,l?12:c[1]=="u"?6:2),56320)];return"invalid "+(l||"escape sequence")+" "+(t.every(c=>c!=" "&&c!="\x60"&&c!="\ufffd"&&$IsPrint(c.codePointAt(0)))?"\x60"+t.join("")+"\x60":'"'+t.map(c=>c.charCodeAt(0)>>10==55?"\\x"+(c.charCodeAt(0)&255).toString(16):$quoted(c,'"',$IsPrint).slice(1,-1)).join("")+'"')+" in string"}return{7:"exceeded max depth",13:"unexpected end of JSON input",14:"object member name must be a string",15:"missing value after object key"}[w]||w&&"invalid character "+$quoted(c,"'",$IsPrint)+" "+(l||[,"looking for beginning of value","looking for beginning of object key string","in string",,"in numeric literal",,,"after object key","after object key:value pair","after array element","after array value","after top-level value"][w])||""}`,

		// $next goes to the next value or name, or to the end of an array or object, and
		// returns its first letter. The others take what stands there: a string, the text of a
		// number, or the text of any value. What comes here is JSON, so they needn't look closely.
		"$next":   `const $next=f=>{let c;while((c=f.s.charCodeAt(f.i))<33||c==44||c==58)f.i++;return c}`,
		"$close":  `const $close=(s,i)=>{let b;do{b=i=s.indexOf('"',i+1);while(s[--b]=="\\");}while((i-b)%2<1);return i+1}`,
		"$string": `const $string=f=>{const x=f.s.slice(f.i+1,(f.i=$close(f.s,f.i))-1);return x.includes("\\")?$str(JSON.parse('"'+x+'"')):x}`,
		"$token":  `const $token=f=>{const i=f.i;let c;do c=f.s.charCodeAt(++f.i);while(c>42&&c!=44&&c!=93&&c<102);return f.s.slice(i,f.i)}`,
		"$skip":   `const $skip=f=>{$next(f);const i=f.i;return f.s.slice(i,f.i=$scan(f.s,i))}`,

		// $wrong notes a mistake: the value v doesn't fit the type t. i is the place that Go
		// names, and e an error with the reason. $miss does so for a value of another kind
		// than the type takes. null changes nothing there.
		"$wrong": `const $wrong=(f,v,t,i,e=null)=>{f.e||=$go{encoding/json.typeError}(v,t,$byteLen(f.s.slice(0,i)),f.o.length?f.t:"",f.o.map(x=>(""+x.k).replace(/~/g,"~0").replace(/\//g,"~1")).join("."),e)}`,
		"$sort":  `const $sort=c=>({34:"string",91:"array",102:"bool",110:"null",116:"bool",123:"object"})[c]||"number"`,
		"$miss":  `const $miss=(f,t,e)=>{const c=$next(f),i=f.i;$skip(f);c==110||$wrong(f,$sort(c),t,c==91||c==123?i+1:f.i,e)}`,

		"$rbool": `const $rbool=t=>(f,h,k)=>{const c=$next(f);c==116?(f.i+=4,h[k]=true):c==102?(f.i+=5,h[k]=false):$miss(f,t)}`,
		"$rtext": `const $rtext=t=>(f,h,k)=>{$next(f)==34?h[k]=$string(f):$miss(f,t)}`,
		// g makes a value of the text of a number, or returns undefined if it doesn't fit.
		"$rnum":    `const $rnum=(t,g)=>(f,h,k)=>{const c=$next(f);if(c==45||c>47&&c<58){const x=$token(f),n=g(x);n===undefined?$wrong(f,"number "+x,t,f.i):h[k]=n}else $miss(f,t)}`,
		"$finite":  `const $finite=x=>{x=$number(x);return x-x==0?x:undefined}`,
		"$parsed":  `const $parsed=b=>x=>{const[v,e]=$readFloat(x,b);return e?undefined:v}`,
		"$integer": `const $integer=b=>{const u=b<0,h=2**(u?-b:b-1),r=u?/^0*\d{1,20}$/:/^[-+]?0*\d{1,20}$/;return x=>{if(r.test(x)){const n=x.length<16?+x+0:BigInt(x);if(n>=(u?0:-h)&&n<h){const y=Number(n);return Number.isSafeInteger(y)?y:n}}}}`,
		// With the option string, the value stands in a string of its own. $truth is g for a
		// bool there, and $inner reads the text in the text x.
		"$rquote":  `const $rquote=(t,g)=>(f,h,k)=>{if($next(f)==34){const i=f.i,x=$string(f);if(x!="null"){const n=g(x,f,t,i);n===undefined||(h[k]=n)}}else $miss(f,t)}`,
		"$counted": `const $counted=g=>(x,f,t)=>{const n=g(x);n===undefined&&$wrong(f,"number "+x,t,f.i);return n}`,
		"$truth":   `const $truth=(x,f,t,i)=>x=="true"||(x=="false"?false:$wrong(f,"string "+f.s.slice(i,f.i),t,f.i,$go{encoding/json.noSyntax}()))`,
		"$inner":   `const $inner=(x,f,t)=>{let e=x&&x[0]!='"'?[2,0]:$scan(x,0),m;if(e>=0){if(e<x.length)e=[6,e,"after string value"];else{const r=/\\(?:u([\da-fA-F]{4})|[^])/g;while(m=r.exec(x))if(parseInt(m[1],16)>>11==27)/^\\u[dD][89abAB]..\\u[dD][c-fC-F]..$/.test(x.slice(m.index,m.index+12))?r.lastIndex+=6:e=[4,m.index,"surrogate pair"];if(e>=0)return JSON.parse(x)}}const y=$syntax(x,e);y.$.Offset=0;$wrong(f,"string",t,f.i,y)}`,
		// A json.Number is the text of a number, as it stands in the JSON. Its errors never say
		// where it is.
		"$rnumber":  `const $rnumber=(f,h,k)=>{const c=$next(f),x=$skip(f),y=c==34?JSON.parse(x):c==45||c<58?x:0;if(c!=110)y===0||!$isNumber(y)?f.e||=$go{encoding/json.typeError}($sort(c)+(y===0?"":" "+x),"json.Number",0,"","",y===0?null:$go{encoding/json.noSyntax}()):h[k]=y}`,
		"$rquoted":  `const $rquoted=(f,h,k)=>{const c=$next(f);c==34||c==110?$rnumber(f,h,k):($skip(f),f.e||=$go{encoding/json.typeError}($sort(c),"json.Number",0,"","",null))}`,
		"$isNumber": `const $isNumber=s=>/^-?(0|[1-9]\d*)(\.\d+)?([eE][-+]?\d+)?$/.test(s)`,

		// Like Go, $rlist reads into the elements that are there, up to the capacity, and into a
		// longer copy after that. A list can be a part of its own elements, and then their JSON
		// changes it. So this takes the same steps as Go 1.27: the list has all its capacity
		// until the end, and is looked up anew for each element. Nothing changes a $Slice that
		// something else may have, too.
		"$rlist": `const $rlist=(t,r,z,w,dup)=>{const all=({a,o,c,u})=>{for(let j=o;j<o+c;j++)if(a[j]===undefined)a[j]=z();return new $Slice(a,o,c,c,u)};return(f,h,k)=>{const b=$next(f);if(b==110){f.i+=4;h[k]=$nil}else if(b!=91)$miss(f,t);else{f.i++;let i=0,{c}=h[k]=all(h[k]);f.o.push({go(){let l=h[k];if(i==c){if(l.n==l.c)l=new $Slice($items(l,dup),0,0,$room(l.n+1,l.n,w),1);l=h[k]=all(l);c=l.c}if(i>=l.n)$panic("reflect: slice index out of range");this.k=i;r(f,l.a,l.o+i++)},end(){if(!i)return h[k]=$list([]);const{a,o,c,u}=h[k];if(i>c)$panic("reflect: slice length out of range in SetLen");h[k]=new $Slice(a,o,i,c,u)}})}}}`,
		// More elements than an array has are left out, and the ones that are missing get zero.
		"$rfix": `const $rfix=(t,r,z,set)=>(f,h,k)=>{if($next(f)==91){f.i++;const o=h[k];f.o.push({k:-1,go(){++this.k<o.length?r(f,o,this.k):$skip(f)},end(){for(let i=this.k;++i<o.length;)set?set(o[i],z()):o[i]=z()}})}else $miss(f,t)}`,
		// q makes a key of a name, or returns undefined if it is none. A name that is a text
		// needs no q.
		"$rmap": `const $rmap=(t,r,z,q,m)=>(f,h,k)=>{const c=$next(f);if(c==110){f.i+=4;h[k]=null}else if(c!=123)$miss(f,t);else{f.i++;h[k]||=m?m():new Map;let n,x;f.o.push({go(){this.end();const i=f.i,s=this.k=$string(f);n=q?q(f,s,i):s;n===undefined?$skip(f):r(f,x=[(m&&h[k].has(n),z())],0)},end(){x&&h[k].set(n,x[0]);x=0}})}}`,
		"$rkey": `const $rkey=(t,g)=>(f,s)=>{const n=g(s);return n===undefined?s=="null"?0:$wrong(f,"number "+s,t,f.i):n}`,
		// $rkeyed is for keys with a method UnmarshalText, $rkeyless for those that no text can
		// give, and $rkeyface for interfaces with methods, where Go looks no further than to
		// where the name begins.
		"$rkeyed":    `const $rkeyed=(z,g)=>(f,s,i)=>{const x=[z()],e=g(x,0,$handed(f,s,i));if(!e)return x[0];f.e||=e}`,
		"$rkeybytes": `const $rkeybytes=t=>(f,s)=>{const[b,e]=$go{encoding/json.decoded}($nil,s);if(!e)return b;$wrong(f,"string",t,f.i,e)}`,
		"$rkeyless":  `const $rkeyless=t=>f=>$wrong(f,"string",t,f.i)`,
		"$rkeyface":  `const $rkeyface=t=>(f,s,i)=>{const x=f.o.pop();$wrong(f,"string",t,i);f.o.push(x)}`,
		"$rkeyptr":   `const $rkeyptr=(q,b)=>(f,s,i)=>{const x=q?q(f,s,i):s;return x===undefined||!b?x:{$:x}}`,
		// $rptr is for pointers to structs and arrays, and $rbox for others. With the option
		// string, a pointer becomes nil if "null" stands there and that was no mistake.
		"$rptr": `const $rptr=(r,z)=>(f,h,k)=>{if($next(f)==110){f.i+=4;h[k]=null}else{h[k]||=z();r(f,h,k)}}`,
		"$rbox": `const $rbox=(r,z)=>(f,h,k)=>{if($next(f)==110){f.i+=4;h[k]=null}else r(f,h[k]||={$:z()},"$")}`,
		// A pointer that Go can follow, but not change.
		"$rshut": `const $rshut=r=>(f,h,k)=>{const n=$next(f)==110;if(n||!h[k])$panic("reflect: reflect.Value.Set"+(n?"Zero":"")+" using value obtained using unexported field");r(f,h,k)}`,
		"$rnull": `const $rnull=r=>(f,h,k)=>{$next(f);const i=f.i,e=f.e;f.e=null;r(f,h,k);f.e||f.s.slice(i,f.i)!='"null"'||(h[k]=null);f.e=e||f.e}`,
		// g returns the fields: for each name the property, its reader, and 1 if the case of the
		// name counts. If no field has a name, the first one counts whose name is the same for q.
		"$robj": `const $robj=(t,g,q=$fold)=>{let m,l;const y=(m,a={__proto__:null})=>{for(const n in m)m[n][2]||(a[q(n)]??=m[n]);return a};return(f,h,k)=>{if($next(f)==123){f.i++;const o=h[k];m||=g();f.o.push({go(){const n=this.k=$string(f),e=m[n]||(l||=y(m))[q(n)];if(e)e[1](f,o,e[0]);else{f.u&&(f.e||=f.u(n));$skip(f)}}})}else $miss(f,t)}}`,
		"$fold": `const $fold=s=>s.replace(/\u0131/g,"\ud800").toUpperCase().toLowerCase()+s.length`,
		// $rvia is for the field of an embedded struct. w goes there, and makes what a pointer
		// leads to on the way. Go can't do that if the name of its type isn't exported, and for
		// such a pointer $rhide makes the error.
		"$rvia":  `const $rvia=(w,r)=>(f,h,k)=>r(f,w(h),k)`,
		"$rhide": `const $rhide=(w,r,t)=>(f,h,k)=>{const o=w(h);if(o)r(f,o,k);else{const c=$next(f),i=f.i;$skip(f);$wrong(f,$sort(c),t,i,$go{encoding/json.noPointer}())}}`,

		// What a path in an error ends with, for UnmarshalTypeError.
		"$numbered": `const $numbered=s=>/(^|\.)\d+$/.test(s)`,

		"$rnone": `const $rnone=t=>f=>{$miss(f,t)}`,

		// A list of bytes is a string in base64, but an ordinary list is fine, too.
		"$rbytes": `const $rbytes=(t,r)=>(f,h,k)=>{const c=$next(f);if(c==91)r(f,h,k);else if(c==110){f.i+=4;h[k]=$nil}else if(c!=34)$miss(f,t);else{const[b,e]=$go{encoding/json.decoded}(h[k],$string(f));e?$wrong(f,"string",t,f.i,e):h[k]=b}}`,

		// $rown and $rsaid are for types with a method UnmarshalJSON or UnmarshalText, which g
		// calls. $seat is the pointer to h[k]. Go gives UnmarshalText a part of the whole JSON,
		// so that there is room for the quote behind it.
		"$seat":   `const $seat=(h,k)=>k==="$"?h:$ref(h,k)`,
		"$rown":   `const $rown=g=>(f,h,k)=>{const e=g(h,k,$list($bytes($skip(f))));f.e||=e}`,
		"$rsaid":  `const $rsaid=(t,g)=>(f,h,k)=>{if($next(f)==34){const i=f.i,e=g(h,k,$handed(f,$string(f),i));f.e||=e}else $miss(f,t,$go{encoding/json.noString}())}`,
		"$handed": `const $handed=(f,s,i)=>{const b=$bytes(s),n=b.length;return f.s.slice(i,f.i).includes("\\")?$wide(b,1):new $Slice([...b,34],0,n,n+1)}`,

		// A time.Time has methods for its JSON, but Go goes a way of its own, with other words.
		"$rtime":    `const $rtime=(f,h,k)=>{if($next(f)==34){const[t,e]=$go{time.readRFC3339}($string(f));e?f.e||=e:Object.assign(h[k],t)}else $miss(f,"time.Time")}`,
		"$rkeytime": `const $rkeytime=(f,s)=>{const[t,e]=$go{time.readRFC3339}(s);if(!e)return t;f.e||=e}`,

		// What an interface without methods gets depends on the JSON. g returns the classes for a
		// bool, a string, a number, an object and an array, and the readers of the last two. f.n
		// makes something else of a number.
		"$rany":  `const $rany=g=>{let l;return(f,h,k)=>{if($rheld(f,h,k))return;h[k]=null;const c=$next(f);l||=g();if(c==110)f.i+=4;else if(c==34)h[k]=new l[1]($string(f));else if(c==123)l[5](f,h[k]=new l[3](null),"$");else if(c==91)l[6](f,h[k]=new l[4]($nil),"$");else if(c==116||c==102){f.i+=c==116?4:5;h[k]=new l[0](c==116)}else{const x=$token(f);if(f.n)h[k]=f.n(x);else{const n=$finite(x);n===undefined&&$wrong(f,"number "+x,"float64",f.i);h[k]=new l[2](n??0)}}}}`,
		"$rface": `const $rface=t=>(f,h,k)=>{if(!$rheld(f,h,k)){h[k]=null;const c=$next(f),i=f.i;$skip(f);c==110||$wrong(f,$sort(c),t,i)}}`,
		// If there is a pointer in the interface already, Go reads into what it leads to, and
		// puts the pointer back in the end. Only null makes the interface nil, or what a pointer
		// to a pointer leads to.
		"$rheld": `const $rheld=(f,h,k)=>{const x=h[k],p=x&&x.$&&x.$reads;if(p&&(p[3]||$next(f)!=110)){const n=f.o.length;p[0](f,p[2]?x:x.$,"$");$then(f,n,()=>h[k]=x);return 1}}`,
		"$then":  `const $then=(f,n,g)=>{const x=f.o[n];if(x){const e=x.end;x.end=()=>{e?.call(x);g()}}else g()}`,

		// $read puts what the text s says into h[k] and returns an error or null. t is the name
		// of the type without its package.
		"$read":     `const $read=(s,h,k,r,t,n,u)=>{h[k];let x=$check(s);if(x)return $syntax(s,x);const f={s,i:0,e:null,o:[],t,n,u};r(f,h,k);while(x=f.o[f.o.length-1])($next(f)|32)==125?(f.i++,f.o.pop(),x.end?.()):x.go();return f.e}`,
		"$readList": `const $readList=(b,h,k,r,t)=>$read($text($items(b)),h,k,r,t)`,
		// $readInto is for a pointer p that may be nil, with the name n. g is one of the two above,
		// and b is set if p leads to something else than a struct or an array.
		"$readInto": `const $readInto=(g,s,p,r,t,n,b)=>p?g(s,b?p:[p],b?"$":0,r,t):$go{encoding/json.invalidError}("nil "+n)`,
		// The function itself takes anything, and only finds out here what that is.
		"$unmarshalBytes": `const $unmarshalBytes=(b,v)=>$unmarshal($text($items(b)),v)`,
		"$unmarshal":      `const $unmarshal=(s,v,n,u)=>{const p=v&&v.$reads;return p&&v.$?$read(s,p[2]?v:v.$,"$",p[0],p[1],n,u):$go{encoding/json.invalidError}(v?(p?"nil ":"non-pointer ")+v.$name:"")}`,

		// For a Decoder, and for the functions that take JSON as it is.
		"$rnext":      `const $rnext=(d,h,k,r,t)=>{h[k];const[s,e]=$go{encoding/json.nextValue}(d);return e||$read(s,h,k,r,t,d.number,d.strict)}`,
		"$firstValue": `const $firstValue=(v,b,p,d,eof)=>{let h=v.half,size=2048;if(h?.p!=p){v.i+=p-v.from;if(p<v.from||p>v.to){v.text="";v.i=0;v.to=p}v.from=p;v.done="";v.half=h={o:[],p}}for(;;){const s=v.text,x=$scan(s,v.i,d,h),rest=p+b.n-v.to,more=x>=0?x==s.length&&/\d/.test(s[x-1]):!x[0]||x[1]+13>s.length;if(x>=0&&(!more||!rest&&eof)){const t=v.done+s.slice(v.i,x),n=$byteLen(t);v.i=x;v.from=p+n;v.half=null;return[t,n,0,"",""]}const t=s.slice(v.i,h.i);v.done+=t;v.from+=$byteLen(t);v.i=h.i;if(more&&rest){const o=b.o+v.to-p,e=Math.min(rest,size*=2),l=/[\udc80-\udcff]{0,3}$/u.exec(s.slice(-4))[0];v.text=s.slice(h.i,s.length-l.length)+$text([...$bytes(l),...b.a.slice(o,o+e)],$stray);v.i=0;v.to+=e}else if(!eof&&(x>=0||!x[0]||x[1]==s.length))return["",0,13,"",""];else{const e=$syntax(s.slice(v.i),[x[0],x[1]-v.i,x[2]],v.from-p).$;v.half=null;return["",e.Offset,e.why,e.near,e.part]}}}`,
		"$unquoted":   `const $unquoted=s=>$str(JSON.parse(s))`,
		"$Valid":      `const $Valid=b=>!$check($text($items(b),1))`,
	})
}
