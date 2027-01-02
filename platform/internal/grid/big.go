package main

// listBig lists the functions for package math/big: every method with numbers next to the limits of
// a float64 and of 64 bits, and with random ones.
func listBig() {
	two := []string{"a", "BigInts", "b", "BigInts"}
	add("int_count", two, `
		x, y, z := BigInt(a), BigInt(b), new(big.Int)
		s.T(z.Add(x, y).String())
		s.T(z.Sub(x, y).String())
		s.T(z.Mul(x, y).String())
		s.T(z.And(x, y).String())
		s.T(z.Or(x, y).String())
		s.T(z.Xor(x, y).String())
		s.T(z.AndNot(x, y).String())
		s.T(fmt.Sprint(x.Cmp(y), x.CmpAbs(y), x, y))
		for _, f := range []func(z, x, y *big.Int) *big.Int{(*big.Int).Add, (*big.Int).Sub, (*big.Int).Mul, (*big.Int).AndNot} {
			x, y := BigInt(a), BigInt(b)
			s.B(f(x, x, y) == x)
			s.T(x.String())
			f(y, BigInt(a), y)
			s.T(y.String())
			f(y, y, y)
			s.T(y.String())
		}`)
	add("int_divide", two, `
		x, y, z, m := BigInt(a), BigInt(b), new(big.Int), new(big.Int)
		s.T(Caught(func() { z.Quo(x, y) }) + z.String())
		s.T(Caught(func() { z.Rem(x, y) }) + z.String())
		s.T(Caught(func() { z.Div(x, y) }) + z.String())
		s.T(Caught(func() { z.Mod(x, y) }) + z.String())
		s.T(Caught(func() { z.QuoRem(x, y, m) }) + z.String() + " " + m.String())
		s.T(Caught(func() { z.DivMod(x, y, m) }) + z.String() + " " + m.String())
		s.T(Caught(func() { x.DivMod(x, y, y) }) + x.String() + " " + y.String())
		s.T(Caught(func() { y.Mod(BigInt(a), BigInt(b)) }) + y.String())`)
	add("int_common", two, `
		x, y, u, v := BigInt(a), BigInt(b), new(big.Int), new(big.Int)
		g := new(big.Int).GCD(u, v, x, y)
		u.Add(u, new(big.Int)) // Go can give a number that prints as -0
		s.T(fmt.Sprint(g, u, v, new(big.Int).GCD(nil, nil, x, y), new(big.Int).GCD(nil, v, x, y), new(big.Int).GCD(new(big.Int), nil, x, y), u.Sign()))
		if y.Sign() != 0 {
			s.T(fmt.Sprint(u.ModInverse(x, y), u))
		}
		s.T(Caught(func() { s.I(big.Jacobi(x, y)) }))
		s.T(x.GCD(x, y, x, y).String() + " " + x.String() + " " + y.String())`)
	add("int_power", []string{"a", "FewBigInts", "b", "FewBigInts", "c", "FewBigInts"}, `
		x, y, m := BigInt(a), BigInt(b), BigInt(c)
		if m.Sign() == 0 && y.BitLen() > 4 && x.BitLen() > 1 {
			y.And(y, big.NewInt(63))
		}
		z := new(big.Int).Exp(x, y, m)
		s.T(fmt.Sprint(z, z == nil, x.Exp(x, y, m), x))
		if m.Sign() == 0 {
			s.T(y.Exp(BigInt(a), y, nil).String())
		}`)
	add("int_shown", []string{"f", "BigFormats", "a", "BigInts"}, `
		s.T(fmt.Sprintf(f, BigInt(a)))`)
	add("int_one", []string{"a", "BigInts"}, `
		x := BigInt(a)
		s.T(x.String())
		for _, base := range []int{2, 3, 8, 10, 16, 32, 36, 37, 62} {
			s.T(x.Text(base))
			s.T(string(x.Append([]byte("<"), base)))
			back, ok := new(big.Int).SetString(x.Text(base), base)
			s.B(ok && back.Cmp(x) == 0)
		}
		f, acc := x.Float64()
		s.T(fmt.Sprint(x.Sign(), x.BitLen(), x.TrailingZeroBits(), x.Int64(), x.IsInt64(), x.Uint64(), x.IsUint64(), f, acc))
		s.T(fmt.Sprint(new(big.Int).Not(x), new(big.Int).Neg(x), new(big.Int).Abs(x), new(big.Int).Set(x), x.ProbablyPrime(0), x.ProbablyPrime(5)))
		s.T(Caught(func() { x.ProbablyPrime(-1) }))
		s.T(Caught(func() { s.T(new(big.Int).Sqrt(x).String()) }))
		data := x.Bytes()
		s.T(fmt.Sprint(data, data == nil, new(big.Int).SetBytes(data)))
		s.T(Caught(func() { s.T(fmt.Sprint(x.FillBytes(make([]byte, 20)))) }))
		s.T(fmt.Sprint(new(big.Int).SetUint64(x.Uint64()), new(big.Int).SetInt64(x.Int64()), big.NewInt(x.Int64())))
		for _, n := range []uint{0, 1, 2, 31, 32, 52, 53, 54, 63, 64, 65, 200} {
			s.T(new(big.Int).Lsh(x, n).String())
			s.T(new(big.Int).Rsh(x, n).String())
			s.T(fmt.Sprint(x.Bit(int(n)), new(big.Int).SetBit(x, int(n), 1), new(big.Int).SetBit(x, int(n), 0)))
		}
		s.T(Caught(func() { x.Bit(-1) }) + Caught(func() { x.SetBit(x, -1, 1) }) + Caught(func() { new(big.Int).SetBit(x, 1, 2) }))
		text, err := x.MarshalText()
		s.T(fmt.Sprintf("%s %v", text, err))
		text, err = x.AppendText([]byte("a"))
		s.T(fmt.Sprintf("%s %v", text, err))
		text, err = json.Marshal(map[string]any{"p": x, "v": *x, "l": []*big.Int{x, nil}})
		s.T(fmt.Sprintf("%s %v", text, err))
		gob, err := x.GobEncode()
		s.T(fmt.Sprint(gob, err))
		var y big.Int
		s.T(fmt.Sprint(y.GobDecode(gob), &y))`)
	add("int_nil", []string{"base", "2"}, `
		var x *big.Int
		base = 10 + 6*base
		text, err := x.MarshalText()
		s.T(fmt.Sprintf("%v %s %d %x %s %v", x, x, x, x, text, err))
		text, err = x.MarshalJSON()
		s.T(fmt.Sprintf("%s %v %s", text, err, x.String()))
		s.T(string(x.Append([]byte("a"), base)) + x.Text(base))
		data, err := x.GobEncode()
		s.T(fmt.Sprint(data, err))
		var f *big.Float
		data, err = f.MarshalText()
		s.T(fmt.Sprintf("%s %v", data, err))
		s.T(Caught(func() { big.NewRat(1, 0) }) + Caught(func() { new(big.Rat).SetFrac(big.NewInt(1), new(big.Int)) }) + Caught(func() { new(big.Rat).SetFrac64(1, 0) }))
		s.T(Caught(func() { new(big.Rat).Inv(new(big.Rat)) }) + Caught(func() { new(big.Rat).Quo(big.NewRat(1, 2), new(big.Rat)) }))
		s.T(Caught(func() { big.NewFloat(math.NaN()) }) + Caught(func() { new(big.Float).SetFloat64(math.NaN()) }))
		for _, f := range []float64{math.Inf(1), math.Inf(-1), math.Copysign(0, -1), 5e-324, math.MaxFloat64} {
			s.L(ShowBigFloat(big.NewFloat(f)) + ShowBigFloat(new(big.Float).SetPrec(3).SetFloat64(f)))
		}
		r := rand1.New(rand1.NewSource(1))
		s.T(fmt.Sprint(new(big.Int).Rand(r, new(big.Int)), new(big.Int).Rand(r, big.NewInt(-5)), new(big.Int).Rand(r, big.NewInt(1)), r.Int63()))
		s.T(fmt.Sprint(new(big.Rat).SetFloat64(math.NaN()) == nil, new(big.Rat).SetFloat64(math.Inf(-1)) == nil))
		s.T(fmt.Sprint(big.MaxBase, big.MaxPrec, big.MaxExp, big.MinExp, big.Below, big.Exact, big.Above, big.RoundingMode(9), big.Accuracy(2)))`)
	add("int_read", []string{"t", "BigTexts", "base", "17"}, `
		base = []int{0, 2, 8, 10, 16, 36, 37, 62, 1, 63, -1, 3, 7, 9, 11, 20, 61}[base]
		s.T(Caught(func() {
			z, ok := big.NewInt(77).SetString(t, base)
			s.T(fmt.Sprint(z, ok))
		}))
		if base == 0 {
			var x big.Int
			for _, f := range []func([]byte) error{x.UnmarshalText, x.UnmarshalJSON} {
				x.SetInt64(5)
				err := f([]byte(t))
				s.T(fmt.Sprint(err))
				if err == nil { // otherwise Go says nothing about x
					s.T(x.String())
				}
			}
			var y struct{ X *big.Int; Y big.Int; Z map[string]*big.Rat; F *big.Float }
			err := json.Unmarshal([]byte("{\"X\":" + t + ",\"Y\":" + t + ",\"F\":\"" + t + "\",\"Z\":{\"a\":\"" + t + "\"}}"), &y)
			s.T(fmt.Sprint(err))
			if err == nil {
				s.T(fmt.Sprint(y.X, &y.Y, y.Z, y.F))
			}
		}`)
	add("int_range", []string{"i", "40", "j", "40"}, `
		a, b := int64(i-12), int64(j-12)
		s.T(fmt.Sprint(new(big.Int).MulRange(a, b), new(big.Int).Binomial(a, b), new(big.Int).Binomial(a*9, b*7), new(big.Int).MulRange(a*1e12, a*1e12+b)))`)
	add("int_prime", []string{"part", "60"}, `
		for i := range 40 {
			x := big.NewInt(int64(part*40 + i))
			if x.ProbablyPrime(0) != x.ProbablyPrime(3) {
				s.T("two answers")
			}
			s.B(x.ProbablyPrime(1))
		}
		// Numbers that pass one of the two tests or an older one, but are no primes, and some that are.
		for i, t := range strings.Fields("2047 3277 4033 4681 8321 15841 29341 42799 49141 52633 989 3239 5777 10877 27971 29681 30739 31631 39059 72389 561 1105 1729 41041 825265 321197185 5394826801 232250619601 9746347772161 " +
			"3825123056546413051 318665857834031151167461 3317044064679887385961981 6003094289670105800312596501 59276361075595573263446330101 564132928021909221014087501701 1000000007 18446744073709551557 170141183460469231731687303715884105727 170141183460469231731687303715884105725 57896044618658097711785492504343953926634992332820282019728792003956564819949") {
			if i%60 == part {
				s.T(fmt.Sprint(t, BigInt(t).ProbablyPrime(0), BigInt(t).ProbablyPrime(20)))
			}
		}`)
	add("int_root", []string{"p", "24", "i", "30"}, `
		prime := BigInt(strings.Fields("3 5 7 11 13 17 41 73 97 101 113 193 257 65537 1000003 2147483647 4294967291 4294967311 1152921504606846883 18446744073709551557 0x7fffffffffffffffffffffffffffffff 0xffffffff00000001000000000000000000000000ffffffffffffffffffffffff 0x1ffffffffffffffffffffff 0x3fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffeb")[p])
		x := new(big.Int).SetInt64(int64(i - 3))
		if i > 20 {
			x.Exp(big.NewInt(int64(i)), big.NewInt(int64(30+p)), nil)
		}
		z := new(big.Int)
		s.T(fmt.Sprint(z.ModSqrt(x, prime), z, big.Jacobi(x, prime), new(big.Int).ModInverse(x, prime)))`)
	add("int_random", []string{"seed", "150"}, `
		r := rand1.New(rand1.NewSource(int64(seed)))
		z := new(big.Int)
		for range 12 {
			x, y := AnyBigInt(r), AnyBigInt(r)
			s.T(fmt.Sprint(x, y, z.Add(x, y).Text(16)))
			s.T(z.Sub(x, y).Text(10) + z.Mul(x, y).Text(36) + z.And(x, y).Text(62) + z.Or(x, y).Text(2) + z.Xor(x, y).Text(16) + z.AndNot(x, y).Text(3))
			if y.Sign() != 0 {
				m := new(big.Int)
				z.QuoRem(x, y, m)
				s.T(fmt.Sprint(z, m))
				z.DivMod(x, y, m)
				s.T(fmt.Sprint(z, m))
				s.T(fmt.Sprint(z.ModInverse(x, y), z.Exp(x, big.NewInt(int64(r.Intn(1000))), y)))
			}
			u, v := new(big.Int), new(big.Int)
			s.T(fmt.Sprint(z.GCD(u, v, x, y), new(big.Int).Add(u, new(big.Int)), v))
			s.T(fmt.Sprint(z.Sqrt(x.Abs(x)), z.Rand(r, z.Add(x, big.NewInt(1)))))
			k := uint(r.Intn(300))
			s.T(fmt.Sprint(z.Lsh(y, k), z.Rsh(y, k), y.Bit(int(k)), y.BitLen(), y.TrailingZeroBits(), y.Bytes()))
			f, acc := y.Float64()
			s.T(fmt.Sprint(f, acc))
		}`)

	add("int_secret", []string{"x", "FewContents", "t", "BigInts"}, `
		limit := BigInt(t)
		s.T(Caught(func() { s.T(fmt.Sprint(secret.Int(strings.NewReader(strings.Repeat(x, 6)), limit))) }))
		s.T(Caught(func() {
			n, err := secret.Int(secret.Reader, limit)
			s.B(err == nil && n.Sign() >= 0 && n.Cmp(limit) < 0)
		}))`)
	add("int_primes", []string{"size", "130"}, `
		size -= 2
		for range 5 {
			p, err := secret.Prime(secret.Reader, size)
			s.T(fmt.Sprint(err, err == nil && p.BitLen() == size && p.Bit(size-2) == 1 && p.ProbablyPrime(20)))
		}`)

	fractions := []string{"a", "BigRats", "b", "BigRats"}
	add("rat_count", fractions, `
		x, y, z := BigRat(a), BigRat(b), new(big.Rat)
		s.T(z.Add(x, y).String())
		s.T(z.Sub(x, y).String())
		s.T(z.Mul(x, y).String())
		s.T(Caught(func() { z.Quo(x, y) }) + z.String())
		s.T(fmt.Sprint(x.Cmp(y), x, y))
		s.T(x.Add(x, y).String() + y.Mul(x, y).String() + y.Sub(y, y).String())
		s.T(new(big.Rat).SetFrac(BigRat(a).Num(), big.NewInt(-6)).String())`)
	add("rat_one", []string{"a", "BigRats"}, `
		x := BigRat(a)
		s.T(x.String() + " " + x.RatString() + " " + x.Num().String() + " " + x.Denom().String())
		for _, n := range []int{0, 1, 2, 5, 20, 400} {
			s.T(x.FloatString(n))
		}
		f, exact := x.Float64()
		g, exact2 := x.Float32()
		digits, exact3 := x.FloatPrec()
		s.T(fmt.Sprint(f, exact, g, exact2, digits, exact3, x.Sign(), x.IsInt()))
		s.T(fmt.Sprint(new(big.Rat).Neg(x), new(big.Rat).Abs(x), new(big.Rat).Set(x), new(big.Rat).SetInt(x.Num()), new(big.Rat).SetInt64(-3), new(big.Rat).SetUint64(1<<63)))
		s.T(Caught(func() { s.T(new(big.Rat).Inv(x).String()) }))
		s.T(new(big.Rat).SetFloat64(f).String())
		text, err := x.MarshalText()
		s.T(fmt.Sprintf("%s %v", text, err))
		text, err = json.Marshal([]*big.Rat{x, nil})
		s.T(fmt.Sprintf("%s %v", text, err))
		gob, err := x.GobEncode()
		var y big.Rat
		s.T(fmt.Sprint(gob, err, y.GobDecode(gob), &y))
		x.Num().SetInt64(5)
		x.Denom().SetInt64(9)
		s.T(x.String())`)
	add("rat_shown", []string{"f", "BigFormats", "a", "BigRats"}, `
		if strings.ContainsAny(f[len(f)-1:], "sqxXT") || f == "%v" { // the others print the fields
			s.T(fmt.Sprintf(f, BigRat(a)))
		}`)
	add("rat_read", []string{"t", "BigTexts"}, `
		z, ok := big.NewRat(7, 8).SetString(t)
		s.T(fmt.Sprint(z, ok))
		var x big.Rat
		err := x.UnmarshalText([]byte(t))
		s.T(fmt.Sprint(err))
		if err == nil {
			s.T(x.String())
		}`)
	add("rat_random", []string{"seed", "100"}, `
		r := rand1.New(rand1.NewSource(int64(seed)))
		any := func() *big.Rat {
			b := AnyBigInt(r)
			return new(big.Rat).SetFrac(AnyBigInt(r), b.Add(b.Lsh(b, 1), big.NewInt(1)))
		}
		z := new(big.Rat)
		for range 10 {
			x, y := any(), any()
			s.T(fmt.Sprint(z.Add(x, y)) + fmt.Sprint(z.Sub(x, y)) + fmt.Sprint(z.Mul(x, y)) + fmt.Sprint(x.Cmp(y)))
			f, exact := x.Float64()
			g, exact2 := y.Float32()
			k, exact3 := x.FloatPrec()
			s.T(fmt.Sprint(f, exact, g, exact2, k, exact3) + x.FloatString(r.Intn(40)))
			t := AnyNumberText(r)
			z, ok := new(big.Rat).SetString(t)
			s.T(fmt.Sprint(t, z, ok))
		}`)

	add("float_count", []string{"a", "BigFloats", "b", "BigFloats", "prec", "6"}, `
		prec = []int{0, 1, 24, 53, 64, 150}[prec]
		x, y := BigFloat(a, 80, 0), BigFloat(b, 60, 0)
		for m := big.ToNearestEven; m <= big.ToPositiveInf; m++ {
			for _, f := range []func(z, x, y *big.Float) *big.Float{(*big.Float).Add, (*big.Float).Sub, (*big.Float).Mul, (*big.Float).Quo} {
				z := new(big.Float).SetPrec(uint(prec)).SetMode(m)
				s.L(Caught(func() { f(z, x, y) }) + ShowBigFloat(z))
			}
		}
		s.I(x.Cmp(y))
		z := new(big.Float).Copy(x)
		s.L(Caught(func() { z.Add(z, y) }) + ShowBigFloat(z))
		s.L(Caught(func() { z.Quo(y, z) }) + ShowBigFloat(z))
		s.L(Caught(func() { z.Sub(z, z) }) + ShowBigFloat(z))`)
	add("float_far", []string{"far", "20", "mode", "6"}, `
		// The smaller number only decides how the larger one is rounded.
		by := []int{50, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 120, 1000, 100000, 3000000}[far]
		for _, t := range []string{"1", "-1", "0x1.fffffffffffffp0", "0x1.0000000000001p0", "-0x1.8p0"} {
			x := BigFloat(t, 60, 0)
			for _, u := range []string{"1", "-1", "0x1.8p0", "0x1.fffffffffffffp0"} {
				y := BigFloat(u, 80, 0)
				for _, n := range []int{by, -by} {
					y := new(big.Float).SetMantExp(y, n)
					for _, prec := range []uint{4, 53, 60} {
						z := new(big.Float).SetPrec(prec).SetMode(big.RoundingMode(mode))
						s.L(ShowBigFloat(z.Add(x, y)) + ShowBigFloat(z.Sub(x, y)) + ShowBigFloat(z.Sub(y, x)))
					}
				}
			}
		}`)
	add("float_one", []string{"a", "BigFloats", "mode", "6", "prec", "7"}, `
		x := BigFloat(a, uint([]int{1, 2, 24, 53, 64, 65, 200}[prec]), big.RoundingMode(mode))
		s.L(ShowBigFloat(x))
		f, acc1 := x.Float64()
		g, acc2 := x.Float32()
		i, acc3 := x.Int64()
		u, acc4 := x.Uint64()
		whole, acc5 := x.Int(nil)
		q, acc6 := x.Rat(nil)
		s.L(fmt.Sprint(f, acc1, g, acc2, i, acc3, u, acc4, acc5, acc6, x.Sign(), x.IsInt(), x.IsInf()))
		if whole != nil && x.MantExp(nil) < 200 {
			s.L(fmt.Sprint(whole))
		}
		if q != nil && x.MantExp(nil) < 200 && x.MantExp(nil) > -200 {
			s.L(fmt.Sprint(q))
			s.L(ShowBigFloat(new(big.Float).SetMode(big.RoundingMode(mode)).SetRat(q)) + ShowBigFloat(new(big.Float).SetInt(whole)))
		}
		if x.Sign() >= 0 {
			s.L(ShowBigFloat(new(big.Float).Sqrt(x)) + ShowBigFloat(new(big.Float).SetPrec(300).Sqrt(x)) + ShowBigFloat(new(big.Float).SetPrec(10).Sqrt(x)))
		} else {
			s.T(Caught(func() { new(big.Float).Sqrt(x) }))
		}
		m := new(big.Float)
		exp := x.MantExp(m)
		s.L(fmt.Sprint(exp) + ShowBigFloat(m) + ShowBigFloat(new(big.Float).SetMantExp(x, 77)) + ShowBigFloat(new(big.Float).SetMantExp(m, -5)))
		s.L(ShowBigFloat(new(big.Float).Neg(x)) + ShowBigFloat(new(big.Float).Abs(x)) + ShowBigFloat(new(big.Float).SetPrec(5).Set(x)) + ShowBigFloat(new(big.Float).Copy(x).SetPrec(3)) + ShowBigFloat(new(big.Float).Copy(x).SetPrec(0)) + ShowBigFloat(new(big.Float).Copy(x).SetMode(big.AwayFromZero)))
		s.L(ShowBigFloat(new(big.Float).SetInt64(i)) + ShowBigFloat(new(big.Float).SetUint64(u)) + ShowBigFloat(new(big.Float).SetPrec(10).SetInt64(i)) + ShowBigFloat(new(big.Float).SetInf(mode%2 == 0)))
		for _, c := range "beEfgGpxXq" {
			for _, p := range []int{-1, 0, 1, 5, 30} {
				s.L(x.Text(byte(c), p))
			}
		}
		s.L(string(x.Append([]byte("<"), 'g', 7)) + x.String())
		text, err := x.MarshalText()
		s.T(fmt.Sprintf("%s %v", text, err))
		var y big.Float
		s.T(fmt.Sprint(y.UnmarshalText(text), &y, y.Prec()))
		text, err = json.Marshal(struct{ F *big.Float; G big.Float }{x, *x})
		s.T(fmt.Sprintf("%s %v", text, err))`)
	add("float_shown", []string{"f", "BigFormats", "a", "BigFloats", "prec", "2"}, `
		s.T(fmt.Sprintf(f, BigFloat(a, uint(53+20*prec), 0)))`)
	add("float_read", []string{"t", "BigTexts", "base", "6"}, `
		s.T(Caught(func() {
			x, b, err := big.ParseFloat(t, []int{0, 2, 8, 10, 16, 36}[base], 70, big.ToZero)
			s.T(fmt.Sprint(x, b, err))
		}))
		x, ok := big.NewFloat(7).SetString(t)
		s.T(fmt.Sprint(x, ok))
		var y big.Float
		s.T(fmt.Sprint(y.UnmarshalText([]byte(t)), &y))`)
	add("float_random", []string{"seed", "300"}, `
		r := rand1.New(rand1.NewSource(int64(seed)))
		for range 8 {
			x, y := AnyBigFloat(r), AnyBigFloat(r)
			for i, f := range []func(z, x, y *big.Float) *big.Float{(*big.Float).Add, (*big.Float).Sub, (*big.Float).Mul, (*big.Float).Quo} {
				z := new(big.Float).SetMode(big.RoundingMode(r.Intn(6)))
				if r.Intn(4) != 0 {
					z.SetPrec(uint(1 + r.Intn(200)))
				}
				s.L(fmt.Sprint(i) + Caught(func() { f(z, x, y) }) + ShowBigFloat(z))
			}
			f, acc1 := x.Float64()
			g, acc2 := x.Float32()
			s.L(fmt.Sprint(f, acc1, g, acc2, x.Cmp(y)))
			s.L(ShowBigFloat(y.Sqrt(y.Abs(y))))
			p := r.Intn(50)
			s.L(x.Text('g', p) + x.Text('e', p) + x.Text('f', p) + x.Text('x', p) + x.Text('g', -1) + x.Text('b', 0))
			t := AnyNumberText(r)
			z := new(big.Float).SetPrec(uint(r.Intn(200))).SetMode(big.RoundingMode(r.Intn(6)))
			_, b, err := z.Parse(t, 0)
			s.L(fmt.Sprint(t, b, err) + ShowBigFloat(z))
		}`)
}
