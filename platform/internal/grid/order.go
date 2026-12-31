package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Statements with places for numbers, #1 and so on. Behind the last = is what to take notes
// of. The variables are in start.
var statements = strings.Split(strings.TrimSpace(`
x = #1 + #2*#3 = x
x = -#1 ^ #2 = x
x = l[#1] + #2 = x
x = #1 + l[#2] = x
x = l[l[#1]] + #2 = x
x = a[#1] + #2 = x
x = int(t[#1]) + #2 = x
x = p.L[#1] + #2 = x
x = none.X + #1 = x
x = #1 + none.X = x
x = none.L[#1] + #2 = x
x = *none2 + #1 = x
x = *(&l[#1]) + #2 = x
x = m[#1] + #2 = x
x = mm[#1][#2] + #3 = x
x = int(1 << #1) + #2 = x
x = #1 / #2 + #3 = x
x = #1 % #2 = x
x = 1 << (#1 - 3) + #2 = x
x = box.(int) + #1 = x
x = #1 + empty.(int) = x
x = len(l[#1:#2]) + #3 = x
x = add(#1, #2) + #3 = x
x = #1 + add(#2, #3) = x
x = add(add(#1, #2), #3) = x
x = add(l[#1], #2) = x
x = maker(#1)(#2) + #3 = x
x = p.Add(#1).Add(#2).X = x
x = p.Get(#1) + p.Get(#2) = x
x = none.Get(#1) + #2 = x
x = none.Nothing(#1) + #2 = x
x = func(a, b int) int { return a * b }(#1, #2) = x
x = [3]int{#1, #2, #3}[1] = x
x = [3]int{#1, #2, 1}[#3] = x
x = min(#1, #2, #3) = x
x = Line{#1, strconv.Itoa(#2)}.X + #3 = x
x = nofunc(#1) + #2 = x
f = float64(#1) / float64(#2) = f
f = real(complex(float64(#1), f) / complex(f, float64(#2))) = f
f = imag(complex(float64(#1), float64(#2)) * 2i) = f
f = math.Sqrt(float64(#1)) + float64(#2) = f
t = strconv.Itoa(#1) + strconv.Itoa(#2) = t
t = t[#1:#2] + strconv.Itoa(#3) = t
t = string(rune(97+#1)) + t[#2:] = t
t = fmt.Sprint(#1, #2, #3) = t
t = fmt.Sprintf("%d %d|%v", #1, #2, #3) = t
t = fmt.Sprintln(l[#1:], #2) = t
t = strings.Repeat("a", #1) + strings.Repeat("b", #2) = t
b = #1 < #2 = b
b = #1 < #2 && #3 > 0 = b
b = #1 > #2 || #3 > 0 = b
b = !(#1 > 0 && #2 > 1) || l[#3] == 3 = b
b = any(#1) == any(#2) = b
b = any(#1) == box = b
b = box == any(l) && #1 > 0 = b
b = any(l) == any(l) || #1 > 0 = b
b = [2]int{#1, #2} == [2]int{1, #3} = b
b = Line{#1, "a"} == Line{1, strconv.Itoa(#2)} = b
b = strconv.Itoa(#1) < strconv.Itoa(#2) = b
l = append(l, #1, #2) = len(l), l[len(l)-1]
l = append(l[:#1], #2) = len(l), l[len(l)-1]
l = append(l, l[#1:#2]...) = len(l)
l = append([]int{#1}, #2) = l[0], l[1]
l = append(l2(#1), #2, #3) = len(l)
l = l[#1:#2:#3] = len(l)
l = l[#1:][#2:] = len(l)
l = []int{#1, #2, #3} = l[0], l[1], l[2]
l = []int{2: #1, 0: #2} = l[0], l[2]
l = [][]int{{#1}, {#2, #3}}[1] = l[0]
l = make([]int, #1, #2) = len(l), cap(l)
l = make([]int, #1-3) = len(l)
m = map[int]int{#1: #2, #3: 5} = m[1], m[2], m[3]
n = copy(l[#1:], l[#2:]) = n, l[0], l[3]
y := []any{#1, #2, l[#3]} = y[0], y[1], y[2]
y := Liner{Line{#1, "a"}, float64(#2)} = y.X, y.Z
y := &Line{X: #1, Y: strconv.Itoa(#2)} = y.X, y.Y
y := struct{ A, B int; C [2]int }{C: [2]int{#1, #2}, A: #3} = y.A, y.C[0], y.C[1]
x, y := #1, #2 = x, y
x, y := l[#1], #2 = x, y
y := 4; x, y = y, l[#1]+x = x, y
var y, w = #1, #2 = y, w
var y, w int = #1, l[#2] = y, w
x, n = two(#1, #2) = x, n
x, b = m[#1] = x, b
x, b = box.(int); _ = #1 = x, b
x, err := strconv.Atoi(strconv.Itoa(#1) + strconv.Itoa(#2)) = x, err == nil
l[#1] = #2 = l[0], l[1], l[2]
l[#1] += #2 = l[0], l[1], l[2]
l[#1] /= #2 = l[0], l[1], l[2]
l[#1] <<= #2 - 3 = l[0], l[1], l[2]
l[#1]++ = l[0], l[1], l[2]
l[l[#1]] = #2 = l[0], l[1], l[2]
l[l[#1]] += l[#2] = l[0], l[1], l[2]
l[#1], l[#2] = #3, #4 = l[0], l[1], l[2], l[3]
l[#1], l[#2] = l[#2], l[#1] = l[0], l[1], l[2], l[3]
l[#1], l[#2], l[#3] = l[#3], l[#1], l[#2] = l[0], l[1], l[2], l[3]
l[#1], x = #2, #3 = l[0], l[1], x
l[#1], x = x, l[#2] = l[0], l[1], x
l[#1], x = #2, #3/none.X = l[0], x
x, l[#1] = #2, x = l[0], l[1], x
x, l[x] = #1, #2 = l[0], l[1], x
l[#1], x = #2, 7/z = l[0], x
l[#1], _ = #2, #3 = l[0], l[1]
_, l[#1] = #2, #3 = l[0], l[1]
l[l[#1]], l[l[#2]] = #3, 1 = l[0], l[1], l[2]
l[#1], m[#2] = #3, #4 = l[0], l[1], m[1]
m[#1], l[#2] = #3, #4 = l[0], l[1], m[1]
l, l[#1] = nil, #2 = len(l), k[0], k[1]
l[#1], n = two(#2, #3) = l[0], l[1], n
l[#1], b = m[#2] = l[0], l[1], b
l[#1], b = box.(int) = l[0], l[1], b
l[#1] = box.(int) + #2 = l[0], l[1]
l[#1] = empty.(int) = l[0], l[1]
a[#1] = #2 = a[0], a[1], a[2]
a[#1], a[#2] = a[#2], #3 = a[0], a[1], a[2]
a[#1], x = 1, l[#2] = a[0], a[1], x
a[#1] += #2 = a[0], a[1], a[2]
ll[#1][#2] = #3 = l[0], l[1], l[2]
ll[#1][#2] += #3 = l[0], l[1], l[2]
ll[#1], l = l[#2:], ll[#3] = len(ll[0]), len(l)
rows[#1].X = #2 = rows[0].X, rows[1].X
rows[#1].X, rows[#2].X = #3, #4 = rows[0].X, rows[1].X
rows[#1], rows[#2] = rows[#2], rows[#1] = rows[0].X, rows[1].X
rows[#1] = Line{#2, "x"} = rows[0].X, rows[1].X
rows[#1], x = Line{#2, "x"}, #3 = rows[0].X, rows[1].X, x
grid[#1][#2] = #3 = grid[0][1], grid[1][0]
grid[#1], grid[#2] = grid[#2], grid[#1] = grid[0][1], grid[1][0]
grid[#1], x = [2]int{#2, 1}, #3 = grid[0][1], grid[1][0], x
p.L[#1] = #2 = l[0], l[1]
p.X, p.L[#1] = #2, p.X = p.X, l[0], l[1]
p.X, p = #1, nil = p == nil
p, p.X = nil, #1 = p == nil
p, p.X, x = none, #1, p.L[#2] = x
none.X = #1 = 0
none.L[#1] = #2 = 0
none.X, x = #1, #2 = x
x, none.X = #1, #2 = x
*none2 = #1 = 0
*none2 += #1 = 0
*at(l, #1) = #2 = l[0], l[1]
*at(l, #1) += #2 = l[0], l[1]
*at(l, #1), *at(l, #2) = #3, 5 = l[0], l[1]
m[#1] = #2 = m[1], m[2]
m[#1] += #2 = m[1], m[2]
m[#1]++ = m[1], m[2]
m[#1], m[#2] = #3, m[#1] = m[1], m[2]
nomap[#1] = #2 = 0
nomap[#1] += #2 = 0
nomap[#1], x = #2, #3 = x
nomap[#1]++ = 0
mm[#1][#2] = #3 = len(mm[1])
ms[strconv.Itoa(#1)] = #2 = ms["1"]
y := func() (int, int) { return #1, #2 }; x, n = y() = x, n
y := func() (a, b int) { a = 5; return b + #1, a + #2 }; x, n = y() = x, n
y := func() (int, any) { return l[#1], #2 }; x, c = y() = x, c
if #1 > #2 { x = 5 } else if #3 > 0 { x = 6 } = x
if y := #1; y > #2 { x = 5 } = x
switch #1 { case #2: x = 5; case #3, l[1]: x = 6; default: x = 7 } = x
switch { case #1 > 2: x = 5; case #2 > 1, #3 > 0: x = 6 } = x
for i := #1; i < 3+#2; i++ { x += i } = x
for i := 0; i < #1; i += 1 + #2 { x += i } = x
for i := range l[#1:#2] { x += i } = x
for i, y := range []int{#1, #2} { x += i * y } = x
for i, y := range [2]int{#1, #2} { x += i * y } = x
for i := range #1 + #2 { x += i } = x
for l[#1], l[#2] = range []int{3, 4} { x++ } = x, l[0], l[1], l[2]
for i := range m[#1] { x += i + #2 } = x
delete(m, #1+#2) = len(m)
l = slices.Insert(l, #1, #2, #3) = len(l), l[0]
l = slices.Delete(l, #1, #2) = len(l)
x = slices.Index(l[#1:], #2) = x
x = cmp.Compare(#1, #2) = x
x = sum(#1, #2, #3) = x
x = sum(l[#1:#2]...) = x
panic(fmt.Sprint(#1, #2)) = 0
panic(strconv.Itoa(#1 + #2)) = 0
go1(func() { x = #1 + #2 }) = x
y := maker(#1); x = y(#2) = x
y := p.Get; x = y(#1) + #2 = x
y := none.Get; x = y(#1) = x
c = #1 + #2 = c
c = Num(#1) = c
c = l[#1:#2] = len(c.([]int))
c, x = #1, #2 = c, x
y := [2]any{#1, box.(int) + #2} = y[0], y[1]
x = shape.Letters(#1) + #2 = x
x = noshape.Letters(#1) + #2 = x
x = #1 + noshape.Letters(add(#2, #3)) = x
x = len(*nowhere(#1)) + #2 = x
x = cap(*nowhere(#1)) = x
x = len(nowhere(#1)) + #2 = x
x = nowhere(#1)[#2] = x
x = four(#1)[#2] = x
x = cap(l[#1:#2]) = x
x = int(t[#1]) + int(t[#2:][0]) = x
x = int(Num(#1)) / int(Num(#2)) = x
x = x + add(#1, 1)*x = x
x = Line{#1, "z"}.Far(#2) = x
x = rows[#1].Far(#2) = x
x = (&rows[#1]).Far(#2) = x
x = both(two(#1, #2)) = x
x = Greater(#1, #2) + Greater(l[#1], #2) = x
x = none.A[#1] + #2 = x
x = p.A[#1] + none.X = x
x = p.In.Y[#1] + #2 = x
x = none.In.Y[#1] + #2 = x
x = p.Y[#1] + none.Y[#2] = x
x = [2]int(l[:#1])[#2] = x
x = int(lists[#1][#2]) + #3 = x
x = ms[string(bs[#1:#2])] = x
x = copy(bs, t[#1:]) = x, string(bs)
x = func() int { return #1 }() + #2 = x
x = func() int { defer s.I(900); return #1 }() + #2 = x
x = max(l[#1], add(#2, 1)) - min(#3, 2) = x
x = -l[#1] - -add(#2, 1) = x
x = *new(int) + #1 = x
x = *new(#1) + #2 = x
x = int(f) + #1/int(f) = x
x = len(t[#1:]) + len([]byte(t[#2:])) = x
x = len([]rune(t[#1:])) + #2 = x
x = len(map[int]int{#1: #2, 5: 5}) = x
x = len(p.L[#1:]) + none.X = x
x = shape.(Alphabet).N + #1 = x
x = noshape.(Alphabet).N + #1 = x
x = c.(Spelled).Letters(#1) = x
f = math.Max(float64(#1), float64(#2)) = f
f = float64(#1)*f + float64(add(#2, 1)) = f
t += t[#1:#2] = t
t += strconv.Itoa(#1) + t[#2:] = t
t = t[:#1] + "-" + t[#2:] + string(rune(65+#3)) = t
t = strings.Join([]string{strconv.Itoa(#1), t[#2:]}, "+") = t
t = string(bs[#1:#2]) + t = t
bump := func(k int) int { x += k; return x }; t = strconv.Itoa(x) + strconv.Itoa(bump(#1)) = t, x
t = fmt.Sprint(Line{#1, "a"}, []int{#2, #3}) = t
t = fmt.Sprintln(*(&rows[#1]), #2) = t
t = fmt.Sprintln(*none, #1) = t
t = fmt.Sprintln(p.L, none.L, #1) = t
t = fmt.Sprintf("%d%d", p.X, none.X+#1) = t
t = fmt.Sprintf(t[#1:], #2) = t
b = nothing(#1) == nothing(#2) = b
b = [0]int{} == none.Z && #1 > 0 = b
b = four(#1) == four(#2) = b
b = p.A == [2]int{#1, #2} = b
b = none.A == [2]int{#1, #2} = b
b = [2]int{#1, #2} == none.A = b
b = rows[#1] == rows[#2] = b
b = rows[#1] == Line{#2, "b"} = b
b = l[#1] == 3 && l[#2] == 2 = b
b = l[#1] == 3 && add(#2, 1) > 1 || #3 > 1 = b
bump := func(k int) int { x += k; return x }; b = x == 0 && n == 0 && bump(#1) > l[#2] = b, x
b = any(Line{#1, "a"}) == any(Line{#2, "b"}) = b
b = any(p) == any(none) || any(#1) == nil = b
b = shape == Spelled(Alphabet{#1}) = b
b = shape == noshape || #1 > 0 = b
b = any(#1) == any(l) = b
b = any(l) == any(#1) = b
b = struct{ A any }{l} == struct{ A any }{#1} = b
b = [1]any{#1} == [1]any{l} = b
b = [2]any{#1, l} == [2]any{2, l} = b
b = string(bs[#1:]) == t[#2:] = b
b = t[#1:] == "bcde" = b
b = t[#1:#2] == "" = b
b = t[#1:] < t[#2:] = b
b = t[#1:] == strconv.Itoa(#2) = b
b = none == nil || none.X == #1 = b
b = none != nil && none.X == #1 || #2 > 0 = b
b = float64(#1) < f/float64(#2) = b
b, _ = true, *none2 == 1 = b
b, _ = true, #1 > 0 = b
_, b = #1 > 0, true = b
_ = make(map[int]int, #1) = 0
_ = l[#1] = 0
_ = none.A = 0
_ = rows[#1] = 0
_ = [2]int(l[#1:]) = 0
_, _ = #1, l[#2] = 0
_, x = m[#1], #2 = x
n = len(make([]struct{}, #1)) = n
l = append(p.L, #1) = len(l)
l = append(none.L, #1) = len(l)
l = append(none.L, #1, #2) = len(l)
l = append(l[:1], l[#1:]...) = len(l)
n = len(append(lists[#1], Num(#2))) = n
l = append([]int(nil), l[#1:#2]...) = len(l)
l = append(l, add(#1, 1), l[#2]) = len(l)
l = slices.Concat(l[#1:], l[:#2], []int{#3}) = len(l), l[0]
l = p.L[#1:#2] = len(l)
l = none.L[#1:] = len(l)
l = four2(#1)[:#2] = len(l)
bs = append(bs, t[#1:]...) = string(bs)
bs = append(bs[:#1], bs[#2:]...) = string(bs)
bs = []byte(t[#1:#2]) = string(bs)
bs = append([]byte(t[#1:]), byte(64+#2)) = string(bs)
q = Line{#1, strconv.Itoa(#2)} = q.X, q.Y
q = Line{Y: q.Y + strconv.Itoa(#1), X: #2} = q.X, q.Y
q = rows[#1] = q.X, q.Y
q, x = rows[#1], #2 = q.X, q.Y, x
q, rows[#1] = rows[#2], q = q.X, rows[0].X, rows[1].X
a = [4]int{#1, #2, 5} = a[0], a[1], a[2], a[3]
a = [4]int(l[#1:]) = a[0]
a = four(#1) = a[0]
a, x = four(#1), a[#2] = a[0], x
a, a[#1] = [4]int{#2}, 7 = a[0], a[1]
a[#1], a = #2, [4]int{8, 8, 8, #3} = a[0], a[1]
p = &Order{X: #1, L: l[#2:]} = p.X, len(p.L)
p = &Order{In: &In{[]int{#1}}, L: l[#2:]} = p.Y[0], len(p.L)
*p = Order{X: #1, L: l[#2:]} = p.X, len(p.L)
*p, x = Order{X: #1}, #2 = p.X, x
*none = Order{X: #1} = 0
*none, x = Order{X: #1}, #2 = 0
p.X, p.L = #1, l[#2:] = p.X, len(p.L)
p.X += add(#1, #2) = p.X
p.L[p.X] += add(#1, #2) = l[2]
p.A = [2]int(l[:#1]) = p.A[0]
p.A = [2]int{#1, #2} = p.A[0], p.A[1]
p.A[#1] = #2 = p.A[0], p.A[1]
p.A[#1] += #2 = p.A[0], p.A[1]
p.A[#1], p.A[#2] = p.A[#2], p.A[#1] = p.A[0], p.A[1]
p.A, x = [2]int{#1, #2}, #3 = p.A[0], p.A[1], x
p.In.Y[#1] = #2 = p.Y[0], p.Y[1]
p.Y[#1], x = #2, p.Y[#3] = p.Y[0], p.Y[1], x
none.A = [2]int(l[:#1]) = 0
none.A = [2]int{#1, #2} = 0
none.A[#1] = #2 = 0
none.Y = l[#1:] = 0
none.Y[#1] = #2 = 0
none.L = append(none.L, #1) = 0
none.X += #1 = 0
none.X++ = 0
none.A[#1]++ = 0
rows[#1].X += #2 = rows[0].X, rows[1].X
rows[#1].Y += strconv.Itoa(#2) = rows[0].Y, rows[1].Y
rows[#1].X, x = #2, #3 = rows[0].X, rows[1].X, x
rows = append(rows, Line{#1, "d"}, rows[#2]) = len(rows), rows[3].X
grid[#1][#2] += #3 = grid[0][1], grid[1][0]
grid[#1][#2], x = #3, 7/z = grid[0][1], grid[1][0], x
mm[#1][#2] += #3 = len(mm[1])
mm[#1] = map[int]int{#2: #3} = len(mm[1])
m[#1] /= #2 = m[1], m[2]
m[#1] %= #2 = m[1], m[2]
m[#1] <<= #2 - 3 = m[1], m[2], len(m)
m[l[#1]] = add(#2, #3) = len(m)
m, m[#1] = nil, #2 = len(m)
nomap[#1] <<= #2 = 0
nomap[#1] /= #2 = 0
nomap[#1], _ = #2, #3 = 0
nomap[#1], n = two(#2, #3) = n
ms[t[#1:]] += #2 = len(ms)
ms[string(bs[#1:])] = #2 = len(ms)
x = m[#1] + m[#2] = x
x = l[#1] + m[#2] = x
x = m[#1] * l[#2] + m[#3] = x
x = m[#1] + m[m[#2]+l[#3]] = x
x = mm[#1][#2] + mm[#2][#1] = x
x = add(m[#1], l[#2]) = x
x = add(m[#1], m[#2]) + m[#3] = x
x = m[#1] + len(string(rune(97+l[#2])) + t) = x
x, n = m[#1], m[#2] = x, n
x, n = m[#1] + l[#2], m[#3] = x, n
b = m[#1] > m[#2] = b
b = m[#1] > 0 == (any(l[#2]) == box) = b
b = m[#1] > 0 == (string(rune(97+l[#2])) < t) = b
t = string(rune(97+#1)) + string(rune(97+#2)) = t
t = string(rune(97+m[#1])) + string(rune(97+m[#2])) = t
q = Line{m[#1], string(rune(97+#2))} = q.X
l[m[#1]] = m[#2] = l[0], l[1], l[2]
m[m[#1]] = m[#2] = len(m), m[1], m[2]
m[m[#1]] += m[#2] = len(m), m[1], m[2]
if x = m[#1]; m[#2] > 0 { x++ } = x
c = []any{m[#1], l[#2], m[#3]} = c
println2(m[#1], m[#2]) = 0
lists[#1] = append(lists[#1], Num(#2), Num(#3)) = len(lists[1])
lists[#1] = append(lists[#2], Num(#3)) = len(lists[1])
lists[#1][#2] = Num(#3) = lists[1][0]
lists[#1], lists[#2] = lists[#2], lists[#1] = len(lists[1]), len(lists[2])
l[x], x = #1, #2 = l[0], x
x, p.X, l[0] = p.X, #1, x = x, p.X, l[0]
x, l[#1], n = #2, 5, #3 = x, l[0], n
l[add(#1, 0)], l[#2] = two(#3, 4) = l[0], l[1], l[2]
l[#1], l[#2] = two(#3, 4) = l[0], l[1], l[2]
x, l[#1] = two(#2, 4) = x, l[0], l[1]
p.X, l[#1] = two(#2, 4) = p.X, l[0], l[1]
none.X, l[#1] = two(#2, 4) = 0
x, none.X = two(#1, 4) = x
l[#1], b = c.(int) = l[0], l[1], b
q.X, b = m[#1] = q.X, b
rows[#1].X, b = m[#2] = rows[0].X, rows[1].X, b
c = Line{#1, "c"} = c.(Line).X
c = [1]int{#1} = c.([1]int)[0]
c = []int{#1, #2} = len(c.([]int))
c = p.L[#1] = c
c = &l[#1] = c == any(&l[0])
c = none.X + #1 = c
c = *none = 0
c = none.A = 0
c, l[#1] = l[#2], 5 = c, l[0], l[1]
delete(nomap, #1) = 0
delete(m, l[#1]) = len(m)
delete(p.M, #1) = len(p.M)
delete(none.M, #1) = 0
delete(lists, add(#1, l[#2])) = len(lists)
clear(l[#1:#2]) = l[0], l[1], l[2]
clear(none.L[#1:]) = 0
println2(#1, #2) = 0
s.All(#1, l[#2], none.X) = 0
s.All(Line{#1, "a"}, #2) = 0
bump := func(k int) int { p.X += k; return x }; s.All(p.A, bump(#1), x) = p.X
two(l[#1], add(#2, 1)) = 0
p.Add(#1).Get(add(#2, 1)) = p.X
none.Add(#1) = 0
none.In.Set(#1) = 0
p.In.Set(#1) = p.Y[0]
none.Set(#1) = 0
p.Set(l[#1]) = p.Y[0]
y := map[int]int{#1: #2} = len(y)
y := map[int]Line{#1: {#2, "a"}, 4: {l[#3], "b"}} = len(y)
y := []func(int) int{maker(#1), maker(#2)}; x = y[1](#3) = x
y := [...]int{5: #1, 2: #2}; x = y[5] - y[2] = x
y := [2][2]int{{#1, #2}, {#3}}; x = y[0][1] = x
y := []*Line{{#1, "a"}, {X: l[#2]}}; x = y[1].X = x
y := []Line{{#1, "a"}, rows[#2]}; x = y[1].X = x
y := rows[#1].Far; x = y(#2) = x
y := Line.Far; x = y(rows[#1], #2) = x
y := (*Order).Get; x = y(p, #1) + y(none, #2) = x
y := Spelled.Letters; x = y(shape, #1) + y(noshape, #2) = x
y := noshape.Letters; x = y(#1) = x
y := p.In.Get; x = y(#1) + none.In.Get(#2) = x
y, w := *p, #1 = y.X, w
y, w := *none, #1 = y.X, w
y, w := two(#1, add(#2, 1)) = y, w
y, w := lists[#1] = len(y), w
y, w := any(#1).(string); _ = #2 = y, w
y, w := l[#1], any(empty).(int) = y, w
y := *p; y.X, x = #1, l[#2] = y.X, x
if x = add(#1, 1); x > l[#2] { n = 1 } else if n = #3; n > 1 { n = 2 } = x, n
if #1 > 0 {} = 0
if l[#1] > add(#2, 1) { x = 5 } = x
if l[#1] > 5 { x = 5 } else if l[#2] > add(#3, 1) { x = 6 } = x
switch #1 {} = 0
switch l[#1] { case add(#2, 1): x = 5; case #3: x = 6 } = x
switch { case l[#1] > add(#2, 1): x = 5; default: x = 6 } = x
switch y := any(#1).(type) { case int: x = y } = x
switch any(l[#1]).(type) {} = 0
switch any(#1) { case l[#2], any(l): x = 5; case box: x = 6 } = x
switch rows[#1] { case Line{#2, "b"}: x = 5; case rows[#3]: x = 6 } = x
switch t[#1:] { case strconv.Itoa(#2): x = 5; case "bcde", t[#3:]: x = 6 } = x
for range #1 {} = 0
for range l[#1:#2] {} = 0
for i := range nowhere(#1) { x += i } = x
for i, y := range nowhere(#1) { x += i + y } = x
for i, y := range four(#1) { x += i*y + #2 } = x
for i := range none.L[#1:] { x += i } = x
for i, y := range t[#1:] { x += i*int(y) + #2 } = x
for l[#1] = range 2 { x += #2 } = x, l[0], l[1]
for x, l[x+#1] = range []int{8, 9} { n += #2 } = x, n, l[0], l[1], l[2]
for x, l[x] = range Numbered(#1) { n++ } = x, n, l[0], l[1], l[2]
for i := range Counted(#1) { if i == #2 { break } } = x
for l[#1] < add(#2, 1) { l[#1] += 3 } = l[0], l[1], l[2]
for i, y := 0, #1; i < y+l[#2]; i, y = i+1, y-1 { x++ } = x
for i, y := l[#1], add(#2, 0); i < 3; i, y = i+y+1, l[#3] { x += y } = x
for i := 0; l[i] > 0; l[i], i = l[#1]-1, i+add(#2, 0) { x++; if x > 9 { break } } = x
func() { defer add(#1, #2) }() = 0
func() { defer add(l[#1], add(#2, 1)) }() = 0
func() { defer maker(#1)(#2) }() = 0
func() { defer shape.Letters(#1) }() = 0
func() { defer shape.Letters(add(#1, 1) + l[#2]) }() = 0
func() { defer noshape.Letters(#1) }() = 0
func() { defer p.Add(#1) }() = p.X
func() { defer none.Add(#1) }() = 0
func() { defer none.Nothing(#1) }() = 0
func() { defer rows[#1].Far(#2) }() = 0
func() { defer none.In.Set(#1) }() = 0
func() { defer nofunc(#1) }() = 0
func() { defer fmt.Sprintln(#1, l[#2]) }() = 0
func() { defer fmt.Sprintln(l[#1], add(#2, 1), *none) }() = 0
func() { defer s.All(Line{#1, "a"}, []int{#2, #3}) }() = 0
func() { defer s.All(rows[#1], q, add(#2, 1)); q.X = 9; rows[1].X = 9 }() = 0
func() { defer delete(m, #1) }() = len(m)
func() { defer delete(none.M, add(#1, 1)) }() = 0
func() { defer copy(l[#1:], l[#2:]) }() = l[0], l[1]
func() { defer panic(#1) }() = 0
func() { defer clear(l[#1:]) }() = l[0]
func() { defer sum(#1, #2) }() = 0
func() { defer sum(l[#1:#2]...) }() = 0
func() { defer func(x, y int) { s.I(x - y) }(#1, #2) }() = 0
func() { defer both(two(#1, l[#2])) }() = 0
y := func() (a, b int) { defer func() { recover(); s.All(a, b) }(); return #1, #2 }; x, n = y() = x, n
y := func() (a, b int) { defer func() { recover() }(); a = 7; return a + #1, #2 }; x, n = y() = x, n
y := func() (a, b int) { defer func() { recover() }(); a, b = #1, #2; a, b = b, a+#1; return }; x, n = y() = x, n
y := func() (int, int) { defer func() { recover() }(); return #1, #2 }; x, n = y() = x, n
y := func() (int, int) { defer func() { recover() }(); return two(#1, l[#2]) }; x, n = y() = x, n
y := func() (int, any) { defer func() { recover() }(); return l[#1], [1]int{#2} }; x, c = y() = x, c != nil
y := func() (a, b int) { a = 7; return a + #1, b + l[#2] }; x, n = y() = x, n
y := func() (a, b int) { a = 7; return l[#1], a / #2 }; x, n = y() = x, n
y := func() (a, b int) { a = 7; return #1, a }; x, n = y() = x, n
y := func() (a, b int) { p := &a; *p = 7; return #1, *p + l[#2] }; x, n = y() = x, n
y := func() (a int, b any) { return #1, a + #2 }; x, c = y() = x, c
y := func() (a, b, c int) { defer func() { recover() }(); return b, l[#1], add(#2, 1) }; x, n, _ = y() = x, n
y := func() (r Line) { defer func() { recover() }(); return Line{#1, strconv.Itoa(#2)} }; q = y() = q.X, q.Y
y := func() Line { defer func() { recover() }(); return Line{#1, strconv.Itoa(#2)} }; q = y() = q.X, q.Y
y := func() (r Line, err error) { defer func() { if r := recover(); r != nil { err = fmt.Errorf("%v", r) } }(); return Line{#1, strconv.Itoa(#2)}, nil }; w, err := y() = w.X, w.Y, fmt.Sprint(err)
y := func() (Line, error) { defer func() { recover() }(); return Line{#1, strconv.Itoa(#2)}, nil }; w, err := y() = w.X, w.Y, fmt.Sprint(err)
y := func() (r Line) { defer func() { recover() }(); r = Line{#1, strconv.Itoa(#2)}; return }; q = y() = q.X, q.Y
y := func() (r Line) { defer func() { recover() }(); r = Line{#1, "b"}; return Line{r.X + 1, strconv.Itoa(#2)} }; q = y() = q.X, q.Y
y := func() (r Line) { defer func() { recover() }(); r = Line{4, "b"}; r = Line{Y: strconv.Itoa(#1), X: #2}; return r }; q = y() = q.X, q.Y
y := func() (r Line) { defer func() { recover() }(); r = Line{4, "b"}; return rows[#1] }; q = y() = q.X, q.Y
y := func() (r [2]int) { defer func() { recover() }(); return [2]int{#1, #2} }; w := y() = w[0], w[1]
y := func() (r [3]int) { defer func() { recover() }(); r[0], r[1] = 7, 8; return [3]int{1: #1, 2: #2} }; w := y() = w[0], w[1], w[2]
y := func() (r []int) { defer func() { recover() }(); r = l; return []int{#1, #2} }; w := y() = len(w)
y := func() (r *Line) { defer func() { recover() }(); return &Line{#1, strconv.Itoa(#2)} }; w := y() = w == nil
y := func() (r struct{ A, B Line }) { defer func() { recover() }(); r.A.X = #1; r.B = Line{#2, "d"}; return struct{ A, B Line }{r.B, Line{l[#1], "e"}} }; w := y() = w.A.X, w.B.X, w.B.Y
y := func() (bad bool, k int) { defer func() { recover() }(); bad, k = true, #1; bad = false; return }; b, x = y() = b, x
y := func() (bad bool) { defer func() { recover() }(); bad, _ = true, l[#1]; return false }; b = y() = b
y := func() (bad bool, k int) { defer func() { recover() }(); k, bad = m[#1]; k, bad = l[#2], false; return }; b, x = y() = b, x
y := func() (a, b int) { defer func() { recover() }(); a, b = two(#1, #2); a, l[#1] = 5, 6; return }; x, n = y() = x, n
y := func() (a int) { defer func() { recover() }(); for a = range l { x += l[a+#1] }; return }; n = y() = x, n
y := func() (a int) { defer func() { recover() }(); for a, l[#1] = range l { x++ }; return }; n = y() = x, n
y := func() (a int) { defer func() { recover() }(); a += #1; a += l[#2]; return a * 2 }; n = y() = n
y := func() (a, b int) { for range Counted(3) { return #1, l[#2] }; return }; x, n = y() = x, n
y := func() (int, int) { for range Counted(3) { return #1, l[#2] }; return 0, 0 }; x, n = y() = x, n
m[#1+5], x = #2, #3 = len(m), m[6], x
m[#1+5], m[#2] = m[#2], #3 = len(m), m[1], m[6]
m[#1+5], l[#2] = l[#2], #3 = len(m), m[6], l[2]
m[#1+5], _ = v[#2], l[#3] = len(m), m[6]
nomap[#1], l[#2] = 5, 6 = l[2]
nomap[#1], nomap[#2] = 5, 6 = 0
lists[#1+5], x = l2n(#2), #3 = len(lists), len(lists[6])
m[#1+5] <<= #2-3 = len(m), m[6]
m[#1] <<= #2-3 = m[1]
m[#1] >>= #2 = m[1]
none.A[#1] += #2 = 0
none.A[#1], x = #2, #3 = x
p.A[#1] += #2 = p.A[1]
p.A[#1]++ = p.A[1]
p.A[#1], p.A[#2] = #3, 5 = p.A[0], p.A[1]
p.A[#1], p.A = #2, [2]int{#3, 5} = p.A[0], p.A[1]
grid[#1][#2]++ = grid[1][1]
grid[#1][#2], grid[#2][#1] = #3, 5 = grid[1][1], grid[2][1]
ll[#1][#2] += ll[#2][#1] = ll[1][2]
rows[#1].X, rows[#2].X = rows[#2].X, #3 = rows[1].X, rows[2].X
lists[-#1] = append(lists[-#1], Num(#2)) = len(lists)
lists[#1+#2] = append(lists[#1+#2], Num(#3)) = len(lists)
lists[int(int64(#1))] = append(lists[#1], Num(#2)) = len(lists[1])
lists[int(int8(#1))] = append(lists[int(int8(#1))], Num(#2)) = len(lists[1])
lists[p.X] = append(lists[p.X], Num(#1), Num(#2)) = len(lists[2])
lists[l[#1]] = append(lists[l[#1]], Num(l[#2])) = len(lists[2])
lists[#1] = append(lists[#1], lists[#2]...) = len(lists[1])
y := struct{ A Line; B [2]int }{Line{#1, "a"}, [2]int{l[#2], #3}} = y.A.X, y.B[0], y.B[1]
y := func() (Line, error) { defer func() { recover() }(); return Line{4, "b" + rows[#1].Y}, nil }; w, err := y() = w.X, w.Y, fmt.Sprint(err)
y := func() (r struct{ A, B Line; C [2]int }, err error) { defer func() { recover() }(); return struct{ A, B Line; C [2]int }{Line{#1, "a"}, Line{Y: "b", X: #2}, [2]int{5, l[#3]}}, nil }; w, err := y() = w.A.X, w.A.Y, w.B.X, w.B.Y, w.C[0], w.C[1], fmt.Sprint(err)
y := func() [6]int { defer func() { recover() }(); return [6]int{1, 2, l[#1], 4, l[#2], 6} }; w := y() = w[0], w[1], w[2], w[3], w[4], w[5]
y := func() [3][2]int { defer func() { recover() }(); return [3][2]int{2: {l[#1], 7}, 0: {8, l[#2]}} }; w := y() = w[0][0], w[0][1], w[2][0], w[2][1]
y := func() (r Line) { defer func() { recover(); r.X++ }(); return Line{7, "b" + rows[#1].Y} }; q = y() = q.X, q.Y
y := func() (r Line) { defer func() { recover() }(); r = Line{7, "b"}; return Line{r.X + 1, "c" + rows[#1].Y} }; q = y() = q.X, q.Y
y := func() (r Line, k int) { defer func() { recover() }(); r, k = Line{7, "b" + rows[#1].Y}, l[#2]; return }; q, x = y() = q.X, q.Y, x
y := func() (k int, r Line) { defer func() { recover() }(); k, r = l[#2], Line{7, "b" + rows[#1].Y}; return }; x, q = y() = q.X, q.Y, x
y := func() (r Line, k int) { defer func() { recover() }(); k = 3; return Line{7, "b" + rows[#1].Y}, k + l[#2] }; q, x = y() = q.X, q.Y, x
y := func() (r Line, k int) { defer func() { recover() }(); r.X = 3; return Line{7, "b" + rows[#1].Y}, r.X }; q, x = y() = q.X, q.Y, x
y := func() (k int, r Line) { defer func() { recover() }(); k = 3; return k, Line{7, "b" + rows[#1].Y} }; x, q = y() = q.X, q.Y, x
y := func() (r Liner) { defer func() { recover() }(); return Liner{Line{X: #1, Y: "a"}, float64(l[#2])} }; w := y() = w.X, w.Y, w.Z
y := func() (r Line) { defer add(1, 2); defer func() { recover() }(); for i := range l { if i == #1 { return Line{i, rows[#2].Y} } }; return }; q = y() = q.X, q.Y
y := func() (r Line) { defer func() { recover() }(); for i := range Counted(4) { if i == #1 { return Line{i, rows[#2].Y} } }; return }; q = y() = q.X, q.Y
x = fs[#1](#2) = x
x = fs[#1+1](#2) = x
x = fs[l[#1]](l[#2]) + #3 = x
x = fs[len(l)-#1](#2) = x
x = fs[*new(int)+#1](#2) = x
x = fs[int(int8(#1))](l[#2]) = x
x = fs[#1:][l[#2]](#3) = x
x = aim(#1)(#2) = x
x = (*aims(#1))(#2) = x
x = anything(#1).(func(int) int)(#2) = x
x = empty.(func(int) int)(#1) = x
x = holds(#1).F(#2) = x
x = holds(#1).S.Letters(#2) = x
x = nocalled.F(#1) + nocalled.S.Letters(#2) = x
x = shapes[#1].Letters(#2) = x
x = shapes[#1+1].Letters(#2) = x
x = shapes[l[#1]].Letters(l[#2]) = x
x = anything(#1).(Spelled).Letters(#2) = x
x = orders[#1].Get(#2) = x
x = orders[#1+1].Get(#2) = x
x = orders[#1+1].Nothing(#2) = x
x = orders[#1].In.Get(#2) = x
x = rows[#1].Far(#2) = x
x = Line{l[#1], "a"}.Far(#2) = x
x = Alphabet{#1}.Letters(l[#2]) = x
x = fs[#1](fs[#2](#3)) = x
x, n = #1, fs[#2](#3) = x, n
two(fs[#1](#2), #3) = 0
func() { defer fs[#1](#2) }() = 0
func() { defer fs[#1+1](#2) }() = 0
func() { defer aim(#1)(l[#2]) }() = 0
func() { defer shapes[#1].Letters(#2) }() = 0
func() { defer shapes[#1+1].Letters(l[#2]) }() = 0
func() { defer orders[#1].Get(#2) }() = 0
func() { defer orders[#1+1].Get(#2) }() = 0
func() { defer rows[#1].Far(#2) }() = 0
y := func() (r struct{ A, _, B int }) { defer func() { recover() }(); return struct{ A, _, B int }{#1, 3, l[#2]} }; w := y() = w.A, w.B
type Gap struct { A int; _ Line; B int; _ string; C int }; y := func() (r Gap) { defer func() { recover() }(); return Gap{#1, Line{4, "a"}, l[#2], "", 5} }; w := y() = w.A, w.B, w.C
x = min(two(#1, #2)) + l[#3] = x
x = l[#1] + max(two(#2, #3)) = x
x, l[#1] = max(two(#2, #3)), 7 = x
m[#1] = min(two(#2, l[#3])) = len(m)
m[#1] += min(two(#2, l[#3])) = len(m)
*at(l, #1) = max(two(#2, 3)) = l[0]
k = append(room(#1)) = len(k), k[1], k[2]
k, x = append(room(#1)), l[#2] = len(k), x
ll[#1] = append(room(#2)) = len(ll[0]), len(ll[1])
x = len(append(room(#1))) + #2 = x
y := append(mixed(#1)) = len(y), y[1], y[2]
y := []any{append(mixed(#1)), #2, l[#3]} = len(y)
x = copy(pour(#1)) + l[#2] = x
x = l[#1] + copy(pour(#2)) = x
x = l[copy(pour(#1))] + #2 = x
copy(pour(#1)) = l[0], l[1]
delete(dropped(#1)) = len(m)
delete(dropped(l[#1])) = len(m)
f = real(complex(floats(#1))) + float64(l[#2]) = f
y := complex(floats(#1)) * complex(float64(#2), 1) = real(y), imag(y)
func() { defer delete(dropped(#1)); m[2] = l[#2] }() = len(m)
func() { defer copy(pour(#1)); l[#2]++ }() = l[0], l[1]
println2(append(mixed(#1))...) = 0
println2(min(two(#1, 2)), l[#2], max(two(#3, 1))) = 0
`), "\n")

