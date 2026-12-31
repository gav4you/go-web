package main

import (
	"fmt"
	"strings"
)

// Where a page's code runs often, it gets another form: one question for a whole formula, the elements of
// lists without a call, and variables of the type uint32 as signed numbers. See heat.go in package emit
// for what counts as often. Each case here has two loops around it, which is enough in a page.

// formulas have several steps, and JavaScript can only do them at once while a and b are small.
var formulas = strings.Split(`a*3 + b
a*b + 1
a*b - b*2 + a
(a + b) * (a + b + 1) / 2 + a + 1
a*a + b*b
a - b*1000 - 7
(a*3877 + 29573) % 139968
a*8 + b&7
(a + 1) / 2 * (b - 1)
a/3 + b/7 - 1
a<<3 + b<<1
a<<20 | b&1023
(a + b) >> 1
(a+b)>>3 + (a-b)<<2
a*b%1000 + b*a%7
-a + -b
^a*2 + b
a*b*b + 5
a + b + a + b + a
a - (b - (a - (b - 1)))
min(a, b)*2 + 1
a*2 - T(len(list))
T(uint8(a))*5 + b*3
T(int32(a)) + b*2
T(uint32(a*5 + b))
a&^3 + b*2
(a ^ b) * 2 + 1
(0-a)*3 - 1
(a - 1) * (b + 1) * 0
a<<(b&7) + b
a>>(b&63) + 1
(a+b)*2 >> uint(b&31) * 3
T(uint8(list[2]))*3 + a*2
T(list[0]) + a*2 - 1
T(Doubled(int(b))) + a*2 + 1
up(&a)*2 + a*3 + b
a*2 + up(&b) + b*2
a*1000003 + b*999983`, "\n")

// indexes are the ways to name an element by a formula. Only i can be far away.
var indexes = strings.Split(`i
i - 1
i + j
i*2 + j
j - i
(i+j)*2 - 1
i*j
i*i - j
p.N*i + 1
p.N + i - j
len(c) - 1 - i
i&7
i%5
i >> 1
i/2 + 1
int(u) + i
int(u)*2 - j
i + j - i
i*3 - i*2
(i + 1<<40) - 1<<40`, "\n")

// uses are what happens at such a place, with a list of whole numbers.
var uses = strings.Split(`s.I(c[AT])
c[AT] = 7
c[AT] = j / zero
c[AT] = c[j] / zero
c[AT] += 3
c[AT] -= c[0] + j
c[AT] *= i
c[AT]++
c[AT], c[1] = c[1], c[AT]
c[AT] = Doubled(c[AT])
c[AT] = c[AT] + c[j]*2
c[AT] = c[c[AT]&3]
c[j], i = c[AT], i+1
x := &c[AT]; *x = 9
c[AT] = len(fmt.Sprint(c[AT]))
if c[AT] > 5 { s.I(c[AT]) }
s.I(c[AT]*3 + c[j]*2 + i)
turn := func() int { i = 1; return 7 }; c[AT] = turn()
turn := func() int { c[1]++; j = 2; return c[1] }; c[AT] += turn()
turn := func() int { c[1]++; j = 2; return c[1] }; c[AT] = c[j] + turn()*2
turn := func() int { i--; return 1 }; c[turn()+AT] = i
turn := func() int { i--; return 1 }; s.I(c[AT] + turn()*2 + c[AT])
got := func() []int { s.I(9); return c[:] }; s.I(got()[AT])
got := func() []int { s.I(9); return c[:] }; got()[AT] = j
got := func() []int { s.I(9); return c[:] }; got()[AT] += j*2
o := &struct{ C []int }{c[:]}; o.C[AT] = i; s.I(o.C[AT])
o := [][]int{nil, c[:]}; o[1][AT] = i; s.I(o[j&1][AT])`, "\n")

