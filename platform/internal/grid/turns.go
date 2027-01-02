package main

import (
	"slices"
	"strings"
)

// Statements with channels, as in order.go. chans[i] has i values and room for more. ended has
// three values and is closed, and closed has none. Nobody sends to nochan.
var talks = strings.Split(strings.TrimSpace(`
chans[#1] <- #2 = x
chans[#1] <- l[#2] = x
chans[#1] <- add(#2, 1) = x
chans[#1] <- x = x
chans[#1] <- p.X = x
chans[#1] <- p.L[#2] = x
chans[#1] <- none.X = x
chans[#1] <- *none2 = x
chans[#1] <- m[#2] = x
chans[#1] <- m[l[#2]] = x
chans[#1] <- a[#2] = x
chans[#1] <- #2 + l[#3] = x
chans[#1] <- *at(l, #2) = x
chans[#1] <- len(l[#2:]) = x
chans[#1] <- box.(int) + #2 = x
chans[#1] <- empty.(int) = x
chans[l[#1]] <- l[#2] = x
chans[add(#1, 1)] <- l[#2] = x
chans[9+x] <- add(#1, 1) = x
chans[9+x] <- l[9+x] = x
chans[9+x] <- p.L[9+x] = x
chans[9+x] <- none.X = x
chans[9+x] <- 1/x = x
chans[9+x] <- empty.(int) = x
chans[9+x] <- 1 + l[9+x] = x
*aimed(#1) <- #2 = x
*aimed(#1) <- l[#2] = x
some(#1) <- #2 = x
some(#1) <- l[#2] = x
talk.C <- #1 = x
silent.C <- #1 = x
silent.C <- l[#1] = x
silent.C <- add(#1, 1) = x
talk.L[#1] <- #2 = x
silent.L[#1] <- #2 = x
byName[#1] <- #2 = x
byName[l[#1]] <- l[#2] = x
closed <- #1 = x
closed <- l[#1] = x
closed <- add(#1, 1) = x
empty.(chan int) <- #1 = x
any(chans[#1]).(chan int) <- #2 = x
any(chans[#1]).(chan int) <- l[#2] = x
chans[#1] <- <-chans[#2] = x
chans[#1] <- <-chans[#2] + #3 = x
bump := func(k int) int { x += k; return x }; chans[bump(#1)] <- x = x
bump := func(k int) int { x += k; return x }; chans[#1] <- x + bump(#2) = x
bump := func(k int) int { x += k; l[1] = k; return x }; chans[l[1]] <- bump(#1) = x
anys[#1] <- #2 = x
anys[#1] <- l[#2] = x
anys[#1] <- rows[#2] = x
anys[#1] <- none.X = x
anys[#1] <- add(#2, 1) = x
anys[#1] <- box = x
anys[#1] <- p.A[#2] = x
anys[#1] <- *none = x
anys[9+x] <- l[9+x] = x
anys[9+x] <- rows[9+x] = x
anys[9+x] <- add(#1, 1) = x
lines[#1] <- Line{#2, "a"} = x
lines[#1] <- Line{l[#2], "a"} = x
lines[#1] <- rows[#2] = x
lines[#1] <- q = x
lines[9+x] <- rows[9+x] = x
lines[9+x] <- Line{l[9+x], "a"} = x
lines[#1] <- <-lines[#2] = x
x = <-chans[#1] = x
x = <-chans[#1] + #2 = x
x = #1 + <-chans[#2] = x
x = l[#1] + <-chans[#2] = x
x = <-chans[#1] + l[#2] = x
x = <-chans[#1] / #2 = x
x = <-chans[#1] + <-chans[#2] = x
x = l[<-chans[#1]] + #2 = x
x = add(<-chans[#1], #2) = x
x = add(#1, <-chans[#2]) = x
x = add(l[#1], <-chans[#2]) = x
x = -<-chans[#1] = x
x = (<-lines[#1]).X + #2 = x
x = (<-lines[#1]).Far(#2) = x
x = (<-lines[#1]).Far(l[#2]) = x
x = <-*aimed(#1) = x
x = <-some(#1) + #2 = x
x = <-talk.C + #1 = x
x = <-silent.C + #1 = x
x = <-byName[#1] + l[#2] = x
x = <-closed + #1 = x
x = len(chans[#1]) + #2 = x
x = len(chans[#1]) + <-chans[#2] = x
x = len(chans[1]) + <-chans[1] + #1 = x
x = cap(chans[#1]) - len(chans[#2]) = x
x = (<-anys[#1]).(int) + #2 = x
x = [3]int{#1, <-chans[#2], l[#3]}[1] = x
x = min(<-chans[#1], l[#2], #3) = x
bump := func(k int) int { x += k; return k }; x = x + <-chans[bump(#1)] = x
bump := func(k int) int { n += k; return k }; x = n + <-chans[bump(#1)] + n = x
x, b = <-chans[#1] = x, b
x, b = <-closed = x, b
x, _ = <-chans[#1] = x
_, b = <-chans[#1] = b
x, n = <-chans[#1], <-chans[#2] = x, n
x, n = <-chans[#1], l[#2] = x, n
x, n = l[#1], <-chans[#2] = x, n
l[#1] = <-chans[#2] = l[0], l[1], l[2]
l[#1], b = <-chans[#2] = l[0], l[1], l[2], b
l[<-chans[#1]] = #2 = l[0], l[1], l[2]
l[<-chans[#1]] += #2 = l[0], l[1], l[2]
l[<-chans[#1]] = <-chans[#2] = l[0], l[1], l[2]
l[#1] += <-chans[#2] = l[0], l[1], l[2]
l[#1], l[#2] = <-chans[#3], 5 = l[0], l[1], l[2]
m[#1] = <-chans[#2] = m[1], len(m)
m[#1], b = <-chans[#2] = m[1], len(m), b
m[<-chans[#1]] = <-chans[#2] = m[1], len(m)
m[<-chans[#1]] += l[#2] = m[1], len(m)
nomap[#1] = <-chans[#2] = x
nomap[#1], b = <-chans[#2] = b
p.X, b = <-chans[#1] = p.X, b
none.X, b = <-chans[#1] = b
none.X = <-chans[#1] = x
rows[#1].X, b = <-chans[#2] = rows[1].X, b
rows[#1] = <-lines[#2] = rows[1].X
rows[#1], b = <-lines[#2] = rows[1].X, b
grid[#1][#2], b = <-chans[#3] = grid[1][1], b
c = <-chans[#1] = c
c, b = <-chans[#1] = c, b
c, b = <-lines[#1] = b, c
<-chans[#1] = x
_ = <-chans[#1] = x
_, _ = <-chans[#1] = x
y := <-chans[#1] + #2 = y
y, ok := <-chans[#1] = y, ok
var y, ok = <-lines[#1] = y.X, y.Y, ok
var y, ok any = <-chans[#1] = y, ok
t = fmt.Sprint(<-chans[#1], #2, l[#3]) = t
t = fmt.Sprint(l[#1], <-chans[#2]) = t
t = strconv.Itoa(<-chans[#1]) + strconv.Itoa(l[#2]) = t
b = <-chans[#1] == #2 = b
b = <-chans[#1] == l[#2] && <-chans[#3] > 0 = b
b = #1 > 0 || <-chans[#2] > 0 = b
b = any(<-chans[#1]) == any(#2) = b
b = <-lines[#1] == rows[#2] = b
b = rows[#1] == <-lines[#2] = b
b = chans[#1] == chans[#2] = b
b = chans[#1] == nil = b
l = append(l, <-chans[#1], #2) = len(l), l[4]
l = append(l[:#1], <-chans[#2]) = len(l), l[len(l)-1]
l = l[<-chans[#1]:#2+1] = len(l)
l = []int{<-chans[#1], l[#2], <-chans[#3]} = l[0], l[1], l[2]
y := map[int]int{<-chans[#1]: l[#2], 7: <-chans[#3]} = len(y), y[7]
y := Line{<-chans[#1], strconv.Itoa(#2)} = y.X, y.Y
y := &Line{Y: strconv.Itoa(#1), X: <-chans[#2]} = y.X, y.Y
if <-chans[#1] > #2 { x = 5 } else if <-chans[#3] > 0 { x = 6 } = x
if y, ok := <-chans[#1]; ok && y > l[#2] { x = 5 } = x
switch <-chans[#1] { case #2: x = 5; case l[#3], <-chans[4]: x = 6; default: x = 7 } = x
switch y := (<-anys[#1]).(type) { case int: x = y + #2 } = x
for i := <-chans[#1]; i < 5+#2; i++ { x += i } = x
for i := 0; i < <-chans[4]; i += <-chans[#1] { x += i } = x
for i := range <-chans[#1] + #2 { x += i } = x
for i := range l[:<-chans[#1]] { x += i + #2 } = x
for y := range ended { x += y * #1 } = x
for x = range ended { n += #1 } = x, n
for l[#1] = range ended { n += l[#2] } = l[0], l[1], l[2], n
for range ended { x += #1 } = x
for y := range ended { if y == #1 { continue }; if y == #2+1 { break }; x += y } = x
for y := range ends(#1) { x += y } = x
for m[#1] = range ends(#2) { x++ } = x, m[1], len(m)
for none.X = range ended { x += #1 } = x
c = make(chan int, #1) = cap(c.(chan int))
c = make(chan int, #1-5) = x
c = make(chan int, l[#1]) = cap(c.(chan int))
c = make(chan [0]int, #1) = cap(c.(chan [0]int))
close(chans[#1]) = <-chans[1]
close(closed) = x
close(nochan) = x
close(silent.C) = x
close(some(#1)) = x
close(chans[#1]); chans[#2] <- #3 = x
one, k := 1, 2; other := func(i int) int { talk.C, k = chans[3], 4; return i }; talk.C <- other(#1) = one+k
one, k := 1, 2; other := func(i int) int { talk.C, k = chans[3], 4; return i }; talk.C <- k + other(#1) = one+k
one, k := 1, 2; other := func(i int) int { talk.C, k = chans[3], 4; return i }; chans[other(#1)] <- k = one+k
one, k := 1, 2; other := func(i int) int { talk.C, k = chans[3], 4; return i }; select { case talk.C <- other(#1): x = 5 } = one+k, x
one, k := 1, 2; other := func(i int) int { talk.C, k = chans[3], 4; return i }; select { case nochan <- k + other(#1): x = 5; case talk.C <- k: x = 6 } = one+k, x
one, k := 1, 2; other := func(i int) int { talk.C, k = chans[3], 4; return i }; select { case chans[1] <- k: x = 5; case nochan <- other(#1): x = 6 } = one+k, x
one, k := 1, 2; other := func(i int) int { talk.C, k = chans[3], 4; return i }; select { case x = <-talk.C: x += 5; case nochan <- other(#1): x = 6 } = one+k, x
own := chans[1]; other := func(i int) int { own = chans[3]; return i }; own <- other(#1) = x
own := chans[1]; other := func(i int) int { own = chans[3]; return i }; select { case own <- other(#1): x = 5 } = x
own := chans[1]; other := func(i int) int { own = chans[3]; return i }; select { case x = <-own: x += 5; case nochan <- other(#1): x = 6 } = x
own := chans[1]; other := func(i int) int { own = chans[3]; return i }; x = <-own + other(#1) = x
own := chans[1]; other := func(i int) int { own = chans[3]; return i }; x = other(#1) + <-own = x
own := chans[1]; other := func(i int) int { own = chans[3]; return i }; x = len(own) + other(#1) = x
own := chans[1]; other := func(i int) chan int { own = chans[3]; return chans[i] }; b = own == other(#1) = b
own := chans[1]; for y := range Ended(#1) { own = chans[y]; own <- 7 } = x
own := Ended(#1); for y := range own { own = nil; x += y } = x
bump := func(k int) int { chans[1] <- k; return k }; x = len(chans[1]) + bump(#1) = x
bump := func(k int) int { chans[1] <- k; return k }; x = bump(#1) + len(chans[1]) = x
bump := func(k int) int { chans[1] <- k; return k }; x, n = len(chans[1]), bump(#1) = x, n
bump := func(k int) int { chans[1] <- k; return k }; l[len(chans[1])] = bump(#1) = l[0], l[1], l[2]
func() { defer close(chans[#1]) }() = x
func() { defer add(<-chans[#1], l[#2]) }() = x
func() { defer close(some(#1)); defer close(closed) }() = x
y := func() (int, int) { return <-chans[#1], l[#2] }; x, n = y() = x, n
y := func() (a, b int) { defer func() { recover() }(); a = 7; return <-chans[#1], a + l[#2] }; x, n = y() = x, n
y := func() (a int, b bool) { defer func() { recover() }(); a, b = <-chans[#1]; a += l[#2]; return }; x, b = y() = x, b
y := func() (r Line) { defer func() { recover() }(); return Line{<-chans[#1], strconv.Itoa(l[#2])} }; q = y() = q.X, q.Y
y := func() int { defer func() { recover() }(); return add(<-chans[#1], 1) + #2 }; x = y() = x
y := func() { defer func() { x = <-chans[#1] + #2 }(); n = l[#2] }; y() = x, n
func() { defer func() { recover(); chans[#1] <- #2 }(); closed <- 1 }() = x
func() { defer func() { t = fmt.Sprint(recover(), #1) }(); closed <- 1 }() = t
select { case chans[#1] <- #2: x = 5 } = x
select { case chans[#1] <- l[#2]: x = 5 } = x
select { case chans[9+x] <- l[9+x]: x = 5 } = x
select { case chans[9+x] <- add(#1, 1): x = 5 } = x
select { case nochan <- #1: x = 5; default: x = l[#2] } = x
select { case nochan <- add(#1, 1): x = 5; case chans[#2] <- #3: x = 6 } = x
select { case some(#1) <- add(#2, 1): x = 5; case nochan <- add(#3, 1): x = 6 } = x
select { case x = <-chans[#1]: x += #2 } = x
select { case x, b = <-chans[#1]: x += #2 } = x, b
select { case y := <-chans[#1]: x = y + #2 } = x
select { case y, ok := <-chans[#1]: x, b = y + #2, ok } = x, b
select { case l[#1] = <-chans[#2]: x = 5 } = x, l[0], l[1], l[2]
select { case l[#1], b = <-chans[#2]: x = 5 } = x, l[0], l[1], l[2], b
select { case l[add(#1, 0)], b = <-some(#2): x = 5 } = x, l[0], l[1], l[2], b
select { case l2(#1)[1/one] = <-nochan: x = 5; default: x = 6 } = x
select { case m[#1], b = <-chans[#2]: x = 5 } = x, m[1], b
select { case nomap[#1], b = <-chans[#2]: x = 5 } = x, b
select { case none.X, b = <-chans[#1]: x = 5 } = x, b
select { case p.X, b = <-chans[#1]: x = 5 } = p.X, b
select { case c = <-chans[#1]: x = 5 } = x, c
select { case c, b = <-lines[#1]: x = 5 } = x, b, c
select { case rows[#1] = <-lines[#2]: x = 5 } = x, rows[1].X
select { case <-chans[#1]: x = 5; default: x = 6 } = x
select { case _ = <-chans[#1]: x = 5; default: x = 6 } = x
select { case _, _ = <-chans[#1]: x = 5; default: x = 6 } = x
select { case <-nochan: x = 5; case <-some(#1): x = #2 } = x
select { case <-some(#1): x = 5; case <-nochan: x = #2; case nochan <- l[#3]: x = 7 } = x
select { case l[add(#1, 0)] = <-nochan: x = 5; case <-some(#2): x = 6 } = x
select { case y := <-closed: x = y + #1 } = x
select { case y, ok := <-closed: x, b = y + #1, ok } = x, b
select { case closed <- #1: x = 5 } = x
select { case closed <- l[#1]: x = 5; default: x = 6 } = x
select { case silent.C <- #1: x = 5 } = x
select { case silent.C <- add(#1, 1): x = 5; case chans[l[#2]] <- 1: x = 6 } = x
select { case anys[#1] <- #2: x = 5 } = x
select { case anys[#1] <- rows[#2]: x = 5 } = x
select { case lines[#1] <- Line{#2, "a"}: x = 5 } = x
select { case <-chans[<-chans[#1]]: x = #2 } = x
select { default: x = #1 } = x
for { select { case y, ok := <-ended: if !ok { return }; x += y * #1; default: x = 100 } } = x
for i := range 3 { select { case chans[i] <- #1: if i == 1 { continue }; default: break }; x += i } = x
func() { one: for { select { case y := <-ended: if y > #1 { break one }; if y == 1 { continue one }; x += y } } }() = x
switch { case #1 > 0: select { case <-chans[#2]: break; default: x = 5 }; x += 7 } = x
oks := []bool{false, false, false, false}; select { case x, oks[x] = <-chans[#1]: n = #2 } = x, n, oks[0], oks[1], oks[2], oks[3]
oks := map[int]bool{}; select { case l[1], oks[l[1]] = <-chans[#1]: } = l[1], oks[0], oks[1], oks[2], oks[3]
oks := map[int]bool{}; l[1], oks[l[1]] = <-chans[#1] = l[1], oks[0], oks[1], oks[2], oks[3]
oks := []bool{false, false}; select { case p.X, oks[9+p.X] = <-chans[#1]: x = 5 } = x, p.X
oks := map[int]bool{}; c = 1; select { case c, oks[c.(int)] = <-chans[#1]: x = 5 } = x, c, oks[1], oks[2], oks[3]
oks := map[int]bool{}; select { case x, oks[add(x, #1)] = <-some(#2): n = 5 } = x, n, oks[1], oks[2], oks[3]
oks, own, roads := map[chan int]bool{}, chans[1], make(chan chan int, 2); roads <- chans[3]; select { case own, oks[own] = <-roads: x = <-own + #1 } = x, oks[chans[1]], oks[chans[3]]
switch chans[#1] { case turned(#2): x = 5; case turned(#1): x = 6 } = x
switch turned(#1) { case chans[#2]: x = 5; case nil: x = 6; default: x = 7 } = x
switch nochan { case turned(#1): x = 5; case nil: x = 6 } = x
switch any(chans[#1]) { case turned(#2): x = 5; case any(turned(#1)): x = 6 } = x
switch { case chans[#1] == turned(#2): x = 5; case turned(#1) != turned(#2): x = 6 } = x
switch [2]chan int{chans[#1], chans[1]} { case [2]chan int{turned(#2), turned(1)}: x = 5; case [2]chan int{turned(#1), chans[1]}: x = 6 } = x
switch x + #1 { case len(turned(#1)): x = 5; case <-turned(#2): x = 6 } = x
b = turned(#1) == turned(#2) && any(turned(#1)) == any(chans[#2]) = b
marks, gone := map[chan int]int{}, func(k int) int { delete(byName, 2); return k }; marks[byName[#1]] = gone(#2) = marks[nil], marks[chans[1]], marks[chans[2]]
marks, gone := map[chan int]int{}, func(k int) int { delete(byName, 2); return k }; marks[byName[#1]] += gone(#2) = marks[nil], marks[chans[1]], marks[chans[2]]
marks, gone := map[chan int]int{nil: 7, chans[2]: 8}, func(k int) int { delete(byName, 2); return k }; x = marks[byName[#1]] + gone(#2) = x
marks, gone := map[chan int]int{nil: 7, chans[2]: 8}, func(k int) int { delete(byName, 2); return k }; marks[byName[#1]], x = gone(#2), 5 = x, marks[nil], marks[chans[1]], marks[chans[2]]
marks, gone := map[chan int]int{nil: 7, chans[2]: 8}, func(k int) int { delete(byName, 2); return k }; b = marks[byName[#1]] == gone(#2) = b
marks, gone := map[[1]chan int]int{}, func(k int) int { delete(byName, 2); return k }; marks[[1]chan int{byName[#1]}] = gone(#2) = marks[[1]chan int{}], marks[[1]chan int{chans[2]}]
type road struct{ a, b chan int }; marks, gone := map[road]int{}, func(k int) int { delete(byName, 2); return k }; marks[road{byName[#1], byName[2]}] = gone(#2) = len(marks), marks[road{}], marks[road{chans[2], chans[2]}]
type pipe struct{ a chan int; b, c, d, e bool }; pipes, gone := []pipe{{a: chans[1]}, {a: chans[2]}}, (*pipe)(nil); b = pipes[#1] == *gone = b
type pipe struct{ a chan int; b, c, d, e bool }; pipes, gone := []pipe{{a: chans[1]}, {a: chans[2]}}, (*pipe)(nil); b = *gone == pipes[#1] = b
x = new(<-lines[#1]).X + new(<-lines[#2]).X = x
x = new(<-lines[#1]).Far(#2) = x
f1 := new(<-lines[#1]).Far; x = f1(#2) = x
b = new(<-lines[#1]) == new(<-lines[#2]) = b
b = none == nil && new(<-lines[#1]) != nil = b
b = none != nil || *new(<-lines[#1]) == <-lines[#2] = b
b = *new(<-lines[#1]) == Line{#2, "a"} = b
one, other := new(<-lines[#1]), new(<-lines[#2]); third := new(*one); third.X++; *other = *third = one.X, other.X, third.X
new(<-lines[#1]).X = #2 = len(lines[1]), len(lines[2]), len(lines[3])
new(<-lines[#1]).X++ = len(lines[1]), len(lines[2]), len(lines[3])
*new(<-lines[#1]) = <-lines[#2] = len(lines[1]), len(lines[2]), len(lines[3])
c = new(<-lines[#1]); x = c.(*Line).X + #2 = x
marks := map[*Line]int{new(<-lines[#1]): #2}; for line, y := range marks { x = line.X + y } = x, len(marks)
list := []*Line{new(<-lines[#1]), new(Line{3, "b"}), new(<-lines[#2])}; x = list[0].X; n = list[2].X = x, n
switch new(<-lines[#1]) { case nil: x = 5; case new(<-lines[#2]): x = 6; default: x = 7 } = x, len(lines[3])
x = add(new(<-lines[#1]).X, new(<-lines[#2]).X) = x
x = new(func() Line { return <-lines[#1] }()).X = x
fours := make(chan [4]int, 2); fours <- a; fours <- [4]int{5, 6, 7, 8}; x = new(<-fours)[#1] + 10*len(new(<-fours)) + 100*new(a)[#2] = x
fours := make(chan [4]int, 2); fours <- a; for i, y := range new(<-fours) { if i == #1 { break }; x += y; n = #2 } = x, n
fours := make(chan [4]int, 2); fours <- a; x = new(<-fours)[#1:][#2] = x
x = *new(<-chans[#1]) + 10**new(<-chans[#2]) = x
b = new(<-chans[#1]) != nil && *new(<-chans[#2]) == 1 = b
b = *new(<-chans[#1] == #2) = b
x = -*new(-<-chans[#1]) = x
`), "\n")

