package emit

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// This file is about maps whose keys JavaScript can't find as Go does: structs and arrays, which
// it only takes for the same key if they are one and the same object, numbers with a fraction,
// of which it finds NaN again and forgets the sign of 0, and everything in an interface. Such a
// map is a $keyed. That is a Map, too, and it leads from the identity of a key to the key and
// its element. The identity is a number or a text, and two keys have the same one if they are
// equal in Go.

// simpleKey reports whether a Map of JavaScript finds keys of type t by itself.
func simpleKey(t types.Type) bool {
	switch classOf(t) {
	case boolean, integer, text, pointer, channel:
		return true
	}
	return false
}

func keyOf(t types.Type) types.Type {
	return types.Unalias(t).Underlying().(*types.Map).Key()
}

func init() {
	addPieces(map[string]string{
		// id gets the map as well if something only looks for a key, see $wary. Go writes a key
		// again when it is there already, and that shows in -0. at is the entry for k, and makes
		// one with z if there is none.
		"$keyed": `class $keyed extends Map{constructor(id,l=[]){super();this.id=id;for(const[k,v]of l)this.set(k,v)}at(k,z){const i=this.id(k);let e=super.get(i);e?e[0]=k:super.set(i,e=[k,z]);return e}get(k){return super.get(this.id(k,this))?.[1]}has(k){return super.has(this.id(k,this))}set(k,v){this.at(k)[1]=v;return this}delete(k){return super.delete(this.id(k,this))}[Symbol.iterator](){return super.values()}}`,
		// No two NaN are equal, not even one and the same.
		"$inReal": `const $inReal=(n=>x=>x===x?x:"NaN"+ ++n)(0)`,
		// Each object that a pointer leads to has a number.
		"$inPointer": `const $inPointer=((m,n)=>p=>{if(!p)return 0;let i=m.get(p);i||m.set(p,i=++n);return i})(new WeakMap,0)`,
		// Two or three integers fit into one number if they aren't large, which is twice as fast
		// as a text. All of these are exact up to 2^53.
		"$inPair":   `const $inPair=(x,y)=>y<524288&&y>-524288&&x<4294967296&&x>-4294967296?x*1048576+y:x+":"+y`,
		"$inTriple": `const $inTriple=(x,y,z)=>x<65536&&x>-65536&&y<65536&&y>-65536&&z<65536&&z>-65536?(x*131072+y)*131072+z:x+":"+y+":"+z`,
		// Between other parts, a text says how long it is.
		"$inText": `const $inText=s=>s.length+":"+s`,
		// Values of two types are never equal, so each type has a number.
		"$inFace": `const $inFace=(n=>v=>v?(v.constructor.nth||=++n)+":"+(v.$id?v.$id():v.$):"")(0)`,
		// Go has other words for a key that can't be one if a program looks for it in a map
		// without entries.
		"$hashed": "const $hashed=k=>{$inFace(k)}",
		"$wary":   `const $wary=f=>(k,m)=>{try{return f(k)}catch(e){if(m&&!m.size&&e.$===0)$fault(e.message.replace("type","type:"),1);throw e}}`,
		// $entry finds the entry for a key, or makes one.
		"$entry": `const $entry=(m,k,z)=>m?m.at(k,z):$fault("assignment to entry in nil map",1)`,
		// Assignments such as m[k] += x look for the key only once.
		"$upon": `const $upon=(m,k,z,f,x)=>{const e=$entry(m,k,z);e[1]=f(e[1],x)}`,
		// The order in which package fmt prints keys, which are in interfaces here. Go leaves
		// open what comes first of two types.
		"$rank":   `const $rank=(a,b)=>a===b||a!==a&&b!==b?0:a!==a||a<b?-1:1`,
		"$inTurn": `const $inTurn=(a,b)=>{if(!a||!b)return a?1:b?-1:0;const x=a.$,y=b.$;if(a.constructor!=b.constructor)return $rank($inFace(a),$inFace(b));if(typeof x=="string")return x==y?0:$less(x,y)?-1:1;if(typeof x!="object")return $rank(x,y);if(a.$kind<9)return $rank($inPointer(x),$inPointer(y));if(a.$kind>14)return $rank(x.r,y.r)||$rank(x.i,y.i);const p=[...a.$parts()],q=[...b.$parts()];let c=0;for(let i=0;!c&&i<p.length;i++)c=$inTurn(p[i],q[i]);return c}`,
	})
	// The identity of a value in an interface, if that isn't the value itself.
	special["$id"] = func(b *builder) *wish {
		return &wish{
			fits: func(t types.Type) bool {
				return !types.Comparable(t) || !simpleKey(t) || classOf(t) == pointer || classOf(t) == channel
			},
			grant: func(t types.Type, g *decl) string {
				if !types.Comparable(t) {
					return "()=>" + b.use(g, "$fault") + "(" + quote("hash of unhashable type "+b.prog.goName(t)) + ")"
				}
				return "function(){return " + b.identify(g, t, "this.$", false) + "}"
			},
		}
	}
}