// What stands in the places of the statements: a number, one that isn't there, a call that
// takes a note, a call and then a number that isn't there, and other ways to fail. Go does
// some of them before all others.
var stands = []string{"v[%d]", "v[9%d]", "s.Call(%d)", "v[90+s.Call(%d)]", "%d/z", "none.X", "empty.(int)", "int(1)<<(z-%d)"}

// Whether Go compares such values part by part or with a function depends on the words of
// memory that it has to read. The limit is between four and five of them.
var compared = []string{
	"struct{ a, b, c, d int }", "struct{ a, b, c, d int; e bool }",
	"struct{ a int32; b int64; c int32; d int64 }", "struct{ a int32; b int64; c int32; d int64; e int8 }",
	"struct{ a, b string }", "struct{ a, b string; c bool }", "struct{ a, b any }", "struct{ a, b any; c bool }",
	"struct{ a float64; b, c, d, e int8 }", "struct{ a, b, c, d float64 }", "struct{ a, b, c, d, e float32 }",
	"struct{ _ int; a [4]int }", "struct{ a [4]int; _ int; b bool }", "struct{ a [5]int }",
	"struct{ a [3]float64; s string }", "struct{ in struct{ a int; b bool }; c, d int }", "struct{ in struct{ a int; b bool }; c, d int; e bool }",
	"struct{ a int; b struct{ c int8; d int16 }; e, f int }", "struct{ a [2]string }", "struct{ a [2]string; b *int }", "struct{ a [1]any; b [3]bool; c [2]*int }",
	"complex128", "[2]complex64", "[3]complex128", "struct{ a complex64; b string }", "struct{ a, b, c complex128 }",
	"[4]int", "[5]int", "[2]int64", "[8]int16", "[9]int16", "[5]bool", "[17]bool", "[3]float64", "[4]float32", "[5]float32", "[1]string", "[2]string", "[1]any", "[2]any", "[2]Line", "[1]Line", "[0]Line",
}

