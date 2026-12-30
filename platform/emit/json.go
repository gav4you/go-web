package emit

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strconv"
	"strings"
)

// Reading and writing JSON is translated for the types that a page uses. Each
// type gets a reader or a writer that is put together from the pieces below.
//
// A reader takes the parsed value v, the place h[k] where its result belongs, and
// a function f that records what is wrong. Like in Go, a wrong part is left out,
// the rest is still read, and the first mistake is the error. A writer takes the
// value v and an object f, and adds to the text f.s.
//
// Go reads and writes 10,000 levels of values inside values. That is more than
// a browser can do with functions that call themselves. So a reader or writer of
// something with parts only says how many there are and what to do with each, and
// maybe at the end. $read and $write do one part after the other, in the order of
// the text.
//
// JSON.parse says less than the text does. It can't tell 1.0 from 1, but Go
// doesn't take 1.0 as an integer. It rounds long integers. It only keeps the last
// value of a name that an object has twice, where Go reads all of them, one after
// the other. And it moves names that are integers to the front, where Go lets the
// later one of "1" and "01" win. So $read looks at each part of the text first.
// Numbers with a point or an exponent go to the list f.n as text, and long ones
// as a BigInt. In the text their position in the list plus one half stands for
// them. If the order of names matters, all of them get different numbers in
// front, and f.k is set.