// others are uses of a list of something else, with its type and its elements.
var others = [][3]string{
	{"float64", "0.5, 1, -2, 1e300, 0", "s.F(c[AT])\nc[AT] = 2.5\nc[AT] += c[j] / 2\nc[AT], c[1] = c[1], c[AT]\nc[AT] = c[AT]*c[j] - c[0]\nc[AT]--"},
	{"string", `"a", "b", "", "ä", "e"`, "s.T(c[AT])\nc[AT] = \"z\"\nc[AT] += c[j]\nc[AT], c[1] = c[1], c[AT]\ns.I(len(c[AT]))\ns.B(c[AT] < c[j])"},
	{"uint32", "0, 1, 1 << 31, 1<<32 - 1, 77", "s.I(int(c[AT]))\nc[AT] = u\nc[AT] += c[j]\nc[AT], c[1] = c[1], c[AT]\nc[AT] = c[AT] ^ c[j] + u\nc[AT] <<= 1\nc[AT]--"},
	{"uint8", "0, 1, 128, 255, 77", "s.I(int(c[AT]))\nc[AT] = uint8(i)\nc[AT] += c[j]\nc[AT] = c[AT]*3 + c[j]\nc[AT] = ^c[AT]"},
	{"uint64", "0, 1, 1 << 53, 1<<64 - 1, 77", "s.I(int(c[AT]))\nc[AT] = uint64(i)\nc[AT] += c[j]\nc[AT] = c[AT]*3 + c[j]\nc[AT] = ^c[AT]"},
	{"Pair", `{1, "a"}, {2, "b"}, {}, {4, "d"}, {5, "e"}`, "s.I(c[AT].X)\nc[AT].X = 7\nc[AT].X += c[j].X\nc[AT], c[1] = c[1], c[AT]\nx := c[AT]; x.X = 9; s.I(c[j].X)\nc[AT] = Pair{j, \"n\"}\ns.B(c[AT] == c[j])"},
	{"[2]int", "{1, 2}, {3, 4}, {}, {7, 8}, {9, 1}", "s.I(c[AT][1])\nc[AT][j&1] = 7\nc[AT][0] += c[j][1]\nc[AT], c[1] = c[1], c[AT]\nx := c[AT]; x[0] = 9; s.I(c[j][0])\nc[AT] = [2]int{j, j}"},
	{"[]int", "{1, 2}, nil, {}, {7, 8}, {9, 1}", "s.I(len(c[AT]))\nc[AT] = append(c[AT], j)\nc[AT][j] += 5\nc[AT], c[1] = c[1], c[AT]\nx := c[AT]; x[0] = 9; s.I(len(c[j]))"},
	{"any", `1, "b", nil, 2.5, uint8(9)`, "s.A(c[AT])\nc[AT] = j\nc[AT] = c[j]\nc[AT], c[1] = c[1], c[AT]\ns.B(c[AT] == c[j])"},
	{"*Pair", `{1, "a"}, nil, {3, "c"}, {4, "d"}, {5, "e"}`, "s.B(c[AT] == nil)\nc[AT].X = 7\nc[AT] = c[j]\nc[AT], c[1] = c[1], c[AT]\nc[AT].X += c[j].X"},
}

// containers are what c can be.
var containers = [][2]string{
	{"slice", "c := []TYPE{LIST}"},
	{"part", "all := []TYPE{LIST}\nc := all[1:3:4]"},
	{"nil", "var c []TYPE"},
	{"array", "c := [5]TYPE{LIST}"},
	{"behind", "c := &[5]TYPE{LIST}"},
	{"nothing", "var c *[5]TYPE"},
	{"field", "o := &struct{ C []TYPE }{[]TYPE{LIST}}\nc := o.C"},
}