// newMap returns the code of a map of type t. entries are its first ones, as code of an array, or "".
func (b *builder) newMap(d *decl, t types.Type, entries string) string {
	if key := keyOf(t); !simpleKey(key) {
		if entries != "" {
			entries = "," + entries
		}
		return "new " + b.use(d, "$keyed") + "(" + b.identity(d, key) + entries + ")"
	}
	return "new Map(" + entries + ")"
}

// identity returns a function that gives the identity of a key of type t.
func (b *builder) identity(d *decl, t types.Type) string {
	t = types.Unalias(b.prog.canon(t))
	of := b.identityOf(d, t)
	if canCompare(t) {
		return of
	}
	key := "wary " + b.typeKey(t.Underlying())
	h := b.byKey[key]
	if h == nil {
		h = b.add(helperDecl, "identity")
		b.byKey[key] = h
		h.code = "const " + b.ref(h, h) + "=" + b.use(h, "$wary") + "(" + b.identityOf(h, t) + ")"
	}
	return b.ref(d, h)
}

// identityOf returns the function without what $wary adds.
func (b *builder) identityOf(d *decl, t types.Type) string {
	switch classOf(t) {
	case floating:
		return b.use(d, "$inReal")
	case dynamic:
		return b.use(d, "$inFace")
	}
	key := "identity " + b.typeKey(t.Underlying())
	h := b.byKey[key]
	if h == nil {
		h = b.add(helperDecl, "identity")
		b.byKey[key] = h
		of, ways := partsOf(t)
		var code string
		switch {
		case len(ways) == 0:
			code = "0"
		case (len(ways) == 2 || len(ways) == 3) && !slices.ContainsFunc(of, func(t types.Type) bool { return classOf(t) != integer }):
			code = b.use(h, map[int]string{2: "$inPair", 3: "$inTriple"}[len(ways)]) + "(k" + strings.Join(ways, ",k") + ")"
		case len(ways) <= 4 || classOf(t) == object:
			for i, way := range ways {
				if i > 0 {
					code += `+","+`
				}
				code += b.identify(h, of[i], "k"+way, len(ways) > 1)
			}
		default:
			if x := b.identify(h, of[0], "x", true); x != "x" {
				code = ".map(x=>" + x + ")"
			}
			code = "k" + code + ".join()"
		}
		h.code = "function " + b.ref(h, h) + "(k){return " + code + "}"
	}
	return b.ref(d, h)
}