func init() {
	addPieces(map[string]string{
		"$rbool": `const $rbool=(v,h,k,f)=>{v===!!v?h[k]=v:v===null||f("bool",v)}`,
		"$rtext": `const $rtext=(v,h,k,f)=>{typeof v=="string"?h[k]=$str(v):v===null||f("string",v)}`,
		"$rnum":  `const $rnum=(v,f)=>typeof v!="number"?"":Number.isInteger(v)?v:f.n[v-.5]`,
		// A json.Number is the text of a number, as it stands in the JSON.
		"$rnumber":  `const $rnumber=(v,h,k,f)=>{if(v===null)return;const x=typeof v=="string"?v:v===0&&1/v<0?"-0":""+$rnum(v,f);$isNumber(x)?h[k]=x:f("json.Number",v)}`,
		"$isNumber": `const $isNumber=s=>/^-?(0|[1-9]\d*)(\.\d+)?([eE][-+]?\d+)?$/.test(s)`,
		"$rfloat":   `const $rfloat=(v,h,k,f)=>{if(v===null)return;const x=$rnum(v,f),n=$number(x);x!==""&&Number.isFinite(n)?h[k]=n:f("float64",v)}`,
		// To Go, -0 is no unsigned integer.
		"$rint": `const $rint=(a,b)=>(v,h,k,f)=>{if(v===null)return;const x=$rnum(v,f);typeof x=="string"||x<a||x>b||!a&&x===0&&1/x<0?f("an integer",v):h[k]=typeof x=="bigint"?$wrap(x,!a):x+0}`,
		// Like Go, $rlist reads into the elements that are there, up to the
		// capacity, and into a longer copy after that. A list can be a part of its own
		// elements, and then their JSON changes it. So this takes the same steps as Go
		// 1.27: the list has all its capacity until the end, and is looked up anew for
		// each element. Nothing changes a $Slice that something else may have, too.
		"$rlist": `const $rlist=(r,z,w,dup)=>{const all=({a,o,c,u})=>{for(let j=o;j<o+c;j++)if(a[j]===undefined)a[j]=z();return new $Slice(a,o,c,c,u)};return(v,h,k,f)=>{if(v===null)h[k]=$nil;else if(!Array.isArray(v))f("a slice",v);else if(!v.length)h[k]=$list([]);else{let{c}=h[k]=all(h[k]);f.each(v.length,i=>{let l=h[k];if(i==c){if(l.n==l.c)l=new $Slice($items(l,dup),0,0,$room(l.n+1,l.n,w),1);l=h[k]=all(l);c=l.c}if(i>=l.n)$panic("reflect: slice index out of range");r(v[i],l.a,l.o+i,f)},()=>{const{a,o,c,u}=h[k];if(v.length>c)$panic("reflect: slice length out of range in SetLen");h[k]=new $Slice(a,o,v.length,c,u)})}}}`,
		"$rfix":  `const $rfix=(r,z,set)=>(v,h,k,f)=>{const o=h[k];if(v===null)return;if(!Array.isArray(v))return f("an array",v);f.each(o.length,i=>{if(i<v.length)r(v[i],o,i,f);else set?set(o[i],z()):o[i]=z()})}`,
		"$rmap":  `const $rmap=(q,r,z)=>(v,h,k,f)=>{if(v===null)h[k]=null;else if(typeof v!="object"||Array.isArray(v))f("a map",v);else{h[k]||=new Map;const l=Object.keys(v);f.each(l.length,i=>{const n=q($rname(l[i],f),f),x=[z()];if(n===undefined)return;f.each(1,()=>h[k].set(n,x[0]));r(v[l[i]],x,0,f)})}}`,
		"$rkey":  `const $rkey=(a,b)=>(n,f)=>{const x=(a?/^[-+]?[0-9]+$/:/^[0-9]+$/).test(n)&&BigInt(n);return x!==false&&x>=a&&x<=b?$wrap(x,!a):f("an integer key",n)}`,
		"$rname": `const $rname=(n,f)=>f.k?n.slice(n.indexOf(":")+1):n`,
		// $rptr is for pointers to structs and arrays, and $rbox for others.
		"$rptr": `const $rptr=(r,z)=>(v,h,k,f)=>{if(v===null)h[k]=null;else{h[k]||=z();r(v,h,k,f)}}`,
		"$rbox": `const $rbox=(r,z)=>(v,h,k,f)=>{if(v===null)h[k]=null;else{h[k]||={$:z()};r(v,h[k],"$",f)}}`,
		// Names of fields may differ in case. Later ones win. No field is called "".
		"$robj": `const $robj=g=>{let t;return(v,h,k,f)=>{if(v===null)return;if(typeof v!="object"||Array.isArray(v))return f("a struct",v);t||=g();const o=h[k],l=Object.keys(v);f.each(l.length,i=>{const n=$rname(l[i],f),e=t[n]||t[Object.keys(t).find(x=>x.length==n.length&&$fold(x)==$fold(n))??""];if(e)e[1](v[l[i]],o,e[0],f)})}}`,
		"$fold": `const $fold=s=>s.replace(/\u0131/g,"?").toUpperCase().toLowerCase()`,
		// $read puts what the text says into the struct o and returns an error or
		// null. Go doesn't read more than 10,000 levels.
		"$read": `const $read=(s,o,r,b)=>{if(!o)return $go{encoding/json.invalidError}("json: Unmarshal(nil)");try{JSON.parse(s)}catch{return $go{encoding/json.syntaxError}("invalid JSON")}let e=null,most=0,x;const open=[],f=(t,x)=>{e||=$go{encoding/json.typeError}("json: cannot unmarshal "+(x===null?"null":Array.isArray(x)?"array":typeof x)+" into Go value of type "+t)};f.each=(n,g,end)=>{open.push([0,n,g,end])};let v=$scan(s,f,x=>most=Math.max(most,x));if(most>1e4)return $go{encoding/json.syntaxError}("exceeded max depth");if(f.k)v=$scan(s,f);r(v,b?o:[o],b?"$":0,f);while(x=open[open.length-1])if(x[0]<x[1])x[2](x[0]++);else{open.pop();x[3]?.()}return e}`,
		"$scan": `const $scan=(s,f,deep)=>{const token=/["{}[\]]|-?\d[-+.\w]*/g,colon=/\s*:/y,open=[];let out="",at=0,n=0,m,k=false;const put=(i,j,x)=>{out+=s.slice(at,i)+x;at=j};f.n=[];while(m=token.exec(s)){const c=m[0],i=m.index;let j=token.lastIndex;if(c=='"'){for(let odd=1;odd;){j=s.indexOf('"',j)+1;let b=j-2;while(s[b]=="\\")b--;odd=(j-b)%2}token.lastIndex=colon.lastIndex=j;if(colon.test(s))if(f.k)put(i,i+1,'"'+n+++":");else{const x=JSON.parse(s.slice(i,j)),l=open[open.length-1];k||=l.has(x)||/^([-+]|0\d)/.test(x);l.add(x)}}else if(c=="{"||c=="[")deep?.(open.push(new Set));else if(c=="}"||c=="]")open.pop();else if(/[.eE]/.test(c))put(i,j,f.n.push(c)-.5);else if(c.length>15)put(i,j,f.n.push(BigInt(c))-.5)}f.k||=k;return JSON.parse(out+s.slice(at))}`,

		"$wbool":   `const $wbool=(v,f)=>{f.s+=v}`,
		"$wtext":   `const $wtext=(v,f)=>{f.s+=$print(v)}`,
		"$wnumber": `const $wnumber=(v,f)=>{!v||$isNumber(v)?f.s+=v||0:f.e=$go{encoding/json.numberError}(v)}`,
		"$wfloat":  `const $wfloat=(v,f)=>{Number.isFinite(v)?f.s+=!v&&1/v<0?"-0":v:f.e=$go{encoding/json.valueError}(v!=v?"NaN":v>0?"+Inf":"-Inf")}`,
		"$wlist":   `const $wlist=w=>(v,f)=>{v===$nil?f.s+="null":f.each("[]",v,v.n,i=>w(v.a[v.o+i],f))}`,
		"$wfix":    `const $wfix=w=>(v,f)=>{f.each("[]",v,v.length,i=>w(v[i],f))}`,
		"$wmap":    `const $wmap=w=>(v,f)=>{if(!v){f.s+="null";return}const l=[...v].map(([k,x])=>[""+k,x]).sort((a,b)=>$less(a[0],b[0])?-1:1);f.each("{}",v,l.length,i=>{f.s+=$print(l[i][0])+":";w(l[i][1],f)})}`,
		"$wptr":    `const $wptr=w=>(v,f)=>{v?w(v,f):f.s+="null"}`,
		"$wbox":    `const $wbox=w=>(v,f)=>{v?w(v.$,f):f.s+="null"}`,
		"$wobj":    `const $wobj=g=>{let t;return(v,f)=>{const l=(t||=g()).filter(([,n,,z])=>!z||!z(v[n]));f.each("{}",v,l.length,i=>{const[k,n,w]=l[i];f.s+=k;w(v[n],f)})}}`,
		// $write returns the bytes and an error or null. A value that contains
		// itself has more levels than Go allows, too.
		"$write": `const $write=(w,v)=>{const open=[],f={s:"",e:null,each(b,v,n,g){if(open.length>9999)f.e=new Set(open.map(x=>x[4])).size<1e4?$go{encoding/json.valueError}("encountered a cycle"):$go{errors.New}("exceeded max depth");f.s+=b[0];open.push([0,n,g,b[1],v])}};w(v,f);let x;while(!f.e&&(x=open[open.length-1]))if(x[0]<x[1]){if(x[0])f.s+=",";x[2](x[0]++)}else{f.s+=x[3];open.pop()}return f.e?[$nil,f.e]:[$wide($bytes(f.s),1),null]}`,
	})
}