// bitSteps are statements for x, y and z of the type uint32. In the loops around them, all three get values
// that need no more than their lowest 32 bits.
var bitSteps = strings.Split(`x = y
x = y + z
x = x*y - z
x = x / (y | 1)
x = x % (y | 3)
x = -x
x = ^x
x = x << 7 | x >> 25
x = x << (y & 63)
x = x >> (y & 63)
x <<= z & 31
x >>= 3
x &^= y
x |= 1 << 31
x++
x--
x -= y + z + x + 1
x *= x
x /= 3
x %= 1000
x, y = y, x
x, y, z = y+1, z-1, x*3
x, y = HalvesOf(y)
x = max(x, y)
x = min(x, y) - 1
x = uint32(int32(x) >> 3)
x = uint32(uint8(x)) * 3
x = uint32(int(y) - 5)
x = uint32(uint64(x) * uint64(y) >> 32)
x = uint32(float64(y) / 3)
x = list[y&3]
x = list[y&3] + list[z&3]
list[x&3] = y
list[x&3] += y - z
list[x%4]++
x = o.U
x = o.U + y
o.U = x
o.U ^= x + y
x += uint32(len(fmt.Sprint(y)))
x = bits.RotateLeft32(y, 13)
x = bits.RotateLeft32(y+z, 13) + x
x = bits.RotateLeft32(list[z&3], int(z&63)-31)
x = bits.RotateLeft32(bits.RotateLeft32(x, 3), k) ^ y
if x > y { x = z }
if x == y { x = z } else if x != z { y = x }
if x >= 1<<31 { z++ }
for x > 100 { x /= 7; z += x }
for i := x; i > 9; i /= 5 { z ^= i }
for i := range x & 3 { y += i*x }
for _, v := range list { x = x*33 ^ v }
for i, v := range list { x += v << i }
func() { x ^= y; z = x }()
f := func(d uint32) uint32 { d ^= d << 3; x += d; return d }; y = f(y)
defer func(d uint32) { s.I(int(d)) }(x)
switch x & 3 { case 0: y++; case 1: z = x; default: x-- }
switch x { case y: z++; case z: y++ }
var v any = x; w, _ := v.(uint32); y += w
v := [2]uint32{x, y}; v[x&1]++; z = v[0] ^ v[1]
v := struct{ A, B uint32 }{x, y}; v.A += v.B; z ^= v.A
m := map[uint32]uint32{x: y}; m[y] += x; z += m[x]
v := []uint32{x, y, z}; slices.Sort(v); x = v[1]
s.B(x < y); s.B(x == z)
s.I(int(x)); s.I(int(int32(y)))
s.F(float64(x)); s.T(strconv.FormatUint(uint64(y), 16)); s.A(z)
y := x + 1; x = y; { x := y * 2; z += x }
var v uint32; v += x; v = v*v + y; x = v
const c = 0x9e3779b9; x += c; y = c
x = Twist(x); y = Twist(x + y)
x, _ = HalvesOf(x + 1); _, y = HalvesOf(y)
p := &z; *p += x; x = *p`, "\n")

