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
// A reader takes the parsed value v, the value o that is there already, and a
// function f that records what is wrong. Like in Go, a wrong part is left out,
// the rest is still read, and the first mistake is the error.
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
	for name, code := range map[string]string{
		"$rbool":  `const $rbool=(v,o,f)=>v===!!v?v:v===null?o:f("bool",v,o)`,
		"$rtext":  `const $rtext=(v,o,f)=>typeof v=="string"?$str(v):v===null?o:f("string",v,o)`,
		"$rnum":   `const $rnum=(v,f)=>typeof v!="number"?"":Number.isInteger(v)?v:f.n[v-.5]`,
		"$rfloat": `const $rfloat=(v,o,f)=>{if(v===null)return o;const x=$rnum(v,f);return x!==""&&Number.isFinite(Number(x))?Number(x):f("float64",v,o)}`,
		// To Go, -0 is no unsigned integer.
		"$rint": `const $rint=(a,b)=>(v,o,f)=>{if(v===null)return o;const x=$rnum(v,f);return typeof x=="string"||x<a||x>b||!a&&Object.is(x,-0)?f("an integer",v,o):typeof x=="bigint"?$wrap(x,!a):x+0}`,
		// Like Go, $rlist reads into the elements that are there, up to the
		// capacity, and into a longer copy after that.
		"$rlist": `const $rlist=(r,z,w,dup)=>(v,o,f)=>{if(v===null)return $nil;if(!Array.isArray(v))return f("a slice",v,o);if(!v.length)return $list([]);let{a,o:s,c}=o;v.forEach((x,i)=>{if(i==c){a=$items(new $Slice(a,s,i,i),dup);s=0;c=$room(c+1,c,w)}const y=a[s+i];a[s+i]=r(x,y===undefined?z():y,f)});return new $Slice(a,s,v.length,c)}`,
		"$rfix":  `const $rfix=(r,z,set)=>(v,o,f)=>v===null?o:Array.isArray(v)?o.map((x,i)=>i<v.length?r(v[i],x,f):set?(set(x,z()),x):z()):f("an array",v,o)`,
		"$rmap":  `const $rmap=(k,r,z)=>(v,o,f)=>{if(v===null)return null;if(typeof v!="object"||Array.isArray(v))return f("a map",v,o);const m=o||new Map;for(const[n,x]of Object.entries(v)){const i=k($name(n,f),f);i===undefined||m.set(i,r(x,z(),f))}return m}`,
		"$rkey":  `const $rkey=(a,b)=>(n,f)=>{const x=(a?/^[-+]?[0-9]+$/:/^[0-9]+$/).test(n)&&BigInt(n);return x!==false&&x>=a&&x<=b?$wrap(x,!a):f("an integer key",n)}`,
		"$name":  `const $name=(n,f)=>f.k?n.slice(n.indexOf(":")+1):n`,
		"$rptr":  `const $rptr=(r,z)=>(v,o,f)=>v===null?null:r(v,o||z(),f)`,
		// Names of fields may differ in case. Later ones win.
		"$robj": `const $robj=t=>(v,o,f)=>{if(v===null)return o;if(typeof v!="object"||Array.isArray(v))return f("a struct",v,o);for(const i in v){const k=$name(i,f),e=t[Object.hasOwn(t,k)?k:Object.keys(t).find(n=>n.length==k.length&&$fold(n)==$fold(k))];if(e)o[e[0]]=e[1](v[i],o[e[0]],f)}return o}`,
		"$fold": `const $fold=s=>s.replace(/\u0131/g,"?").toUpperCase().toLowerCase()`,
		// $read puts what the text says into the struct o and returns an error or
		// null. Go doesn't read more than 10,000 levels.
		"$read": `const $read=(s,o,r)=>{try{JSON.parse(s)}catch{return $error("invalid JSON")}let e=null,most=0;const f=(t,x,k)=>(e||=$error("json: cannot unmarshal "+(x===null?"null":Array.isArray(x)?"array":typeof x)+" into Go value of type "+t),k);let v=$scan(s,f,x=>most=Math.max(most,x));if(most>1e4)return $error("exceeded max depth");if(f.k)v=$scan(s,f);r(v,o,f);return e}`,
		"$scan": `const $scan=(s,f,deep)=>{const token=/["{}[\]]|-?\d[-+.\w]*/g,colon=/\s*:/y,open=[];let out="",at=0,n=0,m,k=false;const put=(i,j,x)=>{out+=s.slice(at,i)+x;at=j};f.n=[];while(m=token.exec(s)){const c=m[0],i=m.index;let j=token.lastIndex;if(c=='"'){for(let odd=1;odd;){j=s.indexOf('"',j)+1;let b=j-2;while(s[b]=="\\")b--;odd=(j-b)%2}token.lastIndex=colon.lastIndex=j;if(colon.test(s))if(f.k)put(i,i+1,'"'+n+++":");else{const x=JSON.parse(s.slice(i,j)),l=open.at(-1);k||=l.has(x)||/^([-+]|0\d)/.test(x);l.add(x)}}else if(c=="{"||c=="[")deep?.(open.push(new Set));else if(c=="}"||c=="]")open.pop();else if(/[.eE]/.test(c))put(i,j,f.n.push(c)-.5);else if(c.length>15)put(i,j,f.n.push(BigInt(c))-.5)}f.k||=k;return JSON.parse(out+s.slice(at))}`,

		"$wbool":  `const $wbool=v=>""+v`,
		"$wtext":  `const $wtext=v=>$print(v)`,
		"$wfloat": `const $wfloat=v=>{if(!Number.isFinite(v))throw{json:$error("json: unsupported value: "+(v!=v?v:v>0?"+Inf":"-Inf"))};return Object.is(v,-0)?"-0":""+v}`,
		// $write is only needed where a value can turn out to be impossible.
		"$write": `const $write=(w,v)=>{try{return[$wide($bytes(w(v)),1),null]}catch(e){if(e.json)return[$nil,e.json];throw e}}`,
		"$wlist": `const $wlist=w=>v=>v===$nil?"null":"["+$items(v).map(x=>w(x)).join()+"]"`,
		"$wfix":  `const $wfix=w=>v=>"["+v.map(x=>w(x)).join()+"]"`,
		"$wmap":  `const $wmap=w=>v=>v?"{"+[...v].map(([k,x])=>[""+k,x]).sort((a,b)=>$less(a[0],b[0])?-1:1).map(([k,x])=>$print(k)+":"+w(x)).join()+"}":"null"`,
		"$wptr":  `const $wptr=w=>v=>v?w(v):"null"`,
		"$wobj":  `const $wobj=t=>v=>"{"+t.filter(([,n,,z])=>!z||!z(v[n])).map(([k,n,w])=>k+w(v[n])).join()+"}"`,
	} {
		runtime[name] = code
	}
}

