# GridLang standard library

Reference for the builtins: global functions, constructors and collections, methods by receiver type, and the namespaces (`math search hash file time rand task debug input`). Drawing (`gfx.*`) and windows (`ui.*`) are in [graphics.md](graphics.md); syntax and semantics are in [language.md](language.md).

- [Conventions](#conventions)
- [Globals](#globals)
- [Arrays](#arrays)
- [Map](#map)
- [Set](#set)
- [Counter](#counter)
- [Stack, Queue, Deque, PriorityQueue](#stack-queue-deque-priorityqueue)
- [Point](#point)
- [Grid](#grid)
- [Iterators](#iterators)
- [Strings](#strings)
- [Numbers and math](#numbers-and-math)
- [Regex](#regex)
- [Type conversion](#type-conversion)
- [search](#search)
- [hash](#hash)
- [file](#file)
- [time](#time)
- [rand](#rand)
- [input](#input)
- [task and Chan](#task-and-chan)
- [debug](#debug)
- [Methods by receiver](#methods-by-receiver)

## Conventions

- Names have no underscores: lowerCamel members and variables, PascalCase types (`Set`, `PriorityQueue`).
- One spelling each: `.len()`, `elsif`, `chr` / `.ord`.
- No implicit conversions. `+` and friends on mismatched types are a `TypeError`; builtins that take numbers reject strings and null. Convert explicitly with `str() int() float() bool() bigint()`.
- `-ed` methods return a copy (`sorted`, `reversed`); the bare verb mutates in place and returns `null` (`push sort reverse insert clear`). `pop` and `removeAt` return the removed element; `remove(v)` returns whether something was removed; `Set.add` returns whether the value was new.
- Receiver-first functions are methods only: `x.sqrt()`, `s.upper()`, `a.sum()`. They are not globals; the one exception is `abs`, which is both `abs(x)` and `x.abs()`. A negative literal needs parentheses: `(-3).abs()`.
- Namespaces (`math search hash file time rand task debug input gfx ui`) are read-only: assigning to one (or declaring a function or loop variable of that name) is an error. A parameter of that name shadows it locally.
- Out-of-range reads on arrays, strings and grid rows are an `IndexError`; `arr.get(i, default)` and `m.get(k, default)` are the soft reads.

```grid error Cannot overwrite builtin
math = 1
```

```grid error expected a number
print(abs("1"))
```

## Globals

```text
print(...)                     space-separated, newline-terminated
assert(cond[, message])        raises "Assertion failed" (or message) when cond is falsy
range(n)  range(a, b)  range(a, b, step)      array a, a+step, ... (end exclusive; BigInt bounds give BigInts)
min(a, b, ...)  min(arrOrSet)  max(...)       smallest / largest; numbers only; empty input is an error
abs(x)                         also x.abs()
zip(a, b, ...)                 array of tuples, as long as the shortest input (arrays or sets)
iterate(seed, f)               lazy infinite iterator: seed, f(seed), f(f(seed)), ...
chr(code)                      one-character string
str(v) int(v) float(v) bool(v) bigint(v)      see Type conversion
```

Constructors: `Set Map Grid Point Counter Stack Queue Deque PriorityQueue Chan`; see the sections below.

```grid
print(range(3), range(1, 4), range(0, 10, 3))   # [0, 1, 2] [1, 2, 3] [0, 3, 6, 9]
print(min(3, 1, 2), max([4, 9, 2]))             # 1 9
print(zip([1, 2, 3], ["a", "b"]))               # [[1, a], [2, b]]
print(iterate(1, func(x) { return x * 2 }).take(5).toArray())   # [1, 2, 4, 8, 16]
print(chr(65), "A".ord())                       # A 65
assert(abs(-2) == 2, "abs broken")
```

## Arrays

```text
a.len()                        also strings, maps, sets and the other collections; null.len() is 0
a.push(v)  a.insert(i, v)      append / insert at i (negative counts from the end); return null
a.pop()  a.popFront()          remove and return the last / first element (null when empty)
a.removeAt(i)                  remove and return the element at i (negative ok)
a.remove(v)                    remove the first equal element; true if found
a.clear()                      remove everything
a.sort([cmp])  a.reverse()     in place, return null
a.sorted([cmp])  a.reversed()  copies
a.slice(start[, end])          copy of a range; negative indexes work; a[x:y] is sugar
a.concat(other)                copy with other appended (an array or a single value); a + b does the same
a.merge(other)                 concatenation of two arrays
a.diff(b)  a.intersect(b)  a.union(b)    set operations on arrays (new array, duplicates removed in intersect/union)
a.join(sep)                    string; null elements join as ""
a.indexOf(v)  a.contains(v)    -1 / false when missing (arrays compare by contents)
a.count(v)                     number of equal elements
a.get(i[, default])            soft read: default (null) instead of IndexError; negative ok
a.sum()  a.any([pred])  a.all([pred])    also on sets and iterators; pred defaults to truthiness
a.map(f)  a.filter(f)  a.forEach(f)  a.find(f)  a.some(f)  a.every(f)    f receives the element only
a.reduce(f[, init])            f(acc, element); without init the first element seeds it (empty array is an error)
a.permutations([r])  a.combinations(k)  a.product(b, ...)  a.product(n)   lazy iterators (see Iterators)
a.windows(n)  a.chunks(n)  a.enumerate()  a.cycle()                         lazy iterators
```

`sort`/`sorted` without a comparator order numbers numerically, arrays and points element-wise, anything else by string value. A comparator `cmp(a, b)` returns a negative, zero or positive number. Arrays compare by contents with `==` and `<`.

```grid
var a = [3, 1, 2]
a.sort()                                # a is [1, 2, 3]; returns null
var b = a.reversed()                    # [3, 2, 1]; a unchanged
print(a, b)                             # [1, 2, 3] [3, 2, 1]
a.push(4); a.insert(0, 9)
print(a.pop(), a.removeAt(0), a.remove(7), a)   # 4 9 false [1, 2, 3]
print(a.slice(1), a[-1], a[:2], a.concat([4, 5]), a + [6])
# [2, 3] 3 [1, 2] [1, 2, 3, 4, 5] [1, 2, 3, 6]
print([3, 1, 2].sorted(func(x, y) { return y - x }))   # [3, 2, 1]
print([1, 2, 3, 4].map(func(x) { return x * 2 }).filter(func(x) { return x > 2 }))   # [4, 6, 8]
print([1, 2, 3].reduce(func(acc, x) { return acc + x }, 0), [2, 3, 4].reduce(func(acc, x) { return acc * x }))   # 6 24
print([1, 2, 3].find(func(x) { return x > 1 }), [1, 2].some(func(x) { return x > 1 }), [1, 2].every(func(x) { return x > 1 }))   # 2 true false
print(["1", "2"].map(int), [1, 2, 3].get(9, 0), [1, 2, 2].count(2), ["a", "b"].join("-"))   # [1, 2] 0 2 a-b
print([1, 2, 3].diff([2]), [1, 2].union([2, 3]), [1, 2].intersect([2]), [1, 2, 3].sum())   # [1, 3] [1, 2, 3] [2] 6
print([[1, 2], [1, 1]].sorted(), 3 not in [1, 2])   # [[1, 1], [1, 2]] true
```

Callbacks get no index: use `for i, x in arr` when you need one. Builtins work as callbacks (`.map(int)`). `a.sum()` is also `a.sum()` on a `Set`; plain `sum`, `any`, `all` are methods only.

## Map

`Map()` is an insertion-ordered dictionary; `Map([[k, v], ...])` builds one from pairs. Keys may be numbers, strings, Points, arrays (compared by contents) and BigInts; integer-valued floats and BigInts of the same value are the same key. A literal `{name: v}` is a Map with string keys; `m.name` and `m["name"]` read it.

```text
m[k]  m[k] = v                 read (null if absent) / write
k in m  k not in m             membership
m.get(k[, default])            default (null) when k is absent
m.set(k, default)              return m[k], first storing default if k is absent (setdefault)
m.remove(k)                    true if the key existed
m.keys()  m.values()           arrays; a real key named "keys" / "remove" wins over the method
m.len()                        number of entries
m.sorted()                     array of [key, value] pairs, sorted
```

```grid
var m = Map([["b", 2], ["a", 1]])
m["c"] = 3
print(m.keys(), m.values(), m.len(), "a" in m)   # [b, a, c] [2, 1, 3] 3 true
print(m.get("z", 0), m["z"], m.set("d", 4), m.remove("a"))   # 0 null 4 true
print(m.sorted())                                # [[b, 2], [c, 3], [d, 4]]
var seen = {}
seen.set("k", []).push(1)                        # setdefault + push
print(seen)                                      # {k: [1]}
```

## Set

`Set()` or `Set(array)`; also accepts an iterator. Elements follow Map key rules.

```text
s.add(v)                       true if v was new
s.remove(v)  s.has(v)          bool
s.size()  s.isEmpty()  s.clear()
s.values()                     array in insertion order
s.union(t)  s.intersect(t)  s.diff(t)     new Set; t must be a Set
s.sum()  s.any([pred])  s.all([pred])  min(s)  max(s)
```

```grid
var s = Set([1, 2, 2, 3])
print(s.add(2), s.add(9), s.size(), s.has(3))                      # false true 4 true
print(s.intersect(Set([1, 9])).values(), s.diff(Set([1])).values())  # [1, 9] [2, 3, 9]
print(s.remove(9), s.sum(), max(s))                                # true 6 3
```

## Counter

```text
c.add(k[, n])                  add n (default 1, positive integer); returns the new count
c.get(k)  c[k]                 count, 0 when absent
c.mostCommon([n])  c.leastCommon([n])     [[key, count], ...], ties in insertion order
c.entries()                    all [key, count] pairs, most common first
c.size()  c.isEmpty()  c.clear()
```

```grid
var c = Counter()
for ch in "mississippi".split("") { c.add(ch) }
print(c.get("s"), c["z"], c.mostCommon(2), c.leastCommon(1), c.size())   # 4 0 [[i, 4], [s, 4]] [[m, 1]] 4
print(c.add("m", 5))                                                      # 6
```

## Stack, Queue, Deque, PriorityQueue

```text
Stack:          s.push(v)  s.pop()  s.peek()           LIFO
Queue:          q.push(v)  q.pop()  q.peek()           FIFO
Deque:          d.pushFront(v)  d.pushBack(v)  d.popFront()  d.popBack()  d.peekFront()  d.peekBack()
PriorityQueue:  p.push(v, priority)  p.pop()  p.peek() lowest priority first, ties FIFO
all four:       x.size()  x.isEmpty()  x.clear()  x.len()
```

`pop` and `peek` return `null` when empty; `push` returns `null`. A PriorityQueue priority must be a finite number or a BigInt. All four are iterable (Stack from the top, Queue/Deque from the front, PriorityQueue in priority order).

```grid
var st = Stack()
st.push(1); st.push(2)
print(st.pop(), st.peek(), st.size())              # 2 1 1
var q = Queue()
q.push("a"); q.push("b")
print(q.pop(), q.pop(), q.pop(), q.isEmpty())      # a b null true
var dq = Deque()
dq.pushBack(2); dq.pushFront(1); dq.pushBack(3)
print(dq.popFront(), dq.popBack(), dq.peekFront(), dq.len())   # 1 3 2 1
var pq = PriorityQueue()
pq.push("low", 5); pq.push("high", 1); pq.push("mid", 3)
print(pq.pop(), pq.pop(), pq.peek(), pq.size())    # high mid low 1
```

## Point

`Point(x, y)` or `Point(x, y, z)`; coordinates are finite numbers. Points are values: they compare with `==` and work as Map keys and Set elements. Arithmetic on Points is not defined.

```text
p.x  p.y  p.z                  coordinates
p.manhattan(q)  p.distance(q)  Manhattan / Euclidean distance
p.inRect(a, b)                 inside the inclusive box spanned by Points a and b (same dimensions)
p.neighbors4()  p.neighbors8() array of Points (up, left, right, down / all eight, row-major)
```

```grid
var p = Point(1, 2)
print(p, p == Point(1, 2), p.manhattan(Point(4, 6)), p.distance(Point(4, 6)))   # Point(1, 2) true 7 5
print(p.inRect(Point(0, 0), Point(3, 3)), p.neighbors4())
# true [Point(1, 1), Point(0, 2), Point(2, 2), Point(1, 3)]
```

## Grid

`Grid(rows)` builds a grid from an array of equal-length arrays; `Grid(grid)` copies. `input.grid(...)` parses puzzle input into one. Coordinates are `(x, y)` with `y` the row; a Point can replace any `(x, y)` pair. A grid is array-like for reads: `g[y]` is a row, `g.len()` the row count, iteration yields rows; `g[p]` / `g[p] = v` with a Point are `get` / `set`.

```text
g.width  g.height              size
g.diags                        read/write; true makes neighbors and the search helpers 8-directional
g.get(x, y)  g.get(p)          cell, or null out of bounds
g.set(x, y, v)  g.set(p, v)    IndexError out of bounds
g.inBounds(x, y)               bool
g.find(pred)                   first cell (row-major) where pred(cell) is true, as [x, y]; or null
g.points(valueOrPred)          every matching cell as a Point
g.count(value)                 cells equal to value
g.visit(f)                     f(x, y, cell) for every cell
g.neighbors(x, y, f)           f(x, y, cell) for each in-bounds neighbour (4 or 8)
g.n4(p)  g.n8(p)               in-bounds neighbour Points (4 / 8 directions)
g.map(f)                       new Grid of f(cell, point)
g.copy()  g.rows()  g.columns()          copies / arrays of rows / of columns
g.transpose()  g.rotateCW()  g.rotateCCW()   new Grids
g.reach(start[, passable[, maxDepth]])   Map Point -> steps (BFS)
g.path(from, to[, passable])             [Point, ...] from..to, or null
g.dijkstra(from, cost[, to])             Map Point -> cheapest cost
g.trace(costs, to)                       a cheapest route back to the start from a dijkstra() Map
g.colorMap  g.cellSize  g.draw([overlay])  g.play(...)  g.playPath(...)  g.playFlood(...)    display; see graphics.md
```

`from` and `to` are Points inside the grid; `to` may also be a function of the cell value. `passable` is a function of the cell value, or any other value meaning "cells equal to this are walls" (`g.path(a, b, "#")`); omit it and every cell is open. The start cell is never tested. `cost(cell)` is the price of entering a cell (finite, non-negative); return `null` for a wall. Neighbours come in `n4` order (up, left, right, down).

```grid
var g = Grid(["S.#", "..E"].map(func(s) { return s.split("") }))
print(g.width, g.height, g.get(0, 0), g.get(Point(2, 0)), g.get(9, 9), g[1])   # 3 2 S # null [., ., E]
print(g.find(func(v) { return v == "E" }), g.points("#"), g.count("."))        # [2, 1] [Point(2, 0)] 3
print(g.n4(Point(0, 0)))                                                       # [Point(1, 0), Point(0, 1)]
g.set(1, 0, "x")
print(g.rows(), g.transpose().rows())   # [[S, x, #], [., ., E]] [[S, .], [x, .], [#, E]]
print(g.path(Point(0, 0), Point(2, 1), "#"))   # [Point(0, 0), Point(1, 0), Point(1, 1), Point(2, 1)]
var cost = g.dijkstra(Point(0, 0), func(c) { return c == "#" ? null : 1 })
print(cost.len(), cost[Point(2, 1)])           # 5 3
g.diags = true
print(g.n8(Point(1, 1)).len())                 # 5 (n8 is always 8-directional; in-bounds only)
```

## Iterators

`permutations combinations product windows chunks enumerate cycle` (array methods) and `iterate(seed, f)` return a lazy, single-use iterator. `for x in it` consumes one; `Set(it)` drains one. Own members:

```text
lazy:       it.map(f) it.filter(f) it.take(n) it.skip(n) it.takeWhile(f) it.skipWhile(f)
            it.enumerate() it.windows(n) it.chunks(n) it.zip(other) it.chain(other)
consumers:  it.toArray() it.count() it.first() it.last() it.find(f) it.contains(v)
            it.any([f]) it.all([f]) it.sum() it.min() it.max() it.reduce(f[, init]) it.forEach(f)
```

Any other array method (`sorted`, `join`, ...) drains the iterator to an array first. `a.permutations(r)` defaults `r` to the length, `a.product(n)` is the n-fold repeat, `a.product(b, ...)` the cartesian product.

```grid
print([1, 2, 3].permutations(2).count(), [1, 2, 3].combinations(2).toArray())   # 6 [[1, 2], [1, 3], [2, 3]]
print([1, 2].product([3, 4]).toArray())             # [[1, 3], [1, 4], [2, 3], [2, 4]]
print([1, 2, 3, 4].windows(2).map(func(w) { return w.sum() }).toArray())   # [3, 5, 7]
print([1, 2, 3].chunks(2).toArray(), ["a", "b"].enumerate().toArray())      # [[1, 2], [3]] [[0, a], [1, b]]
print(iterate(1, func(x) { return x * 3 }).takeWhile(func(x) { return x < 50 }).toArray())   # [1, 3, 9, 27]
print([1, 2].cycle().take(5).toArray(), iterate(1, func(x) { return x + 1 }).skip(2).first())   # [1, 2, 1, 2, 1] 3
for pair in [10, 20].enumerate() { print(pair[0], pair[1]) }   # 0 10 / 1 20
```

## Strings

Strings are immutable; every method returns a new value. Indexing and `len` count Unicode characters.

```text
s.len()                        length
s[i]  s.slice(start[, end])    character / substring; negative indexes work; s[a:b] is sugar
s.ord([i])                     code point of the character at i (default 0); chr(code) is the inverse
s.split([sep])                 sep is a string or regex; default " "; split("") gives characters
s.words()                      split on whitespace runs
s.ints()                       every integer in the text, with a leading "-": "a 1 b -22" -> [1, -22]
s.upper()  s.lower()  s.trim()
s.replace(pattern, repl)       all matches; pattern is a regex or a string interpreted as a regex source
s.startsWith(p)  s.endsWith(p)  s.contains(sub)  s.indexOf(sub)    indexOf is -1 when missing
s.count(sub)                   non-overlapping occurrences
s.repeat(n)  s.reversed()
s.padStart(n[, fill])  s.padEnd(n[, fill])
```

`replace` always compiles a string pattern as a regular expression: `"a.b".replace(".", "-")` replaces every character. Escape metacharacters (`"\\."`) or use `s.split(".").join("-")` for a literal replace. Replacement strings understand `$1` .. `$99`, `$&` (whole match), `$<name>` and `$$`.

```grid
var text = "  Hello World  "
print(text.trim().upper(), text.trim().lower())      # HELLO WORLD hello world
print("hello".startsWith("hel"), "hello".contains("wor"), "hello".indexOf("l"), "hello".indexOf("z"))   # true false 2 -1
print("hello".slice(1, 4), "hello".slice(-2), "hello"[0], "hello"[-1], "hello"[1:3])   # ell lo h o el
print("a,b,c".split(","), "a b  c".words(), "ab".split(""))   # [a, b, c] [a, b, c] [a, b]
print("x=3, y=-12".ints(), "banana".count("an"), "ab".repeat(3), "abc".reversed())   # [3, -12] 2 ababab cba
print("7".padStart(3, "0"), "ab".padEnd(4, ".") + "|", "A".ord(), chr(97))   # 007 ab..| 65 a
print("a1b22".replace(r"\d+", "#"), "hi".replace("i", "ey"), "a  b".split(r"\s+"))   # a#b# hey [a, b]
```

## Numbers and math

Numbers are 64-bit floats; integers are exact up to 2^53. `bigint(x)` makes an arbitrary-precision integer; mixing a BigInt with a float is a `TypeError`. `//` is floor division, `%` keeps the dividend's sign, `**` is power.

```text
x.abs()  x.sign()  x.sqrt()  x.pow(y)  x.floor()  x.ceil()  x.round()
x.sin()  x.cos()  x.tan()      radians
x.min(y)  x.max(y)             same as min(x, y)
x.clamp(lo, hi)  x.lerp(end, t)
x.mod(d)                       floored modulo: (-1).mod(5) == 4
x.divmod(d)                    [quotient, remainder], floored
x.toBase(b)                    string in base 2..36; int(s, b) parses it back
x.gcd(y)  x.lcm(y)             integers / BigInts
x.digits()                     digits of |x|, most significant first
```

`math` namespace (integers or BigInts; errors name the failed requirement):

```text
math.gcd(a, b)  math.lcm(a, b)
math.modPow(base, exp, mod)    exp >= 0, mod > 0; stays exact for huge values
math.modInverse(a, m)          m > 1, a and m coprime
math.isPrime(n)  math.primes(limit)    array of primes <= limit
math.isqrt(n)                  floor of the square root, n >= 0
math.factorial(n)  math.choose(n, k)   BigInt results when large
```

```grid
print((9).sqrt(), (2).pow(10), (2.5).round(), (-2.5).round(), (7.9).floor(), (7.1).ceil())   # 3 1024 3 -2 7 8
print((7).divmod(2), (-7).divmod(2), (-1).mod(5), -1 % 5, 7 // 2)    # [3, 1] [-4, 1] 4 -1 3
print((255).toBase(2), int("ff", 16), (1234).digits(), (12).gcd(18), (4).lcm(6))   # 11111111 255 [1, 2, 3, 4] 6 12
print((3).clamp(5, 9), (0).lerp(10, 0.25), (-3).sign(), (3).min(1), (3).max(9))   # 5 2.5 -1 1 9
print(math.gcd(12, 18), math.modPow(2, 10, 1000), math.modInverse(3, 7), math.isPrime(97))   # 6 24 5 true
print(math.primes(20), math.isqrt(50), math.factorial(5), math.choose(5, 2))   # [2, 3, 5, 7, 11, 13, 17, 19] 7 120 10
print(bigint(2) ** 100)                                                         # 1267650600228229401496703205376
print(math.factorial(25))                                                       # 15511210043330985984000000
```

## Regex

`r"..."` is a regex literal (raw: no escape processing). The engine is Go RE2: no lookahead, lookbehind or backreferences. A regex prints as `r"..."`. `s.split(re)` and `s.replace(re, repl)` also accept one.

```text
re.test(s)                     bool: does it match anywhere
re.match(s)                    first match as a string, or null
re.groups(s)                   capture groups of the first match, or null:
                               an array of groups, or a Map when any group is named (named groups only);
                               a group that did not participate is null
re.findAll(s)                array of every non-overlapping match string
re.replace(s, repl)            replace all matches; repl takes $1.. $&, $<name>, $$
re.split(s)                    array of the pieces between matches
```


```grid
var date = r"(?<year>\d{4})-(?<month>\d{2})-(?<day>\d{2})"
var g = date.groups("on 2025-12-01")
print(g.year, g["month"], int(g.day))                  # 2025 12 1
print(r"Game (\d+): (.+)".groups("Game 12: 4 red"))    # [12, 4 red]
print(r"\d+".findAll("Order #123 costs $45.99"))      # [123, 45, 99]
print(r"\d+".test("abc"), r"\d+".match("a12b"), r"\d+".match("abc"), r"x(y)?".groups("x"))   # false 12 null [null]
print(r"(\w)(\d)".replace("a1 b2", "$2$1"), r"\s+".split("hello   world"))   # 1a 2b [hello, world]
if r"x=(\d+)".match("x=5") { print("matched") }        # matched (null is falsy)
```

## Type conversion

```text
str(v)                         display string; str(1.5) "1.5", str([1]) "[1]"
int(v)                         floors floats, parses strings ("12", "-3"), true/false -> 1/0; BigInt must fit 2^53
int(s, base)                   parse s in base 2..36
float(v)                       numbers, numeric strings, booleans, BigInts
bool(v)                        truthiness: false for false, 0, "", null; true for everything else (including [])
bigint(v)                      arbitrary-precision integer from a number or numeric string
```

`int`, `float` and `int(s, base)` raise an error on text that does not parse; `int(null)` is an error. Nothing converts implicitly: `"1" + 2` and `"a" < 1` are `TypeError`s.

```grid
print(int(2.7), int("12"), int("-ff", 16), float("1.5"), str(10) + "!", bool(0), bool(""), bool([]))   # 2 12 -255 1.5 10! false false true
print(bigint("123456789012345678901234567890") + bigint(1))   # 123456789012345678901234567891
```

```grid error TypeError
print("1" + 2)
```

## search

Generic graph searches. A *state* is any value that can be a Map key: numbers, strings, Points, or arrays compared by contents (`[x, y, dir]`). Wrap a single array start in an array of starts: `search.reach([[0, 0]], next)`.

```text
search.reach(starts, next[, maxDepth])         Map state -> steps, BFS order
search.walk(starts, next, init, step[, stop])  BFS with an accumulator per state
search.best(starts, next, init, step[, stop])  cheapest-first with a numeric accumulator
search.path(starts, next, goal)                fewest-steps route [start, ..., goal], or null
search.dijkstra(starts, next[, goal])          Map state -> cheapest cost
search.astar(starts, next, goal, h)            dijkstra steered by a heuristic, stops at the goal
search.trace(costs, next, goal)                route back from goal through a cost Map
```

- `next(state)` returns neighbour states; for `dijkstra`/`astar` it returns `[[state, cost], ...]` with finite, non-negative costs. Prune by not returning a neighbour.
- `starts` is an array or a Set. `goal` is a predicate function or a state.
- `reach` returns every reachable state in BFS order with its step count (`result.keys()` is the reachable set).
- `walk` and `best` are the general forms. `init` is the starting accumulator of each start (a value, or a function of the start). `step(acc, from, to)` returns the accumulator for `to`, or `null` to prune that branch (`to` is then not marked seen). `stop(state, acc)` ends the search once that state is settled. The result is a Map state -> accumulator in settle order, up to the stop. `walk` visits in BFS order and keeps the first arrival; `best` visits cheapest-first, requires finite numeric accumulators that never decrease, and keeps the cheapest.
- `path` returns the route as states from a start to the nearest goal; ties go to the neighbour `next` lists first.
- `dijkstra` with a `goal` stops as soon as a goal is settled, so the Map holds only the states settled up to then and `result[goal]` is its cost; without one it covers everything reachable. Equal costs settle in discovery order.
- `astar` needs `h(state)`: finite, non-negative, admissible (never overestimates) and consistent (`h(a) <= cost(a, b) + h(b)`). Then the cost of the goal is optimal with far fewer settled states. `h` of 0 everywhere is plain `dijkstra`. Returns a Map ending at the goal.
- `trace(costs, next, goal)` walks back from the cheapest goal state through predecessors whose cost plus edge equals the state's cost, and returns the states start-to-goal.
- State that must influence what is allowed (keys held, heading, ...) belongs in the state, not in the accumulator.

Grid versions (`g.reach`, `g.path`, `g.dijkstra`, `g.trace`) are listed under [Grid](#grid).

```grid
var edges = Map([[1, [2, 3]], [2, [4]], [3, [4]], [4, []]])
var nbrs = func(s) { return edges[s] }
print(search.reach([1], nbrs))                       # {1: 0, 2: 1, 3: 1, 4: 2}
print(search.reach([1], nbrs, 1).keys())             # [1, 2, 3]
print(search.path([1], nbrs, 4))                     # [1, 2, 4]
var weight = func(s) { return s * 10 }
var cost = search.best([1], nbrs, 0, func(acc, a, b) { return acc + weight(b) })
print(cost[4])                                       # 60
var route = search.walk([1], nbrs, func(s) { return [s] }, func(acc, a, b) { return acc.concat([b]) },
                        func(s, acc) { return s == 4 })
print(route[4])                                      # [1, 2, 4]
var capped = search.best([1], nbrs, 0, func(acc, a, b) { var n = acc + weight(b); return n > 50 ? null : n })
print(capped.keys())                                 # [1, 2, 3]
var costs = search.dijkstra([1], func(s) { return edges[s].map(func(n) { return [n, weight(n)] }) })
print(costs[4], search.trace(costs, func(s) { return edges[s].map(func(n) { return [n, weight(n)] }) }, 4))   # 60 [1, 2, 4]
var star = search.astar([1], func(s) { return edges[s].map(func(n) { return [n, 1] }) }, 4, func(s) { return 0 })
print(star[4])                                       # 2
```

## hash

```text
hash.md5(s)                    32-character lowercase hex digest of the UTF-8 bytes; s must be a string
```

```grid
print(hash.md5("abc"))                               # 900150983cd24fb0d6963f7d28e17f72
```

## file

```text
file.read(path)                contents as a string; error if unreadable
file.write(path, text)         write (create/overwrite); returns true
file.exists(path)              bool
```

In the browser `file.write` offers a download instead of writing.

```grid
var path = "/tmp/gridlang-stdlib-doc.txt"
print(file.write(path, "hello"), file.exists(path), file.read(path))   # true true hello
print(file.exists("/nonexistent/path"))                                # false
```

## time

All times are in seconds.

```text
time.now()                     Unix time (fractional seconds)
time.clock()                   seconds since the interpreter started (monotonic; use for timing)
time.bench(f[, n])             call f() n times (default 1), log a summary line, return the elapsed seconds
```

```grid
var t0 = time.clock()
var elapsed = time.bench(func() { var s = 0; for i in range(1000) { s += i } }, 3)
print(time.now() > 0, time.clock() >= t0, elapsed >= 0)   # true true true
```

## rand

```text
rand.float()                   random float in [0, 1)
```

```grid
var r = rand.float()
print(r >= 0 and r < 1)                              # true
```

## input

Puzzle input comes from stdin (or the `--input FILE` flag); named inputs come from `--input NAME=FILE` or, failing that, a file path. All readers return empty results when there is no input. `input.lines` and `input.grid` skip empty lines.

```text
input.text([name])                        raw input as one string
input.lines([name][, f])                  array of non-empty lines; f (optional) maps each line, e.g. input.lines(int)
input.grid([type[, sep[, name]]])         Grid of cells; type is one of
                                            "char" (default; one cell per character)
                                            "digit" (one integer per character: "123" -> 1, 2, 3)
                                            "int" / "float" (numbers split on sep; sep auto-detected: "," else " ")
                                            "word" (trimmed pieces split on sep)
input.line([prompt])                      next single line (prompts if given); "" at end of input
```

`input.grid("int")` on rows without a comma or space (e.g. `12345`) is an error: use `"digit"` for one digit per cell, or pass a separator explicitly. Empty input gives an empty array instead of a Grid.

```grid norun
var text = input.text()
var lines = input.lines()
var numbers = input.lines(int)                       # each line parsed as an integer
var grid = input.grid()                              # character grid; grid[y][x] or grid.get(x, y)
var heights = input.grid("digit")                    # digit grid
var table = input.grid("int", " ")                   # integer grid, space-separated
var sample = input.lines("test1")                    # named input
var other = input.grid("char", "", "puzzle_input")   # named input, character grid
for line in lines {
    var nums = line.ints()
    print(nums)
}
```

```grid
print(input.text() == "", input.lines().len())       # true 0
```

## task and Chan

```text
task.spawn(f, args...)         run top-level function f(args...) as a task; returns a Task
t.join()                       wait for the result; an error inside the task is raised here as a TaskError
Chan()                         unbounded FIFO channel
ch.send(v)                     copy v onto the queue; never blocks; error after close
ch.recv()                      block for the next value; null once the channel is closed and empty
ch.close()                     end the channel
ch.len()                       queued values
```

Tasks run in parallel on all cores. A task is a pure call: arguments and the result are deep-copied (arrays, maps, sets, counters, grids, points and scalars; not functions), so nothing is shared. A task sees builtins and top-level functions only: reading a data global is a `NameError`, so pass what it needs as arguments. `f` must be a top-level function (not a closure). A task's prints appear when it is joined (in join order); tasks never joined run to completion at exit.

A `Chan` is the one thing shared by identity between main and its tasks. Keep one writer per channel for deterministic order. When every task and main are blocked, the blocked `recv` or `join` raises a `DeadlockError`. Feedback loops and ping-pong work.

```grid
func square(x) { return x * x }
var tasks = [1, 2, 3].map(func(n) { return task.spawn(square, n) })
print(tasks.map(func(t) { return t.join() }))        # [1, 4, 9]

func source(out, n) {
    for i in range(1, n + 1) { out.send(i) }
    out.close()
}
func double(inp, out) {
    while true {
        var v = inp.recv()
        if v == null { break }
        out.send(v * 2)
    }
    out.close()
}
var a = Chan()
var b = Chan()
task.spawn(source, a, 4)
task.spawn(double, a, b)
var got = []
while true {
    var v = b.recv()
    if v == null { break }
    got.push(v)
}
print(got)                                           # [2, 4, 6, 8]
```

```grid error DeadlockError
var ch = Chan()
ch.recv()
```

## debug

```text
debug.log(...)                 print to stderr as "[DEBUG] ..." only when debug is on (--debug flag)
debug.enable(on)               turn debug output on or off
```

```grid
debug.enable(true)
debug.log("shown on stderr")
debug.enable(false)
debug.log("hidden")
```

## Methods by receiver

| Receiver | Methods |
| --- | --- |
| string | `len slice split words ints upper lower trim replace startsWith endsWith contains indexOf count ord repeat reversed padStart padEnd` |
| array | `len push pop popFront insert remove removeAt clear sort sorted reverse reversed slice concat merge diff intersect union join indexOf contains count get sum any all map filter reduce forEach find some every permutations combinations product windows chunks enumerate cycle` |
| number / BigInt | `abs sign sqrt pow floor ceil round sin cos tan min max clamp lerp mod divmod toBase gcd lcm digits` |
| Map | `get set remove keys values len sorted` |
| Set | `add remove has size isEmpty clear values union intersect diff sum any all` |
| Counter | `add get mostCommon leastCommon entries size isEmpty clear` |
| Stack, Queue | `push pop peek size isEmpty clear len` |
| Deque | `pushFront pushBack popFront popBack peekFront peekBack size isEmpty clear len` |
| PriorityQueue | `push(v, priority) pop peek size isEmpty clear len` |
| Point | `x y z manhattan distance inRect neighbors4 neighbors8` |
| Grid | `width height diags get set inBounds find points count visit neighbors n4 n8 map copy rows columns len transpose rotateCW rotateCCW reach path dijkstra trace` (+ display members) |
| Regex | `test match groups findAll replace split` |
| iterator | `map filter take skip takeWhile skipWhile enumerate windows chunks zip chain toArray count first last find contains any all sum min max reduce forEach` |
| Task / Chan | `join` / `send recv close len` |
