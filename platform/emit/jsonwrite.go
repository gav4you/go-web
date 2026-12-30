package emit

// These pieces write JSON as encoding/json of Go 1.27 does. A writer takes the value v and
// adds to the text f.s. h[k] is where v stands, for a method that needs its address.
//
// Like a reader, the writer of something with parts only puts an object into the list f.o,
// with the number of parts and a function for each of them, and $write does one after the
// other. f.c is the comma, if one belongs in front of the next part. The first mistake is
// the end, and f.e has it.
func init() {
	addPieces(map[string]string{
		"$write": `const $write=(w,v,p,l)=>{const f={s:"",o:[],e:null,c:"",p};w(f,v);let x;while(!f.e&&(x=f.o[f.o.length-1]))x.i<x.n?x.g(x.i++):(f.s+=x.z,f.c=",",f.o.pop());return f.e?[$nil,f.e]:[$wide($bytes(l?l(f.s):f.s),1),null]}`,
		// $open begins something with n parts.
		"$open": `const $open=(f,b,n,g)=>{if(f.o.length>9999)return f.e=$go{encoding/json.syntaxError}(7,$byteLen(f.s)+1,"","");f.s+=b[0];f.c="";f.o.push({i:0,n,g,z:b[1]})}`,
		"$item": `const $item=(f,w,v,h,k)=>{f.s+=f.c;f.c=",";w(f,v,h,k)}`,

		"$wbool":  `const $wbool=(f,v)=>{f.s+=v}`,
		"$wtext":  `const $wtext=(f,v)=>{f.s+=(f.p||$print)(v)}`,
		"$wfloat": `const $wfloat=(f,v)=>{v-v==0?f.s+=!v&&1/v<0?"-0":v:f.e=$go{encoding/json.valueError}(v!=v?"NaN":v>0?"+Inf":"-Inf")}`,
		"$wreal":  `const $wreal=(f,v)=>$wfloat(f,$f32(v))`,
		// With the option string, the value stands in a string of its own.
		"$wquote":  `const $wquote=w=>(f,v,h,k)=>{const s=f.s;f.s="";w(f,v,h,k);f.s=s+JSON.stringify(f.s)}`,
		"$wnumber": `const $wnumber=q=>(f,v)=>{const x=v||"0";$isNumber(x)?f.s+=q?'"'+x+'"':x:f.e=$go{encoding/json.numberError}(q?'"'+x+'"':x)}`,
		"$wlist":   `const $wlist=w=>(f,v)=>{v===$nil?f.s+="null":v.n?$open(f,"[]",v.n,i=>$item(f,w,v.a[v.o+i],v.a,v.o+i)):f.s+="[]"}`,
		"$wfix":    `const $wfix=w=>(f,v)=>{$open(f,"[]",v.length,i=>$item(f,w,v[i],v,i))}`,
		"$wbytes":  `const $wbytes=(f,v)=>{f.s+=v===$nil?"null":'"'+btoa($items(v).map(c=>String.fromCharCode(c)).join(""))+'"'}`,
		// The names of a map come in their order. q makes the name of a key that is no text, or
		// notes a mistake. Go makes all names before it writes one of them, and copies the
		// elements then. With texts as keys, it looks for each element when its turn comes, and
		// if a method can have taken it out by then, that is what $wfound is for. $wsame is for
		// keys that are texts and still go the other way.
		"$wmap":   `const $wmap=(w,q,g)=>(f,v)=>{let l;if(!v)f.s+="null";else if(!v.size)f.s+="{}";else $open(f,"{}",v.size,i=>{if(!l){l=[];for(const[k,x]of v){l.push([q?q(f,k):k,x]);if(f.e)return}l.sort((a,b)=>$less(a[0],b[0])?-1:1)}const[n,x]=l[i];$item(f,$wtext,n);f.s+=":";w(f,q?x:g?g(v,n):v.get(n))})}`,
		"$wfound": `const $wfound=(m,k)=>m.has(k)?m.get(k):$go{encoding/json.gone}("reflect.Value.Set")`,
		"$wsame":  `const $wsame=(f,k)=>k`,
		// The names of numbers with a fraction, of bytes, and of what is in an interface.
		"$wkeynum":   `const $wkeynum=w=>(f,k)=>{const s=f.s;f.s="";w(f,k);const n=f.s;f.s=s;return n}`,
		"$wkeybytes": `const $wkeybytes=(f,k)=>k===$nil?$wnameless(f):$wkeynum($wbytes)(f,k).slice(1,-1)`,
		"$wkey":      `const $wkey=(f,k)=>k?k.$called(f,k.$):$wnameless(f)`,
		"$wkeyany":   `const $wkeyany=c=>(f,k)=>k instanceof c&&k.$-k.$==0?$wnameless(f):$wkey(f,k)`,
		"$wkeyheld":  `const $wkeyheld=g=>(f,v,h,k)=>v&&v.$===null&&v.$kind==8?g(f,v,h,k):$wkey(f,v)`,
		// What gives no text can't be a name. Go says where the object is, in parts of a path.
		"$wnameless": `const $wnameless=f=>{const o=[],s=f.s;let t;for(let i=0;i<s.length;i++){const c=s[i],n=o.length-1;if(c=='"'){const j=$close(s,i);t=s.slice(i,j);i=j-1}else if(c==":")o[n]=JSON.parse(t);else if(c==",")o[n]===+o[n]&&o[n]++;else if(c=="{"||c=="[")o.push(c=="["?0:"");else if(c=="}"||c=="]")o.pop()}o.pop();f.e=$go{encoding/json.namelessError}($wpath(o.map(x=>"/"+(""+x).replace(/~/g,"~0").replace(/\//g,"~1")).join("")),$byteLen(s)+1)}`,
		// $wpath leaves out the middle of a path that has more than 100 bytes.
		"$wpath": `const $wpath=p=>{const b=$bytes(p),n=b.length;if(n<=100)return p;let i=b.lastIndexOf(47,49),j=b.indexOf(47,n-50);if(i<1)i=50;j=j<0?n-50:j+1;while(b[i]>>6==2)i--;while(b[j]>>6==2)j++;const x=b.slice(i,j).filter(c=>c==47).length;return $text(b.slice(0,i),1)+(x&&b[i]==47?"":"\u2026")+(x>1?"/\u2026/":x?"/":"")+(!x||b[j-1]==47?"":"\u2026")+$text(b.slice(j),1)}`,
		"$wptr":  `const $wptr=w=>(f,v)=>{v?w(f,v):f.s+="null"}`,
		"$wbox":  `const $wbox=w=>(f,v)=>{v?w(f,v.$,v,"$"):f.s+="null"}`,
		// g returns the fields: for each its name, the property, its writer, what says that it
		// is left out, and how to get to the embedded struct that it is in.
		"$wobj": `const $wobj=g=>{let l;return(f,v)=>{l||=g();$open(f,"{}",l.length,i=>{const[n,k,w,z,q]=l[i],o=q?q(v):v;if(o&&!(z&&z(o[k],o,k))){f.s+=f.c+n;f.c=",";w(f,o[k],o,k)}})}}`,
		// What a method MarshalJSON gives has to be JSON, and stands there without blanks between
		// its parts. b are its bytes, or e is an error, t the type for a message. Go looks at such a
		// text in another way than at one that it reads, and so $recheck has other words for a
		// letter after an element of an array, and another place for a number that ends too early.
		"$wraw":    `const $wraw=(f,[b,e],t)=>{if(!e){const s=$text($items(b));if(!(e=$recheck(s,f.o.length,()=>$byteLen(f.s)-(f.s.endsWith(",")&&/^[ \t\r\n]*[\]}]/.test(s)))))f.s+=$compact(s).replace(f.p?/[\u2028\u2029]/g:/[<>&\u2028\u2029]/g,c=>"\\u"+c.charCodeAt(0).toString(16).padStart(4,"0"))}if(e)f.e=$go{encoding/json.marshalError}(e,t,"MarshalJSON")}`,
		"$recheck": `const $recheck=(s,d,a)=>{const x=$check(s,d);if(x){if(x[0]==10)x[0]=11;if(!x[0]&&s[x[1]]!="\\")x[1]+=s.slice(x[1]).replace(/\D+$/,"").length;return $syntax(s,x,a?.())}}`,
		"$checked": `const $checked=b=>{const s=$text($items(b)),e=$recheck(s);return[e?"":s,e||null]}`,
		"$compact": `const $compact=s=>{let t="",i=0,j;while((j=s.indexOf('"',i))>=0){const e=$close(s,j);t+=s.slice(i,j).replace(/\s+/g,"")+s.slice(j,e);i=e}return t+s.slice(i).replace(/\s+/g,"")}`,
		// The methods MarshalText and AppendText give a text. Go lets AppendText add to all that
		// is there already.
		"$wsaid":    `const $wsaid=(f,[b,e],t,m)=>{if(!e)return $text($items(b),1);f.e=$go{encoding/json.marshalError}(e,t,m);return""}`,
		"$wmore":    `const $wmore=(f,g,t)=>{const a=$bytes(f.s+'"'),n=a.length,[b,e]=g($wide([...a],1)),l=$items(b);if(!e&&l.length<n)$fault("slice bounds out of range ["+n+":"+l.length+"]");if(!e&&a.some((c,i)=>l[i]!=c))$limit("page code can't let a method AppendText change what is in front of its text");return $wsaid(f,[$list(l.slice(n)),e],t,"AppendText")}`,
		"$wtime":    `const $wtime=(f,v)=>$wtext(f,$wkeytime(f,v))`,
		"$wkeytime": `const $wkeytime=(f,v)=>$wsaid(f,$go{time.strict}(v),"*time.Time","MarshalJSON")`,
		"$wnone":    `const $wnone=t=>f=>{f.e=$go{encoding/json.typeless}(t)}`,
		// The type of a value in an interface knows its writer.
		"$wheld":   `const $wheld=g=>(f,v,h,k)=>v&&v.$===null&&v.$kind==8?g(f,v,h,k):$wany(f,v)`,
		"$wany":    `const $wany=(f,v)=>{v?v.$json(f,v.$):f.s+="null"}`,
		"$marshal": `const $marshal=(v,p,l)=>$write($wany,v,p,l)`,
		// $wnext is for an Encoder, and $windent for MarshalIndent.
		"$wnext":   `const $wnext=(c,w,v)=>{if(c.err)return c.err;const[b,e]=$write(w,v,c.print,c.layout);return e||$go{encoding/json.send}(c,b)}`,
		"$windent": `const $windent=(w,v,p,i)=>$write(w,v,0,s=>$indented(s,p,i))`,
		// $indented knows that s is JSON. The blanks behind it stay.
		"$indented":  `const $indented=(s,p,d)=>{let t="",n=0;const line=()=>"\n"+p+d.repeat(n);for(let i=0;i<s.length;i++){const c=s[i];if(c=='"'){const j=$close(s,i);t+=s.slice(i,j);i=j-1}else if(c=="{"||c=="["){let j=i;while(s[++j]<=" ");if(s[j]=="}"||s[j]=="]"){t+=c+s[j];i=j}else{n++;t+=c+line()}}else if(c=="}"||c=="]"){n--;t+=line()+c}else if(c==",")t+=c+line();else if(c==":")t+=": ";else if(c>" ")t+=c}return t+s.slice(s.trimEnd().length)}`,
		"$unescaped": `const $unescaped=v=>JSON.stringify(v).replace(/[\u2028\u2029]/g,c=>"\\u"+c.charCodeAt(0).toString(16))`,
		// $wloop looks for a value that contains itself, as Go does from 1,000 levels on. The
		// list f.v has the values that aren't complete yet, each with the part of the object in
		// f.o during which it came.
		"$wloop": `const $wloop=(t,w)=>(f,v,h,k)=>{const n=f.o.length,x=f.o[n-1];if(n>999){const l=f.v||=[];let m;while((m=l[l.length-1])&&(f.o[m[2]]!==m[3]||m[3].i!=m[4]))l.pop();if(l.some(m=>m[0]==t&&(m[1]===v||v?.a&&m[1].a===v.a&&m[1].o==v.o&&m[1].n==v.n)))return f.e=$go{encoding/json.valueError}("encountered a cycle via "+t);l.push([t,v,n-1,x,x.i])}w(f,v,h,k)}`,
	})
}