// startTalks has the variables that these statements use in addition.
const startTalks = start + `
chans, anys, lines := Chans(), []chan any{}, []chan Line{}
for i := range 5 {
anys, lines = append(anys, make(chan any, 5)), append(lines, make(chan Line, 5))
for k := range i {
anys[i] <- k + 1
lines[i] <- Line{k + 1, "a"}
}
}
var nochan chan int
closed, ended := make(chan int), Ended(3)
close(closed)
talk, silent := &Talk{chans[2], chans}, (*Talk)(nil)
byName := map[int]chan int{1: chans[1], 2: chans[2], 3: chans[3]}
_, _, _, _, _, _, _, _, _ = chans, anys, lines, nochan, closed, ended, talk, silent, byName`

var talkers = strings.Split(strings.TrimSpace(`
some := func(i int) chan int { s.I(2100 + i); return chans[i] }
aimed := func(i int) *chan int { s.I(2200 + i); return &chans[i] }
ends := func(i int) chan int { s.I(2300 + i); return Ended(i) }
turned := func(i int) chan int { c := make(chan bool); go close(c); <-c; s.I(2400 + i); return chans[i] }
`), "\n")

// programs has the functions of values/together.go, and how many cases each of their parameters
// has. They begin at 0, or at the number in front of the +.
var programs = strings.Split(strings.TrimSpace(`
PingPong 4
Produce 4 1+3 1+3
Pool 1+5 8
Pipeline 5 4 1+3
Primes 12
Accounts 5 5
ReadOrWrite 5 4 2
WaitingLine 4 4 1+3
OnlyOnce 1+5 6
Philosophers 2+4 4
Server 5
Start 6 3
Barrier 1+4 4
Awaited 8
Canceled 1+5 3
FirstError 8 8
Piped 9 3
Pulled 5 5 6
SortTogether 60
Falls 10
Limited 8 1+3
Shared 6
News 6 5
BothClosed 6 6
Started 13
Directions 2
SleepOrder 7
SleepTicks 1+3
SleepTimeout 4
SleepLater 1+7
SleepUntil 5
SleepCalm 4
Crowd 6000
`), "\n")

// listTurns lists statements with channels, and programs with goroutines.
func listTurns() {
	list := slices.Clone(talks)
	for i, line := range list {
		at := strings.LastIndex(line, " = ")
		list[i] = line[:at] + "; s.T(Left(chans))" + line[at:]
	}
	listOld(oldChannel)
	tools = append(tools, talkers...)
	addStatements(list, len(list), startTalks, strings.Replace(look, "if p != nil {", "s.T(Left(chans))\nif p != nil {", 1))
	for _, line := range programs {
		words := strings.Fields(line)
		var over, args []string
		for i, cases := range words[1:] {
			v := string(rune('a' + i))
			arg := v
			if first, n, ok := strings.Cut(cases, "+"); ok {
				arg, cases = first+"+"+v, n
			}
			over, args = append(over, v, cases), append(args, arg)
		}
		call := words[0] + "(" + strings.Join(args, ", ") + ")"
		if !strings.HasPrefix(call, "Sleep") {
			call = "Steady(func() string { return " + call + " })"
		}
		add(words[0], over, "s.T("+call+")")
	}
}
