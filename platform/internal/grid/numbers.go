package main

import (
	"embed"
	"fmt"
	"go/types"
	"strings"
)

// These ask the three packages for numbers by chance. All of them are called rand, so each
// package has a file of its own.
//
//go:embed values/rand.go values/randv2.go values/secrets.go
var byChance embed.FS

// listNumbers lists all functions of packages math and math/cmplx, with the numbers at which they take another
// way and with others, and the packages that give numbers by chance.
//
// Go itself doesn't always give the same last digit: for some processors it has math.Exp and a
// few others in machine code, and on some it multiplies and adds in one step. Page code gives
// what Go gives as WebAssembly, so that is what this page is compared with.
func listNumbers() {
	imp := sources()
	var values []string // the functions from one number to another
	p := load(imp, "math")
	for _, name := range p.Scope().Names() {
		if f, ok := p.Scope().Lookup(name).(*types.Func); ok && f.Exported() {
			if types.Identical(f.Type(), p.Scope().Lookup("Sin").Type()) {
				values = append(values, "math."+name)
			}
			addNumber("math", name, f.Signature())
		}
	}
	p = load(imp, "math/cmplx")
	for _, name := range p.Scope().Names() {
		if f, ok := p.Scope().Lookup(name).(*types.Func); ok && f.Exported() {
			addNumber("cmplx", name, f.Signature())
		}
	}
	add("Values", []string{"which", fmt.Sprint(len(values)), "x", "Reals"}, "s.F([]func(float64) float64{"+strings.Join(values, ", ")+"}[which](x))")
	add("Powers", []string{"x", "61", "y", "61"}, "s.F(math.Pow(float64(x-30), float64(y-30)))\ns.F(math.Pow(float64(x)/4, float64(y-30)/4))")
	add("Powers_of_two", []string{"power", "2110"}, `
		power -= 1080
		x := math.Ldexp(1, power)
		frac, exp := math.Frexp(math.Ldexp(1.25, power))
		s.I(exp)
		s.I(math.Ilogb(x))
		for _, y := range []float64{x, frac, math.Ldexp(-0.7, power), math.Log2(x), math.Log10(x), math.Logb(x), math.Exp2(float64(power)), math.Pow(2, float64(power)), math.Sqrt(x), math.Cbrt(x), math.Pow10(power), math.Pow(10, float64(power))} {
			s.F(y)
		}`)
	add("Prices", []string{"from", "300"}, `
		for cents := from * 50; cents < from*50+50; cents++ {
			price := float64(cents) / 100
			s.F(math.Round(price*119) / 100)
			s.F(math.Floor(price*93+0.5) / 100)
			s.F(math.Ceil(price/3*100) / 100)
		}`)

	for path, file := range map[string]string{"math/rand": "rand.go", "math/rand/v2": "randv2.go", "crypto/rand": "secrets.go"} {
		text, _ := byChance.ReadFile("values/" + file)
		complain(unasked(load(imp, path), string(text), func(name string, _ types.Object) bool {
			if name == "rand.Rand.N" { // new in Go 1.27, and so not in package values
				add("Rand_N", []string{"seed", "50"}, "r := rand.New(rand.NewPCG(1, uint64(seed)))\nfor range 9 {\ns.Show(r.N(10), r.N(uint8(200)), r.N(XNum[9]), r.N(uint64(1)<<63), r.N(int64(1)<<40))\n}")
				return true
			}
			return path == "crypto/rand" && (name == "rand.Int" || name == "rand.Prime") // they need math/big
		}))
	}
	add("Seeded", []string{"seed", "400"}, "Seeded(s, seed)")
	add("SeededV2", []string{"seed", "400"}, "SeededV2(s, seed)")
	add("Sources", []string{"seed", "400"}, "Sources(s, seed)")
	add("Unlikely", []string{"which", "9"}, "Unlikely(s, which)")
	add("UnlikelyV2", []string{"which", "13"}, "UnlikelyV2(s, which)")
	add("Unseeded", []string{"one", "3"}, "Unseeded(s)\nUnseededV2(s)\nThirds(s)\nSecrets(s)\n_ = one")
}

// addNumber adds the calls of a function of package math or math/cmplx.
func addNumber(pkg, name string, sig *types.Signature) {
	var over, args, some []string
	for v := range sig.Params().Variables() {
		a := fmt.Sprintf("a%d", len(args))
		from, random, arg := "", "Real(roll)", a
		switch v.Type().String() {
		case "float64":
			from = "Reals"
		case "float32":
			from, random, arg = "Reals", "float32(Real(roll))", "float32("+a+")"
		case "int":
			from, random = "Exponents", "roll(2400)-1200"
			if name == "Jn" || name == "Yn" { // they need a time that grows with it
				from, random = "Degrees", "roll(40)-9"
			}
		case "complex128":
			from, random = "Waves", "complex(Real(roll), Real(roll))"
			if len(args) > 0 {
				from = "FewWaves"
			}
		case "uint32":
			from, random = "Xuint32", "uint32(roll(1<<28)<<14^roll(1<<28))"
		case "uint64":
			from, random = "Xuint64", "uint64(roll(1<<28))<<40^uint64(roll(1<<28))<<20^uint64(roll(1<<28))"
		}
		if len(args) > 0 && from == "Reals" {
			from = "FewReals"
		}
		over = append(over, a, from)
		args = append(args, arg)
		some = append(some, random)
	}
	if len(args) == 3 {
		over[1] = "FewReals"
	}
	var results []string
	notes := ""
	for v := range sig.Results().Variables() {
		r := fmt.Sprintf("r%d", len(results))
		results = append(results, r)
		notes += map[types.Type]string{
			types.Typ[types.Float64]:    "s.F(" + r + ")\n",
			types.Typ[types.Float32]:    "s.F(float64(" + r + "))\n",
			types.Typ[types.Complex128]: "s.C(" + r + ")\n",
			types.Typ[types.Int]:        "s.I(" + r + ")\n",
			types.Typ[types.Bool]:       "s.B(" + r + ")\n",
			types.Typ[types.Uint32]:     "s.I(int(" + r + "))\n",
			types.Typ[types.Uint64]:     "s.Show(" + r + ")\n",
		}[v.Type()]
	}
	call := strings.Join(results, ", ") + " := " + pkg + "." + name + "("
	if over == nil {
		over = []string{"one", "1"}
		notes += "_ = one\n"
	}
	add(pkg+"_"+name, over, call+strings.Join(args, ", ")+")\n"+notes)
	if args != nil {
		add(pkg+"_"+name+"_random", []string{"seed", "300"}, "roll := Dice(seed)\nfor range 30 {\n"+call+strings.Join(some, ", ")+")\n"+notes+"}")
	}
}