// identify returns the identity of the value v of type t as code. If part is set, something
// comes behind it, so it has to say where it ends.
func (b *builder) identify(d *decl, t types.Type, v string, part bool) string {
	code := v
	switch t = types.Unalias(b.prog.canon(t)); classOf(t) {
	case boolean, integer, text:
	case pointer, channel:
		code = b.use(d, "$inPointer") + "(" + v + ")"
	default:
		code = b.identityOf(d, t) + "(" + v + ")"
	}
	if part && !limited(t) {
		code = b.use(d, "$inText") + "(" + code + ")"
	}
	return code
}

// limited reports whether the identity of a value of type t says where it ends.
func limited(t types.Type) bool {
	switch classOf(t) {
	case text, dynamic:
		return false
	case object, array:
		of, _ := partsOf(t)
		return len(of) != 1 || limited(of[0])
	}
	return true
}

// partsOf returns the types of the parts of a struct, an array or a complex number that make it
// equal to another one, and how code gets there.
func partsOf(t types.Type) (of []types.Type, ways []string) {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Struct:
		for v := range u.Fields() {
			if v.Name() != "_" {
				of, ways = append(of, v.Type()), append(ways, "."+v.Name())
			}
		}
	case *types.Array:
		for i := range u.Len() {
			of, ways = append(of, u.Elem()), append(ways, "["+strconv.FormatInt(i, 10)+"]")
		}
	case *types.Basic: // a complex number
		return []types.Type{halfOf(t), halfOf(t)}, []string{".r", ".i"}
	}
	return of, ways
}

// exact reports whether two values of type t that are equal are always the same. NaN isn't even
// equal to itself, and 0 is equal to -0.
func exact(t types.Type) bool {
	if classOf(t) == object || classOf(t) == array {
		of, _ := partsOf(t)
		return !slices.ContainsFunc(of, func(t types.Type) bool { return !exact(t) })
	}
	return simpleKey(t)
}

// risky reports whether the key e can be one that Go refuses, such as a slice in an interface.
func (f *fn) risky(e ast.Expr) bool { return !canCompare(f.typeOf(e)) }

// sought returns the map and the key of x as two arguments, for a function that only looks for
// the key.
func (f *fn) sought(m, key ast.Expr) string {
	t, from := f.typeOf(m), f.expr(m)
	code := from.at(precAssign)
	if f.risky(key) { // Go looks at the key, too, if there is no map
		code = from.at(precOr+1) + "??" + f.b.newMap(f.d, t, "")
	}
	switch k := keyOf(t); classOf(k) {
	case object, array:
		return code + "," + f.looked(key).at(precAssign)
	case dynamic:
		return code + "," + f.boxed(key, false).at(precAssign)
	default:
		return code + "," + f.value(key, k)
	}
}

// singly reports whether l is an entry of a map in which it takes longer to look for a key, and
// can fail. So an assignment such as l += x does it only once, as in Go. With NaN in the key, each
// time would make one more entry.
func (f *fn) singly(l ast.Expr) bool {
	return f.entry(l) && !simpleKey(keyOf(f.typeOf(ast.Unparen(l).(*ast.IndexExpr).X)))
}

// upon returns the statement that gives the entry l of a map the value that change makes of its old
// one and of x, which is there before that. x can be "".
func (f *fn) upon(l ast.Expr, x string, change func(old, x js) string) string {
	names := []string{f.temp()}
	var by js
	if x != "" {
		names = append(names, f.temp())
		by, x = call(names[1]), ","+x
	}
	return f.use("$upon") + "(" + f.spotted(l) + "," + f.own("("+strings.Join(names, ",")+")=>") + change(call(names[0]), by) + x + ")"
}

// spotted returns the map, the key and the zero value of the entry l as three arguments, for a
// function that finds it or makes it.
func (f *fn) spotted(l ast.Expr) string {
	at := ast.Unparen(l).(*ast.IndexExpr)
	m := types.Unalias(f.typeOf(at.X)).Underlying().(*types.Map)
	return f.expr(at.X).at(precAssign) + "," + f.value(at.Index, m.Key()) + "," + f.b.zero(f.d, m.Elem())
}