// jsonField is a field of a struct that takes part in JSON.
type jsonField struct {
	v         *types.Var
	name      string
	omitempty bool
}

// jsonFields lists the fields of a struct with their names in JSON.
func (f *fn) jsonFields(n ast.Node, t types.Type) []jsonField {
	if f.b.prog.shortened(f.b.prog.canon(t)) {
		f.unsupported(n, "JSON for %s, because page code doesn't have its fields", typeName(t))
		return nil
	}
	s := types.Unalias(t).Underlying().(*types.Struct)
	var list []jsonField
	names := map[string]bool{}
	hidden, shown := "", false
	for i := range s.NumFields() {
		v := s.Field(i)
		tag := reflect.StructTag(s.Tag(i)).Get("json")
		if !v.Exported() && !v.Embedded() {
			if tag != "" && tag != "-" {
				f.unsupported(n, "the JSON name of %s.%s: JSON leaves out fields that begin with a small letter", typeName(t), v.Name())
			}
			if v.Name() != "_" {
				hidden = v.Name()
			}
			continue
		}
		shown = true
		if tag == "-" {
			continue
		}
		if v.Embedded() {
			f.unsupported(n, "JSON for %s, which has an embedded field", typeName(t))
			return nil
		}
		name, options, _ := strings.Cut(tag, ",")
		if name == "" {
			name = v.Name()
		}
		field := jsonField{v: v, name: name}
		for o := range strings.SplitSeq(options, ",") {
			switch o {
			case "":
			case "omitempty":
				field.omitempty = true
			default:
				f.unsupported(n, "the JSON option %q of %s.%s", o, typeName(t), v.Name())
			}
		}
		if name == "__proto__" {
			f.unsupported(n, "the JSON name %q of %s.%s, which every JavaScript object has already", name, typeName(t), v.Name())
		}
		for _, r := range name {
			if r != '_' && r != '-' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
				f.unsupported(n, "the JSON name %q of %s.%s: only letters, digits, _ and - work", name, typeName(t), v.Name())
			}
		}
		if names[strings.ToLower(name)] {
			f.unsupported(n, "JSON for %s, where two fields are called %q", typeName(t), name)
		}
		names[strings.ToLower(name)] = true
		list = append(list, field)
	}
	if hidden != "" && !shown {
		f.unsupported(n, "JSON for %s: it leaves out fields that begin with a small letter, such as %s", typeName(t), hidden)
	}
	return list
}

