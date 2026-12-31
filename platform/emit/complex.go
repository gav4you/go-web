package emit

import (
	"go/token"
	"go/types"
)

// This file is about complex numbers. One is an object with the real part r and the imaginary
// part i, and nobody ever changes such an object. So several variables can have the same one.

func init() {
	addPieces(map[string]string{
		"$complex": `const $complex=(r,i)=>({r,i})`,
		"$cadd":    `const $cadd=(a,b)=>$complex(a.r+b.r,a.i+b.i)`,
		"$csub":    `const $csub=(a,b)=>$complex(a.r-b.r,a.i-b.i)`,
		"$cmul":    `const $cmul=(a,b)=>$complex(a.r*b.r-a.i*b.i,a.r*b.i+a.i*b.r)`,
		"$cneg":    `const $cneg=z=>$complex(-z.r,-z.i)`,
		"$csame":   `const $csame=(a,b)=>a.r===b.r&&a.i===b.i`,
		// Go calculates with both parts as float64 and rounds the result for a complex64.
		"$cround": `const $cround=z=>$complex(Math.fround(z.r),Math.fround(z.i))`,

		"$towards": `const $towards=(a,b)=>b<0||1/b<0?-Math.abs(a):Math.abs(a)`,

		// What Go prints with the verb v, and with println. s is set for a complex64.
		"$twofold":   `const $twofold=(z,s)=>{const[x,y]=[z.r,z.i].map(v=>$float(s?$f32(v):v));return"("+x+(/^[+-]/.test(y)?"":"+")+y+"i)"}`,
		"$asComplex": `const $asComplex=x=>x.$`,

		// The number that a text begins with, for strconv.ParseComplex. What it gives can still
		// be no number, such as 1__2.
		"$beginning": `const $beginning=s=>/^(?:nan|[+-]?(?:inf(?:inity)?|0x[\da-f_]*\.?[\da-f_]*p[+-]?\d[\d_]*|[\d_]*\.?[\d_]*(?:e[+-]?\d[\d_]*)?))/i.exec(s)[0]`,
	})
}

func isComplex64(t types.Type) bool {
	b, ok := types.Unalias(t).Underlying().(*types.Basic)
	return ok && b.Kind() == types.Complex64
}

// halfOf returns the type of the two parts of a complex number of type t.
func halfOf(t types.Type) types.Type {
	if isComplex64(t) {
		return types.Typ[types.Float32]
	}
	return types.Typ[types.Float64]
}

// twofold translates an operation on two complex numbers of type t.
func (f *fn) twofold(op token.Token, t types.Type, l, r js) js {
	name := ""
	if op == token.QUO { // Go has a function for that, too
		name = f.ref(f.b.function(f.b.prog.libraryFunction("runtime.complex128div")))
	} else {
		name = f.use(map[token.Token]string{token.ADD: "$cadd", token.SUB: "$csub", token.MUL: "$cmul"}[op])
	}
	return f.rounded(t, call(name+"("+l.at(precAssign)+","+r.at(precAssign)+")"))
}

// rounded returns the complex number z with the parts that one of type t can have.
func (f *fn) rounded(t types.Type, z js) js {
	if isComplex64(t) {
		return call(f.use("$cround") + "(" + z.at(precAssign) + ")")
	}
	return z
}

// twofoldText returns the text of the complex number z of type t, with as few digits as it needs.
func (b *builder) twofoldText(user *decl, t types.Type, z string) string {
	if isComplex64(t) {
		z += ",1"
	}
	return b.use(user, "$twofold") + "(" + z + ")"
}