// together are loops with variables that count together.
var together = strings.Split(`i := 0; for i < m { j := i + 1; s.I(i); i = j }
i, j := 0, m; for i < j { i, j = i+1, j-1; s.I(i*100 + j) }
i, j := m, 0; for i > 0 { j = i - 1; i = j; s.I(j) }
j := 0; for i := 0; i < m; i++ { j = i + 2; s.I(j) }; s.I(j)
low, high := 0, m; for low < high { mid := (low + high) / 2; if mid*mid < m { low = mid + 1 } else { high = mid } }; s.I(low)
child := 0; for root := 0; ; root = child { child = 2*root + 1; if child >= m { break }; if child+1 < m { child++ }; s.I(child) }
a, b := 1, 1; for range m { a, b = b, a+b }; s.I(a)
i, k := 0, 1<<53 - 5; for i < m { i, k = i+1, k+1 }; s.I(k)
i, k := m, 0; for ; i > 0; i-- { k = i; i = k - 1 }; s.I(k)
i, j := 0, 0; for i < m { if i%2 == 0 { j = i + 1; i = j } else { i, j = j + 1, i }; s.I(i - j) }
var a, b uint; b = uint(m); for a < b { a, b = a + 1, b - 1 }; s.I(int(a - b))
i, j := 0, 1; for range m { i = j; j = i + 3; j++ }; s.I(j)
i, j := 0, 1; for range m { i = j + 4; j = i - 4; j = -j }; s.I(i + j)
var list [9]int; i := 0; for range m { j := i + 1; if j == len(list) { j = 0 }; list[i] += j; i = j }; for _, v := range list { s.I(v) }
i, j := 1<<53 - 9, -7; for range m { j = i + 1; i = j }; s.I(i); s.I(i*3 + j)
i, j := -1<<53 + 9, 7; for range m { j = i - 1; i = j }; s.I(i); s.I(j - i*2)
i, j := 1<<53 - 9, 0; for range m { j = i + 5; i = j }; s.I(i); s.I(j)
i, j, k := 1<<53 - 9, 0, 1; for range m { j = i + 1; k = j + 2; i = k }; s.I(i + 1); s.I(k + j)
i, j := 0, 1<<53 - 9; for k := i; k < m; k++ { i = j + 1; j = i; if k == 13 { j = k } }; s.I(i + 1); s.I(j)
var i, j uint = 9, 0; for range m { j = i - 1; i = j }; s.I(int(i)); s.I(int(i>>3 + j))
var i, j int32 = 1<<31 - 9, 0; for range m { j = i + 1; i = j }; s.I(int(i)); s.I(int(j - 2))
var i, j uint8 = 9, 0; for range m { j = i - 1; i = j }; s.I(int(i)); s.I(int(j) - 2)
for i := uint(m); i > 0 && i < 100; i-- { j := i - 4; i = j; s.I(int(j)) }
list, i := []int{1, 2, 3}, 5; s.Left(func() { for range m { j := i - 1; i = j; if i < 3 { s.I(list[i]) } } }); s.I(i)
list, i := []int{1, 2, 3}, -2; s.Left(func() { for range m { j := i + 1; i = j; if i >= 0 { s.I(list[j]) } } }); s.I(i)
k := m * 1000000007 * 1000003; i := 0; for range 3 { i = k + 1 }; s.I(i*5)
k := m * 1000000007 * 1000003; i, j := 0, 0; for range 3 { i = j + 1; j = i; i = k - 1 }; s.I(i*5 + j)
k := m * 1000000007 * 1000003; i, j := 0, 0; for range 3 { j = i + k; i = j }; s.I(i*5 + j)
list := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}; s.Left(func() { for i := m % 9; i >= 0; i-- { j := i - 4; i = j; s.I(list[i]) } })
list := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}; s.Left(func() { for i := m % 9; i < len(list); i++ { j := i + 4; i = j; s.I(list[i]) } })`, "\n")

// functions are called in loops, so what is in there runs often, too, through whatever calls.
const functions = `
func NAMEdigits(n, width int) string {
	text := ""
	for ; n > 0 || width > 0; width-- {
		text = string(rune('0'+n%10*1+0)) + text
		n /= 10
	}
	return text
}

func NAMEcell(a, b int) int { return (a+b)*(a+b+1)/2 + a*7 - b }

func NAMEgrow(list []int, n int) int {
	if n == 0 {
		return list[len(list)-1]*2 - list[0]
	}
	list[n%len(list)] = list[(n*5+1)%len(list)]*3 + n
	return NAMEgrow(list, n-1) + n*2 - 1
}

func NAMEeven(list []int, i int) bool {
	if i >= len(list) {
		return true
	}
	return list[i]%2*3 == 0 && NAMEodd(list, i+1)
}

func NAMEodd(list []int, i int) bool { return i*2+1 < len(list)*2 && !NAMEeven(list, i+1) }

func NAMEmixed(x uint32) (r uint32) {
	defer func() { r ^= r >> 9 }()
	for i := range 3 {
		for range 2 {
			r = r<<5 ^ x + uint32(i)
			x += r
		}
	}
	return r + 1
}

type NAMEseed struct{ a, b uint32 }

func (r *NAMEseed) next() uint32 {
	x := r.a
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	r.a, r.b = x, r.b+362437
	return x + r.b
}
`