// several finds statements that assign more than one value at once.
var several = regexp.MustCompile(`^(for )?[^=:{]+, [^=:{]+ = `)

// listOrder lists statements in which several things can fail. Go does the calls first and
// then the rest, and page code has to stop at the same place, after the same calls. In a
// second function for each statement, a deferred one looks at all variables then. So what is
// assigned before something fails counts, too, and Go keeps these variables in another place.
// For Go's compiler, it also makes a difference whether the variables belong to a function
// around, so there are three more functions for assignments of several values: in a function
// literal that is called where it stands, in one that somebody else calls, and in the body of a
// loop over a function.
func listOrder() {
	list := slices.Clone(statements)
	some := len(list) // for the others two kinds are enough: they are about types
	for _, t := range compared {
		list = append(list, "type T "+t+"; y := make([]T, 5); b = (l[#1] > 0) == (y[#2] == y[#3]) = b")
	}
	for _, k := range kinds {
		list = append(list, "y := map[int]"+k.name+"{}; println2(l[#1], y[l[#2]]) = 0")
	}
	keys := []string{"bool", "string", "Tag", "*Pair"}
	for _, t := range integers {
		keys = append(keys, t.name)
	}
	for _, k := range keys {
		list = append(list, "y, w := map["+k+"]int{}, map[int]"+k+"{}; x = m[l[#1]] + y[w[l[#2]]] = x")
		list = append(list, "y, w := map["+k+"]int{}, map[int]"+k+"{}; y[w[l[#1]]] = l[#2] = len(y)")
		list = append(list, "y, w := map["+k+"]int{}, map[int]"+k+"{}; y[w[l[#1]]] += l[#2] = len(y)")
	}
	for _, t := range []string{"[16]int{}[0]", "[17]int{}[0]", "struct{ A [16]int; B [0]bool }{}.A[1]", "struct{ A [15]int; B bool }{}.A[1]"} {
		t, part, _ := strings.Cut(t, "{}")
		list = append(list, "y := map[int]"+t+"{}; x = m[l[#1]] + y[m[l[#2]]]"+part+" = x")
		list = append(list, "y := map[int]"+t+"{}; w := "+t+"{}; y[m[l[#1]]], x = w, l[#2] = len(y)")
	}
	addStatements(list, some, start, look)
}