// hasMethods reports whether t brings its own way of reading or writing JSON.
func hasMethods(t types.Type) bool {
	return hasMethod(t, true, "MarshalJSON", "UnmarshalJSON", "MarshalText", "UnmarshalText")
}

// hasMethod reports whether t has a method with one of these names. addressable says that
// methods of a pointer to t count, too.
func hasMethod(t types.Type, addressable bool, names ...string) bool {
	for _, name := range names {
		if o, _, _ := types.LookupFieldOrMethod(t, addressable, nil, name); o != nil {
			if _, ok := o.(*types.Func); ok {
				return true
			}
		}
	}
	return false
}

// isNumber reports whether t is json.Number.
func isNumber(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Name() == "Number" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "encoding/json"
}

// intRange returns the smallest and the largest integer of a type.
func intRange(k intKind) (string, string) {
	low, high := int64(0), uint64(1)<<k.bits-1
	if k.signed {
		high >>= 1
		low = -int64(high) - 1
	}
	n := ""
	if k.wide() {
		n = "n"
	}
	return strconv.FormatInt(low, 10) + n, strconv.FormatUint(high, 10) + n
}

// reader returns the code of a reader for type t, for use in d. inner is false
// for the code of the helper of t itself.
func (f *fn) reader(n ast.Node, d *decl, t types.Type, inner bool) string {
	use := func(name string) string { return f.b.use(d, name) }
	zero := func(t types.Type) string { return "()=>" + f.b.zero(d, t) }
	if hasMethods(t) {
		f.unsupported(n, "JSON for %s, which has its own JSON methods", typeName(t))
		return ""
	}
	if inner && endless(t) {
		return f.jsonHelper(n, d, t, "read")
	}
	switch classOf(t) {
	case boolean:
		return use("$rbool")
	case text:
		if isNumber(t) {
			return use("$rnumber")
		}
		return use("$rtext")
	case floating:
		if !isFloat32(t) {
			return use("$rfloat")
		}
	case integer:
		a, b := intRange(kindOf(t))
		return use("$rint") + "(" + a + "," + b + ")"
	case slice:
		if e := elemOf(t); !isByte(e) {
			return use("$rlist") + "(" + f.reader(n, d, e, true) + "," + zero(e) + "," + f.b.size(e) + f.b.duplicate(d, e) + ")"
		}
	case array:
		e := types.Unalias(t).Underlying().(*types.Array).Elem()
		set := ""
		if f.b.pointed(e) {
			set = "," + f.b.setting(d, e)
		}
		return use("$rfix") + "(" + f.reader(n, d, e, true) + "," + zero(e) + set + ")"
	case table:
		m := types.Unalias(t).Underlying().(*types.Map)
		if hasMethod(m.Key(), true, "UnmarshalText") {
			return f.unsupported(n, "JSON for %s, because %s has its own JSON methods", typeName(t), typeName(m.Key())).s
		}
		key := ""
		switch classOf(m.Key()) {
		case text:
			key = use("$str")
		case integer:
			a, b := intRange(kindOf(m.Key()))
			key = use("$rkey") + "(" + a + "," + b + ")"
		default:
			return f.unsupported(n, "JSON for %s", typeName(t)).s
		}
		return use("$rmap") + "(" + key + "," + f.reader(n, d, m.Elem(), true) + "," + zero(m.Elem()) + ")"
	case pointer:
		e, name := pointee(t), "$rbox"
		if owned(e) {
			name = "$rptr"
		}
		return use(name) + "(" + f.reader(n, d, e, true) + "," + zero(e) + ")"
	case object:
		return f.jsonHelper(n, d, t, "read")
	}
	return f.unsupported(n, "JSON for %s", typeName(t)).s
}

