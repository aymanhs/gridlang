# GridLang cookbook

Short, runnable recipes, mostly Advent-of-Code style. Reference: [language](language.md), [stdlib](stdlib.md), [graphics](graphics.md).

1. [Transform data](#transform-data)
2. [Parse input lines](#parse-input-lines)
3. [Parse an input grid](#parse-an-input-grid)
4. [Parse text with regex](#parse-text-with-regex)
5. [Shortest path on a grid](#shortest-path-on-a-grid)
6. [Weighted path on a grid](#weighted-path-on-a-grid)
7. [Memoised recursion](#memoised-recursion)
8. [Count and rank](#count-and-rank)
9. [Points as keys](#points-as-keys)
10. [Stacks, queues, priorities](#stacks-queues-priorities)
11. [Tasks and channels](#tasks-and-channels)
12. [Checkerboard, animation, voxels](#checkerboard-animation-voxels)

## Transform data

Goal: filter, map and reduce an array; pull numbers and words out of strings.
Reference: [array methods](stdlib.md#arrays), [iterators](stdlib.md#iterators).

```grid
var values = [1, 2, 3, 4, 5]
var evens = values.filter(func(n) { return n % 2 == 0 })
var squares = evens.map(func(n) { return n * n })
print(squares)                                           # [4, 16]
print(squares.reduce(func(sum, n) { return sum + n }, 0))  # 20
print(values.sum(), values.max())                        # 15 5
print(zip(values, squares))                              # [[1, 4], [2, 16]]
print("a 1 b -22".ints(), " x  y ".words())              # [1, -22] [x, y]
```

## Parse input lines

Goal: read two columns of numbers and combine them.
Reference: [input data](stdlib.md#input).

```text
3   4
4   3
2   5
```

```grid norun
var left = []
var right = []
for line in input.lines() {
    var n = line.ints()
    left.push(n[0])
    right.push(n[1])
}
var a = left.sorted()
var b = right.sorted()
var total = 0
for i in range(a.len()) { total += (a[i] - b[i]).abs() }
print(total)  # 3
```

`input.lines(int)` converts every line; `input.text()` is the raw string.

## Parse an input grid

Goal: load a digit map and scan it.
Reference: [Grid](stdlib.md#grid), [input data](stdlib.md#input).

```text
2413
3205
1130
```

```grid norun
var g = input.grid("digit")          # input.grid() keeps characters
var best = 0
g.visit(func(x, y, v) { if v > best { best = v } })
print(best, g[1][2])                  # 5 0   (g[y][x])
print(g.width, g.height)              # 4 3
print(g.points(func(v) { return v == 0 }).len())  # 2
```

## Parse text with regex

Goal: extract fields from a line.
Reference: [regular expressions](stdlib.md#regex).

```grid
var kv = r"(?<key>\w+)=(?<value>\d+)".groups("width=40")
print(kv.key, int(kv.value) + 2)                 # width 42
var move = r"move (\d+) from (\d+)".groups("move 3 from 7")
print(move.map(int))                             # [3, 7]
print(r"\d+".findAll("a1 b22 c333").map(int))   # [1, 22, 333]
print(r"\s+".split("a  b   c"))                  # [a, b, c]
```

`groups` returns `null` when nothing matches, so `if m { ... }` guards it.

## Shortest path on a grid

Goal: fewest steps from `S` to `E` around walls, plus flood fill and neighbours.
Reference: [grid helpers](stdlib.md#grid), [search](stdlib.md#search).

```grid
var g = Grid([
    "S..#....",
    ".#.#.##.",
    ".#...#..",
    ".####.#.",
    "......#E"
].map(func(row) { return row.split("") }))
var start = g.find(func(c) { return c == "S" })      # [x, y]
var route = g.path(Point(start[0], start[1]), func(c) { return c == "E" }, "#")
print(route.len() - 1)                  # 15
print(route[0], route[-1])              # Point(0, 0) Point(7, 4)

var steps = g.reach(Point(0, 0), "#")   # Map Point -> steps
print(steps.len(), steps[Point(7, 4)])  # 27 15
print(g.n4(Point(0, 0)))                # [Point(1, 0), Point(0, 1)]
print(g.points("#").len())              # 13
```

For non-grid state spaces use `search.path`, `search.reach` and `search.walk`.

## Weighted path on a grid

Goal: cheapest cost where entering a cell costs its value.
Reference: [search](stdlib.md#search).

```grid
var cost = Grid([[1, 1, 9], [9, 1, 9], [9, 1, 1]])
var d = cost.dijkstra(Point(0, 0), func(c) { return c }, Point(2, 2))
print(d[Point(2, 2)])  # 4

# the same over arbitrary states: next returns [state, cost] pairs
var line = search.dijkstra([0], func(n) {
    return n < 5 ? [[n + 1, 2], [n + 2, 3]] : []
}, 5)
print(line[5])         # 8
```

## Memoised recursion

Goal: cache results in a `Map`.
Reference: [maps](language.md#maps).

```grid
var memo = Map()
func ways(n) {
    if n <= 1 { return 1 }
    if n in memo { return memo[n] }
    var r = ways(n - 1) + ways(n - 2)
    memo[n] = r
    return r
}
print(ways(50))  # 20365011074
```

## Count and rank

Goal: tally values and list the most common.
Reference: [Counter](stdlib.md#counter), [collections](stdlib.md#stack-queue-deque-priorityqueue).

```grid
var counts = Counter()
for w in "a b a c b a".words() { counts.add(w) }
print(counts["a"], counts["zzz"])   # 3 0
print(counts.mostCommon(2))         # [[a, 3], [b, 2]]
print(counts.leastCommon(1))        # [[c, 1]]
for w, n in counts { print(w, n) }  # first-added order: a 3, b 2, c 1
```

## Points as keys

Goal: visited sets and per-cell tables keyed by coordinates.
Reference: [Point](stdlib.md#point) and [Set](stdlib.md#set).

```grid
var seen = Set()
seen.add(Point(2, 3))
print(Point(2, 3) in seen)   # true

var dist = Map([], 0)        # default value 0
dist[Point(2, 3)] += 1
dist[Point(2, 3)] += 1
print(dist[Point(2, 3)])     # 2
print(Point(2, 3).z)         # 0

var byArray = Set([[1, 2]])  # arrays compare by contents
print([1, 2] in byArray)     # true
```

## Stacks, queues, priorities

Goal: pick the right worklist.
Reference: [collections](stdlib.md#stack-queue-deque-priorityqueue).

```grid
var stack = Stack()
stack.push(1)
stack.push(2)
print(stack.pop())            # 2   last in, first out

var queue = Queue()
queue.push(1)
queue.push(2)
print(queue.pop())            # 1   first in, first out

var todo = PriorityQueue()
todo.push("later", 10)
todo.push("now", 1)
print(todo.pop())             # now   lowest priority first

var dq = Deque()
dq.pushBack(1)
dq.pushFront(0)
print(dq.popBack(), dq.popFront())  # 1 0
```

`pop()` on an empty collection returns `null`; `isEmpty()` and `len()` are available on all.

## Tasks and channels

Goal: run pure work in parallel, or pipeline stages over channels.
Reference: [tasks](stdlib.md#task-and-chan).

```grid
func square(n) { return n * n }
var tasks = [1, 2, 3, 4].map(func(n) { return task.spawn(square, n) })
print(tasks.map(func(t) { return t.join() }))  # [1, 4, 9, 16]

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
print(got)                                      # [2, 4, 6, 8]
```

A task sees only builtins and top-level functions: pass data as arguments.

## Checkerboard, animation, voxels

Goal: draw cells, animate one, stack voxels.
Reference: [graphics](graphics.md).

```grid
gfx.canvas.init([8, 8], 30)
for row in range(8) {
    for col in range(8) {
        gfx.canvas.cell(row, col, (row + col) % 2 == 0 ? "#4ec9b0" : "#ce9178")
    }
}

func frame(t) {
    if t >= 1 { return false }              # returning false stops the animation
    gfx.canvas.clear()
    gfx.canvas.cell(2, (t * 6).floor() % 8, "#4ec9b0")
}
gfx.anim.run(frame)

gfx.voxel.init(7, 10)
for y in range(5) {
    gfx.voxel.set(0, y, 0, gfx.hsl(y * 60, 80, 60))
}
```

`gfx.canvas.cell` takes row, column; `Grid` uses `(x, y)`.