// jsonField is a field of a struct that takes part in JSON.
type jsonField struct {
	v         *types.Var
	name      string
	omitempty bool
}

// jsonFields lists the fields of a struct with their names in JSON.
func (f *fn) jsonFields(n ast.Node, t types.Type) []jsonField {
	s := types.Unalias(t).Underlying().(*types.Struct)
	var list []jsonField
	names := map[string]bool{}
	for i := range s.NumFields() {
		v := s.Field(i)
		tag := reflect.StructTag(s.Tag(i)).Get("json")
		if tag == "-" || !v.Exported() && !v.Embedded() {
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
	return list
}

// hasMethods reports whether t brings its own way of reading or writing JSON.
func hasMethods(t types.Type) bool {
	for _, name := range []string{"MarshalJSON", "UnmarshalJSON", "MarshalText", "UnmarshalText"} {
		if o, _, _ := types.LookupFieldOrMethod(t, true, nil, name); o != nil {
			if _, ok := o.(*types.Func); ok {
				return true
			}
		}
	}
	return false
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

// reader returns the code of a reader for type t, for use in d.
func (f *fn) reader(n ast.Node, d *decl, t types.Type) string {
	use := func(name string) string { return f.b.use(d, name) }
	zero := func(t types.Type) string { return "()=>" + f.b.zero(d, t) }
	if hasMethods(t) {
		f.unsupported(n, "JSON for %s, which has its own JSON methods", typeName(t))
		return ""
	}
	switch classOf(t) {
	case boolean:
		return use("$rbool")
	case text:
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
			return use("$rlist") + "(" + f.reader(n, d, e) + "," + zero(e) + "," + f.b.size(e) + f.b.duplicate(d, e) + ")"
		}
	case array:
		e := types.Unalias(t).Underlying().(*types.Array).Elem()
		set := ""
		if f.b.pointed(e) {
			set = "," + f.b.setting(d, e)
		}
		return use("$rfix") + "(" + f.reader(n, d, e) + "," + zero(e) + set + ")"
	case table:
		m := types.Unalias(t).Underlying().(*types.Map)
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
		return use("$rmap") + "(" + key + "," + f.reader(n, d, m.Elem()) + "," + zero(m.Elem()) + ")"
	case pointer:
		e := types.Unalias(t).Underlying().(*types.Pointer).Elem()
		return use("$rptr") + "(" + f.reader(n, d, e) + "," + zero(e) + ")"
	case object:
		return f.b.ref(d, f.jsonHelper(n, t, "read"))
	}
	return f.unsupported(n, "JSON for %s", typeName(t)).s
}

// writer returns the code of a writer for type t, for use in d.
func (f *fn) writer(n ast.Node, d *decl, t types.Type) string {
	use := func(name string) string { return f.b.use(d, name) }
	if hasMethods(t) {
		f.unsupported(n, "JSON for %s, which has its own JSON methods", typeName(t))
		return ""
	}
	switch classOf(t) {
	case boolean, integer:
		return use("$wbool")
	case text:
		return use("$wtext")
	case floating:
		if !isFloat32(t) {
			return use("$wfloat")
		}
	case slice:
		if e := elemOf(t); !isByte(e) {
			return use("$wlist") + "(" + f.writer(n, d, e) + ")"
		}
	case array:
		return use("$wfix") + "(" + f.writer(n, d, types.Unalias(t).Underlying().(*types.Array).Elem()) + ")"
	case table:
		m := types.Unalias(t).Underlying().(*types.Map)
		if c := classOf(m.Key()); c == text || c == integer {
			return use("$wmap") + "(" + f.writer(n, d, m.Elem()) + ")"
		}
	case pointer:
		return use("$wptr") + "(" + f.writer(n, d, types.Unalias(t).Underlying().(*types.Pointer).Elem()) + ")"
	case object:
		return f.b.ref(d, f.jsonHelper(n, t, "write"))
	}
	return f.unsupported(n, "JSON for %s", typeName(t)).s
}

// jsonHelper returns the reader or writer of a struct type. Recursive types
// refer to themselves through a function that is called later.
func (f *fn) jsonHelper(n ast.Node, t types.Type, what string) *decl {
	key := "json " + what + " " + f.b.typeKey(t)
	if d := f.b.byKey[key]; d != nil {
		return d
	}
	d := f.b.add(helperDecl, structName(t)+"$"+what)
	f.b.byKey[key] = d
	d.pos = n.Pos()
	self := f.b.ref(d, d)
	lazy := func(code string) string {
		if strings.Contains(code, self) {
			return "(...a)=>" + code + "(...a)"
		}
		return code
	}
	var parts []string
	for _, field := range f.jsonFields(n, t) {
		if what == "read" {
			parts = append(parts, quoteKey(field.name)+":["+quote(field.v.Name())+","+lazy(f.reader(n, d, field.v.Type()))+"]")
			continue
		}
		part := "[" + quote(quote2(field.name)+":") + "," + quote(field.v.Name()) + "," + lazy(f.writer(n, d, field.v.Type()))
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
	if what == "read" {
		d.code = "const " + self + "=" + f.b.use(d, "$robj") + "({" + strings.Join(parts, ",") + "})"
	} else {
		d.code = "const " + self + "=" + f.b.use(d, "$wobj") + "([" + strings.Join(parts, ",") + "])"
	}
	return d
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
		return f.unsupported(x, "json.Unmarshal into %s: only pointers to structs work", typeName(t))
	}
	e := types.Unalias(t).Underlying().(*types.Pointer).Elem()
	if bad := f.b.prog.badType(e); bad != "" {
		return f.unsupported(x, "%s", bad)
	}
	src := ""
	if c, ok := ast.Unparen(x.Args[0]).(*ast.CallExpr); ok && f.p.info.Types[c.Fun].IsType() && classOf(f.typeOf(c.Args[0])) == text {
		src = f.operand(c.Args[0], types.Typ[types.String]).at(precAssign) // []byte(s)
	} else {
		src = f.use("$text") + "(" + f.use("$items") + "(" + f.expr(x.Args[0]).s + "))"
	}
	return call(f.use("$read") + "(" + src + "," + f.expr(x.Args[1]).at(precAssign) + "," + f.reader(x, f.d, e) + ")")
}

// marshal translates json.Marshal(x). Types that Go can't write are refused
// here. After that only a float can fail, if it isn't a number.
func (f *fn) marshal(x *ast.CallExpr) js {
	t := f.typeOf(x.Args[0])
	if bad := f.b.prog.badType(t); bad != "" {
		return f.unsupported(x, "%s", bad)
	}
	w := f.writer(x, f.d, t)
	v := f.operand(x.Args[0], t).at(precAssign)
	if hasFloat(t, map[types.Type]bool{}) {
		return call(f.use("$write") + "(" + w + "," + v + ")")
	}
	return call("[" + f.use("$wide") + "(" + f.use("$bytes") + "(" + w + "(" + v + ")),1),null]")
}

// hasFloat reports whether a float can be part of a value.
func hasFloat(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsFloat != 0
	case *types.Struct:
		for i := range u.NumFields() {
			if hasFloat(u.Field(i).Type(), seen) {
				return true
			}
		}
	case interface{ Elem() types.Type }: // slices, arrays, maps and pointers
		return hasFloat(u.Elem(), seen)
	}
	return false
}