// writer returns the code of a writer for type t, for use in d, like reader.
func (f *fn) writer(n ast.Node, d *decl, t types.Type, inner bool) string {
	use := func(name string) string { return f.b.use(d, name) }
	if hasMethods(t) {
		f.unsupported(n, "JSON for %s, which has its own JSON methods", typeName(t))
		return ""
	}
	if inner && endless(t) {
		return f.jsonHelper(n, d, t, "write")
	}
	switch classOf(t) {
	case boolean, integer:
		return use("$wbool")
	case text:
		if isNumber(t) {
			return use("$wnumber")
		}
		return use("$wtext")
	case floating:
		if !isFloat32(t) {
			return use("$wfloat")
		}
	case slice:
		if e := elemOf(t); !isByte(e) {
			return use("$wlist") + "(" + f.writer(n, d, e, true) + ")"
		}
	case array:
		return use("$wfix") + "(" + f.writer(n, d, types.Unalias(t).Underlying().(*types.Array).Elem(), true) + ")"
	case table:
		// Go writes a text as it is, even if it has a method for that, and a map has no
		// addresses of its keys.
		m := types.Unalias(t).Underlying().(*types.Map)
		if classOf(m.Key()) == integer && hasMethod(m.Key(), false, "MarshalText") {
			return f.unsupported(n, "JSON for %s, because %s has its own JSON methods", typeName(t), typeName(m.Key())).s
		}
		if c := classOf(m.Key()); c == text || c == integer {
			return use("$wmap") + "(" + f.writer(n, d, m.Elem(), true) + ")"
		}
	case pointer:
		e, name := pointee(t), "$wbox"
		if owned(e) {
			name = "$wptr"
		}
		return use(name) + "(" + f.writer(n, d, e, true) + ")"
	case object:
		return f.jsonHelper(n, d, t, "write")
	}
	return f.unsupported(n, "JSON for %s", typeName(t)).s
}

// endless reports whether t is a slice, an array or a map that contains itself
// without a struct on the way, such as type tree map[string]tree.
func endless(t types.Type) bool {
	seen := map[types.Type]bool{}
	for e := types.Unalias(t); !seen[e]; {
		seen[e] = true
		u, ok := e.Underlying().(interface{ Elem() types.Type })
		if !ok {
			return false
		}
		if e = types.Unalias(u.Elem()); e == types.Unalias(t) {
			return true
		}
	}
	return false
}