// addStatements adds the functions for a list of such statements. Of those from the one with the
// number some on, two kinds of places are enough. The code in start makes the variables, and
// look notes them when something has failed.
func addStatements(list []string, some int, start, look string) {
	for i, line := range list {
		at := strings.LastIndex(line, " = ")
		code, notes := line[:at], line[at+3:]
		places := 0
		for strings.Contains(code, "#"+strconv.Itoa(places+1)) {
			places++
		}
		kinds := []int{1, len(stands), len(stands), 5, 3}[places]
		if i >= some {
			kinds = 2
		}
		n := 1
		for range places {
			n *= kinds
		}
		own := strings.Contains(code, ":=") || strings.HasPrefix(code, "var ") // variables
		var bodies strings.Builder
		for which := range n {
			body, k := code, which
			for j := range places {
				word := strings.ReplaceAll(stands[k%kinds], "%d", strconv.Itoa(j+1))
				k /= kinds
				body = strings.ReplaceAll(body, "#"+strconv.Itoa(j+1), word)
			}
			fmt.Fprintf(&bodies, "case %d:\n%s\n", which, body)
			if own {
				fmt.Fprintf(&bodies, "s.All(%s)\n", notes)
			}
		}
		after := ""
		if !own {
			after = "\ns.All(" + notes + ")"
		}
		begin := start
		for _, tool := range tools {
			name, _, _ := strings.Cut(tool, " ")
			if regexp.MustCompile(`\b` + name + `\b`).MatchString(code) {
				begin += "\n" + tool
			}
		}
		all := "switch which {\n" + bodies.String() + "}"
		add(fmt.Sprintf("n%03d", i+1), []string{"one", "1", "which", strconv.Itoa(n)}, "{\n"+begin+"\n"+all+after+"\n}")
		begin += "\n" + look
		add(fmt.Sprintf("c%03d", i+1), []string{"one", "1", "which", strconv.Itoa(n)}, "{\n"+begin+"\n"+all+after+"\n}")
		if several.MatchString(code) {
			add(fmt.Sprintf("f%03d", i+1), []string{"one", "1", "which", strconv.Itoa(n)}, "{\n"+begin+"\nfunc() {\n"+all+"\n}()"+after+"\n}")
			add(fmt.Sprintf("h%03d", i+1), []string{"one", "1", "which", strconv.Itoa(n)}, "{\n"+begin+"\nLater(func() {\n"+all+"\n})"+after+"\n}")
			add(fmt.Sprintf("g%03d", i+1), []string{"one", "1", "which", strconv.Itoa(n)}, "{\n"+begin+"\nfor range Counted(1) {\n"+all+"\n}"+after+"\n}")
		}
	}
}