func listBusy() {
	for i, f := range formulas {
		for _, t := range []string{"int", "uint64"} {
			near := map[string]string{"int": "Near", "uint64": "NearUnsigned"}[t]
			f := strings.ReplaceAll(f, "T(", "TYPE(")
			add(fmt.Sprintf("busy_formula_%s_%02d", t, i), []string{"a", near}, `
		list, up := []int{1, 2, 3}, func(p *TYPE) TYPE { *p++; return *p }
		for _, m := range []int{0, 1, 5, 11, 23, 38, 52, 75, 90, 131} {
			for _, b := range []TYPE{NEAR[(m*7+int(uint(a)%181))%len(NEAR)], TYPE(m)} {
				_ = b
				s.I(int(`+f+`))
				s.F(float64(`+f+`))
				a++
			}
		}
		s.B(len(list) == 3 && up != nil)`, t)
			fns[len(fns)-1].body = strings.ReplaceAll(fns[len(fns)-1].body, "NEAR", near)
		}
	}

	// use adds the cases for one use of an element, with each container and a share of the indexes.
	use := func(name, elem, elems, use string, turn int) {
		show := map[string]string{"*Pair": "s.B(c[i] != nil)", "[]int": "s.T(fmt.Sprint(c[i]))"}[elem]
		if show == "" {
			show = "s.A(c[i])"
		}
		for k, c := range containers {
			show, list := show, strings.NewReplacer("TYPE", elem, "LIST", elems).Replace(c[1])
			if c[0] == "nothing" {
				show = "_ = i"
			}
			var each []string
			for i, at := range indexes {
				if (i+k+turn)%4 == 0 || elem == "int" && (c[0] == "slice" || c[0] == "array") {
					each = append(each, `
					for _, i := range Far {
						`+list+`
						s.Left(func() {
							for range 1 {
								for range 1 {
									`+strings.ReplaceAll(use, "AT", at)+`
								}
							}
						})
						s.I(i)
						for i := range len(c) {
							`+show+`
						}
					}`)
				}
			}
			addEach(name+"_"+c[0], []string{"j", "4", "none", "Xbool"}, each)
			f := &fns[len(fns)-1]
			f.body = `
			u, zero, p := uint32(3), 0, &struct{ N int }{2}
			if none {
				p = nil
			}
			_, _, _ = u, zero, p
			` + f.body
		}
	}
	for i, u := range uses {
		use(fmt.Sprintf("busy_int_%02d", i), "int", "1, 2, 3, 4, 5", u, i)
	}
	for _, o := range others {
		name := strings.NewReplacer("*", "to_", "[", "_", "]", "_").Replace(o[0])
		for i, u := range strings.Split(o[2], "\n") {
			use(fmt.Sprintf("busy_%s_%02d", name, i), o[0], o[1], u, i)
		}
	}

	for i, step := range bitSteps {
		add(fmt.Sprintf("busy_bits_%02d", i), []string{"x", "Xuint32", "y", "Xuint32"}, `
		z, list, o := x^y, []uint32{1, 1 << 31, 1<<32 - 1, 77}, struct{ U uint32 }{x - 5}
		for k := range 3 {
			for range 2 {
				x ^= x << 3
				y += x
				z = z*5 + y
				`+step+`
				x, y, z = x+1, y^x, z-x
			}
			s.I(int(x))
			s.I(int(y ^ uint32(k)))
			s.I(int(z))
		}
		for _, v := range list {
			s.I(int(v))
		}
		s.I(int(o.U))`)
	}
	add("busy_bits_turned", []string{"x", "Xuint32", "by", "70"}, `
		y := x
		for i := range 3 {
			for k := range 2 {
				y = bits.RotateLeft32(y, by-35)
				y ^= bits.RotateLeft32(x+uint32(i), k-by)
				y += bits.RotateLeft32(x, 0) - bits.RotateLeft32(y, 32) ^ bits.RotateLeft32(y, 33) + bits.RotateLeft32(x, -1)
			}
			s.I(int(y))
		}`)

	for i, loop := range together {
		add(fmt.Sprintf("busy_together_%02d", i), []string{"m", "25"}, "for range 1 {\n"+loop+"\n}")
	}

	fns = append(fns, fn{name: "busy_calls", over: []string{"m", "40"}, code: strings.ReplaceAll(functions, "NAME", "busy_"), body: `
		list, seed := []int{3, 1, 4, 1, 5, 9, 2, 6}, &busy_seed{uint32(m) + 1, 5}
		for i := range 3 {
			for j := range 3 {
				s.T(busy_digits(m*i*1234567+j, j*3))
				s.I(busy_cell(m<<(i*13), j<<(m%31)))
				s.I(busy_grow(list, m+i))
				s.B(busy_even(list, m%8))
				s.I(int(seed.next()))
				s.I(int(busy_mixed(seed.a)))
			}
		}
		for _, v := range list {
			s.I(v)
		}`})
}