// jsonHelper returns the name of the reader or writer that all uses of a type
// share. Types may need each other in a circle. So the parts of a struct are
// only looked at when its helper is called for the first time, and those of
// other types are called through one more function.
func (f *fn) jsonHelper(n ast.Node, user *decl, t types.Type, what string) string {
	object := classOf(t) == object
	name := func(d *decl) string {
		if object {
			return f.b.ref(user, d)
		}
		return "(...a)=>" + f.b.ref(user, d) + "(...a)"
	}
	key := "json " + what + " " + f.b.typeKey(t)
	if d := f.b.byKey[key]; d != nil {
		return name(d)
	}
	d := f.b.add(helperDecl, structName(t)+"$"+what)
	f.b.byKey[key] = d
	d.pos = n.Pos()
	code := ""
	switch {
	case what == "read" && object:
		var parts []string
		for _, field := range f.jsonFields(n, t) {
			parts = append(parts, quoteKey(field.name)+":["+quote(field.v.Name())+","+f.reader(n, d, field.v.Type(), true)+"]")
		}
		code = f.b.use(d, "$robj") + "(()=>({" + strings.Join(append([]string{"__proto__:null"}, parts...), ",") + "}))"
	case what == "read":
		code = f.reader(n, d, t, false)
	case object:
		var parts []string
		for _, field := range f.jsonFields(n, t) {
			part := "[" + quote(quote2(field.name)+":") + "," + quote(field.v.Name()) + "," + f.writer(n, d, field.v.Type(), true)
			if field.omitempty {
				switch classOf(field.v.Type()) {
				case boolean, integer, text, pointer:
					part += ",v=>!v"
				case floating:
					part += ",v=>v===0"
				case slice:
					part += ",v=>!v.n"
				case table:
					part += ",v=>!v?.size"
				case array:
					part += ",v=>!v.length"
				}
			}
			parts = append(parts, part+"]")
		}
		code = f.b.use(d, "$wobj") + "(()=>[" + strings.Join(parts, ",") + "])"
	default:
		code = f.writer(n, d, t, false)
	}
	d.code = "const " + f.b.ref(d, d) + "=" + code
	return name(d)
}

func quoteKey(s string) string {
	if token.IsIdentifier(s) {
		return s
	}
	return quote(s)
}

func quote2(s string) string { return `"` + s + `"` }

// unmarshal translates json.Unmarshal(data, &x).
func (f *fn) unmarshal(x *ast.CallExpr) js {
	t := f.typeOf(x.Args[1])
	if classOf(t) != pointer {
		return f.unsupported(x, "json.Unmarshal into %s, which has to be a pointer to something with a type of its own", typeName(t))
	}
	e := pointee(t)
	if bad := f.b.prog.badType(e); bad != "" {
		return f.unsupported(x, "%s", bad)
	}
	src := ""
	if c, ok := f.inner(x.Args[0]).(*ast.CallExpr); ok && f.p.info.Types[c.Fun].IsType() && classOf(f.typeOf(c.Args[0])) == text {
		src = f.operand(c.Args[0], types.Typ[types.String]).at(precAssign) // []byte(s)
		if f.b.loose {
			src = f.use("$str") + "(" + src + ")"
		}
	} else {
		src = f.use("$text") + "(" + f.use("$items") + "(" + f.expr(x.Args[0]).s + "))"
	}
	box := ""
	if !owned(e) {
		box = ",1"
	}
	return call(f.use("$read") + "(" + src + "," + f.expr(x.Args[1]).at(precAssign) + "," + f.reader(x, f.d, e, true) + box + ")")
}

// marshal translates json.Marshal(x). Types that Go can't write are refused
// here. After that only a float that isn't a number can fail, and a value that
// has too many levels or contains itself.
func (f *fn) marshal(x *ast.CallExpr) js {
	t := f.typeOf(x.Args[0])
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(x, "%s", bad)
	}
	value := f.operand(x.Args[0], t)
	if owned(t) {
		value = f.looked(x.Args[0]) // JSON has only the fields that have a name there
	}
	return call(f.use("$write") + "(" + f.writer(x, f.d, t, true) + "," + value.at(precAssign) + ")")
}