// start has all variables that the statements use.
const start = `v, z := []int{0, 1, 2, 3, 4}, one
var x, n int
var f float64
var b bool
var c any
var none *Order
var none2 *int
var nomap map[int]int
var nofunc func(int) int
var noshape Spelled
var empty any
t, bs, l, a, q := "abcde", []byte("abcde"), []int{3, 2, 1, 0}, [4]int{3, 2, 1, 0}, Line{4, "q"}
k, m, box := l, map[int]int{1: 1, 2: 2}, any(5)
p := &Order{In: &In{[]int{6, 7, 8}}, X: 2, L: l, M: m}
ll, rows, grid := [][]int{l, l, l}, []Line{{1, "a"}, {2, "b"}, {3, "c"}}, [][2]int{{1, 2}, {3, 4}, {5, 6}}
mm, ms, shape := map[int]map[int]int{1: {1: 1}, 2: {2: 2}}, map[string]int{"1": 1}, Spelled(Alphabet{3})
lists := map[int][]Num{1: {1, 2, 3}, 2: {4, 5}}
_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, z, x, n, f, b, c, none, none2, nomap, nofunc, noshape, empty, t, bs, l, a, q, k, m, box, p, ll, rows, grid
_, _, _, _ = mm, ms, shape, lists`

// tools are functions that take a note of each call. Each statement gets those that it uses.
var tools = strings.Split(strings.TrimSpace(`
add := func(x, y int) int { s.I(100 + x); return x + y }
sum := func(list ...int) int { s.I(200 + len(list)); return len(list) }
two := func(x, y int) (int, int) { s.I(300 + x); return y, x }
both := func(x, y int) int { s.I(900 + x); return x - y }
maker := func(x int) func(int) int { s.I(400 + x); return func(y int) int { s.I(500 + y); return x * y } }
l2 := func(x int) []int { s.I(600 + x); return []int{x, 5} }
l2n := func(x int) []Num { s.I(1500 + x); return []Num{Num(x)} }
at := func(l []int, i int) *int { s.I(700 + i); return &l[i] }
go1 := func(f func()) { s.I(800); f(); s.I(801) }
nowhere := func(x int) *[4]int { s.I(1000 + x); return nil }
four := func(x int) [4]int { s.I(1100 + x); return [4]int{x, 1, 2} }
four2 := func(x int) *[4]int { s.I(1200 + x); return &[4]int{x, 1, 2} }
nothing := func(x int) struct{} { s.I(1300 + x); return struct{}{} }
println2 := func(list ...any) { s.I(1400 + len(list)) }
fs := []func(int) int{nil, func(x int) int { s.I(1600 + x); return x }, nil, func(x int) int { return x }}
aim := func(x int) func(int) int { s.I(1700 + x); return nil }
aims := func(x int) *func(int) int { s.I(1800 + x); return nil }
anything := func(x int) any { s.I(1900 + x); return x }
holds := func(x int) *Called { s.I(2000 + x); return []*Called{nil, {}}[x] }
room := func(x int) ([]int, int, int) { s.I(2100 + x); return []int{x}, x, 5 }
mixed := func(x int) ([]any, int, string) { s.I(2200 + x); return []any{x}, x, "a" }
pour := func(x int) ([]int, []int) { s.I(2300 + x); return l, []int{x, 8} }
dropped := func(x int) (map[int]int, int) { s.I(2400 + x); return m, x }
floats := func(x int) (float64, float64) { s.I(2500 + x); return float64(x), 2 }
nocalled := (*Called)(nil)
shapes := []Spelled{nil, Alphabet{3}, nil, Alphabet{4}}
orders := []*Order{nil, p, nil, p}
`), "\n")

// look takes notes of the variables when something has failed.
const look = `defer func() {
r := recover()
if r == nil {
return
}
s.T(fmt.Sprint(r))
s.T(fmt.Sprintf("%T", c))
s.L(fmt.Sprintln(x, n, f, b, t, string(bs), l, a, q, k, m, ll, rows, grid, mm, ms, lists))
if p != nil {
s.L(fmt.Sprintln(p.X, p.A, p.L, p.M))
if p.In != nil {
s.L(fmt.Sprintln(p.In.Y))
}
}
}()`
