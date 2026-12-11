# GridLang language

Reference for the language itself: values, scope, operators, control flow, exact integers. Library functions and
methods are in [stdlib.md](stdlib.md), graphics in [graphics.md](graphics.md), recipes in [cookbook.md](cookbook.md).

Contents: [Values and types](#values-and-types) | [Variables and scope](#variables-and-scope) |
[Newlines](#newlines-and-statements) | [Strings and f-strings](#strings-and-f-strings) | [Arrays](#arrays) |
[Maps](#maps) | [Arrays as keys](#arrays-as-keys-and-array-comparison) | [Functions](#functions) |
[Operators](#operators) | [Control flow](#control-flow) | [Destructuring](#destructuring) |
[Exact integers](#exact-integers-and-math) | [Imports](#imports) | [Naming](#naming) |
[Design decisions](#design-decisions)

## Values and types

```grid
var n = 10
var name = "GridLang"
var flag = true
var nothing = null
var later                    # declared, value null
print(str(1) + "1")          # 11: convert explicitly
print(1 == 1.0, 1 == "1")    # true false
```

- Types: number, BigInt (`1L`), string, boolean, `null`, array, map, `Point`, `Set`, `Grid`, function, and the other
  built-in types in [stdlib.md](stdlib.md).
- Falsey: `false`, `null`, `0`, `0L`, `""`. Everything else is truthy, including `"0"` and empty arrays and maps.
- There is no `undefined`. A missing map key reads as `null`; an out-of-range array, string or Grid-row read or write
  is an `IndexError`. Use `.get(i)` / `.get(i, default)` / `?? default` when a miss is expected.
- **No implicit conversions.** `+` is number+number, string+string or array+array. `- * / % // **` need numbers.
  `< > <= >=` compare number/number, string/string, array/array or Point/Point. Anything else is a `TypeError`.
  `==` never converts. Builtins that take a number reject strings and `null` the same way.

```grid error TypeError
print("5" + 1)
```

```grid error TypeError
print(null + 1)
```

```grid error TypeError
print("a" < 1)
```

```grid error TypeError
print(-"3")
```

- Convert with `str()`, `int()`, `float()`, `bigint()` or an f-string.

## Variables and scope

```grid
var x = 1
x = 2                        # update
var a, b = 1, 2              # several at once
var [c, d] = [3, 4]          # destructuring declaration
if true {
    var inner = 5            # scope is the function, not the block
}
print(inner)                 # 5
var outer = "global"
func shadow() { var outer = "local" }
func update() { outer = "changed" }
shadow()
print(outer)                 # global: var made a new local
update()
print(outer)                 # changed: plain = updates the outer variable
```

```grid error NameError
y = 1
```

```grid error already declared
var z = 1
var z = 2
```

- `var` declares. A bare `x = ...` only updates an existing variable; an undeclared name is a compile-time
  `NameError`, so a typo (`totl = 5`) is an error, not a new variable. Undefined names fail at compile time even in
  code that never runs.
- Parameters, `for` variables and `func` names are implicitly declared.
- Scope is the function, or the whole script at top level. It is not the block: a `var` inside an `if` or `for` is
  visible after it (like JavaScript `var`). This is intentional.
- A `var` inside a function shadows a same-named outer variable; plain `=` updates the outer one.
- `var x` with no initializer declares `x` as `null`.
- Declaring a name twice in the same scope is an error (`var x` after a parameter, a `for` variable, a `func` or another
  `var` of the same name): assign without `var` to update it.
- Built-in namespaces (`math`, `search`, `input`, ...) are read-only: assigning to them is an error.

## Newlines and statements

```grid
var total = 1 +
    2 +
    3
var items = [
    1,
    2,
]
var text = "a b".
    upper()
print(total, items, text)    # 6 [1, 2] A B
var p = 1; var q = 2
print(p + q)                 # 3
```

Go-style semicolon insertion.

- A newline ends a statement after an identifier, literal, `)`, `]`, `}`, `true`, `false`, `null`, `return`,
  `break` or `continue`.
- To continue an expression, end the line with an operator, `.` or `,`.
- A line starting with `.`, `+`, `and`, `or` or `?` starts a new statement, which is a syntax error.
- `;` also separates statements.

## Strings and f-strings

```grid
var name = "Alice"
var age = 30
var person = {name: "Bob", score: 100}
var xs = [10, 20, 30]
print(f"Hello {name}, you are {age}")             # Hello Alice, you are 30
print(f"{person.name}: {person.score}")           # Bob: 100
print(f"{xs[0]} {xs[-1]} {xs.len()} {name.upper()}")   # 10 30 3 ALICE
print(f"{xs[0] + 1} {xs.len() > 2 ? "many" : "few"}")  # 11 many
print(f"Use {{braces}} literally")                # Use {braces} literally
print(f'single {name}')
print("héllo".len(), "héllo"[1])                  # 5 é
```

- Strings index and slice by code point, not by byte.
- f-strings: `f"..."` or `f'...'`, no space between `f` and the quote, `{expr}` (not `${expr}`), `{{` / `}}` for
  literal braces. Any expression is allowed inside `{}`.
- No format specs: `f"{x:5}"` is a `SyntaxError`. Use string methods (see [stdlib.md](stdlib.md)).
- Names inside an f-string are checked at compile time: `f"{nope}"` is a `NameError` even if never run.
- Regular expressions use Go RE2 syntax: no lookahead, no backreferences.
- `chr(n)` makes a character, `s.ord()` gives the code point of a one-character string.

## Arrays

```grid
var arr = [1, 2, 3, 4, 5]
var matrix = [[1, 2], [3, 4]]
matrix[1][0] = 99
arr[0] += 5
print(arr[0], arr[-1], matrix)   # 6 5 [[1, 2], [99, 4]]
print(arr.get(9), arr.get(9, 0)) # null 0
print([1, 2] + [3])              # [1, 2, 3]
```

```grid error IndexError
var arr = [1]
print(arr[9])
```

- Out-of-range reads and writes (`arr[9]`, `arr[9] = 1`) are `IndexError`. Use `.get(i[, default])` or `push()`.
- Negative indexes count from the end.
- Array methods are in [stdlib.md](stdlib.md).

## Maps

```grid
var person = {name: "John", age: 30}
print(person.name, person["age"])   # John 30
person.age = 31
person["city"] = "NYC"
var m = {"a": 1, "b": null}
print("b" in m, "c" in m)           # true false
print(m["b"], m["c"])               # null null
print(person.remove("city"))        # true
```

- Keys may be written bare (`name:`) or quoted. Access with `.key` or `["key"]`.
- A missing key reads as `null`. `key in map` tests existence (a key may hold `null`); `m.remove(key)` returns `true`
  if the key existed, even with a `null` value (a real key named `remove` wins over the method).
- Indexing or reading a member of `null`, a number or a boolean is an error (`Cannot index object`), unlike a
  missing map key.
- Maps keep insertion order. `for k, v in map`, `keys()` and `values()` follow it. Updating an existing key keeps its
  position; a removed key reinserted goes to the end. Avoid adding or removing keys while iterating.

```grid
var scores = {pear: 2, apple: 4}
scores.pear = 3
scores.plum = 1
for fruit, score in scores {
    print(fruit, score)   # pear 3, apple 4, plum 1
}
```

### Maps with defaults

```grid
var counts = Map([], 0)
print("apple" in counts)    # false: checking existence does not insert
counts["apple"] += 1        # the read creates apple with 0, then increments
print(counts.apple)         # 1
var groups = Map([], func(key) { return [] })
groups["fruit"].push("apple")
groups["fruit"].push("pear")
print(groups["fruit"])      # [apple, pear]
```

- `Map(pairs, default)` stores the default when a missing key is read. `[]` for `pairs` starts empty. Existing keys,
  including ones holding `null`, are never replaced by the default.
- A function default is a factory: it receives the missing key and runs once when the key is first read.
- A non-function default is reused as-is. For arrays or maps use a factory, or one value is shared by all keys.
- Bracket access, dot access and f-string property access create missing entries. `key in map` never does.
- Removing a key and reading it again creates a new default. If a factory fails, the error propagates and the key is
  not inserted (changes made by the factory itself remain).
- `Map()` and `Map(pairs)` have ordinary missing-key behavior. `Map(pairs)` takes exactly two-element `[key, value]`
  arrays; duplicate keys keep their first position with the last value. It is a shallow copy.

### Sorting maps

```grid
var scores = {pear: 10, apple: 2, plum: 2}
print(scores.sorted())   # [[apple, 2], [pear, 10], [plum, 2]]
var byValue = scores.sorted(func(a, b) { return a[1] - b[1] })
print(byValue)           # [[apple, 2], [plum, 2], [pear, 10]]
print(Map(byValue))      # {apple: 2, plum: 2, pear: 10}
```

- `map.sorted([comparator])` returns a new array of `[key, value]` pairs ordered by key; the map is unchanged.
- Without a comparator, keys must be all finite numbers/BigInts (numeric order) or all strings (code-unit order).
  A comparator receives two pairs and returns a finite number or BigInt. Ties keep insertion order.
- The pairs are new arrays; keys and values are shared references.
- `array.sorted([comparator])` also returns a new array. Without a comparator it orders naturally: numbers and
  BigInts numerically, arrays element by element, Points by x then y then z, everything else by string value (code
  unit). NaN sorts last.

## Arrays as keys and array comparison

```grid
var seen = Set()
var x = 1
var y = 2
seen.add([x, y, "N"])           # (x, y, heading) state
print([x, y, "N"] in seen)      # true: a different array with equal contents
var m = {}
m[[1, [2, 3]]] = "v"            # nested arrays work
print(m[[1, [2, 3]]])           # v
print([9, 2] < [11, 1], [1, 2] < [1, 2, 0], [1, 2] == [1, 2])   # true true true
```

- Arrays compare by contents (recursively) as keys of maps, default maps, sets and counters, and as `search.reach`
  states. Composite state needs no string keys.
- Elements follow scalar key rules: `1`, `1.0` and `1L` match; `"1"` and `1` do not; Points compare by coordinates;
  maps, sets and functions inside an array compare by identity.
- The key is snapshotted when the entry is created; mutating the array afterwards does not corrupt the collection.
  A cyclic array cannot be a key (error).
- `==` / `!=` are element-wise; `in`, `indexOf`, `count` and `remove` use that equality.
- `< <= > >=` order arrays lexicographically (numbers numerically, strings by code unit). A proper prefix is smaller.
  Use this for tuple ties such as `[dist, y, x]`.
- Points and Grids: see [stdlib.md](stdlib.md). `grid[p]` with a Point reads `grid.get(p)` (null out of bounds);
  `grid[p] = v` is `grid.set(p, v)` (error out of bounds).

## Functions

```grid
func add(a, b) {
    return a + b
}
func factorial(n) {
    if n <= 1 { return 1 }
    return n * factorial(n - 1)
}
var f = func(x) { return x * 2 }
print(f(5))                                       # 10
print(func(a, b) { return a + b }(3, 4))          # 7
func apply(fn, x) { return fn(x) }
print(apply(func(n) { return n * 3 }, 5))         # 15
func multiplier(factor) {
    return func(x) { return x * factor }
}
var times3 = multiplier(3)
print(times3(10))                                 # 30
print(add(1, 2), factorial(5))                    # 3 120
```

- `func name(params) { ... }` declares a function; `func(params) { ... }` is an anonymous function (closure over
  its enclosing scope).
- A function with no `return` returns `null`.
- Functions are values: assign, pass and return them. They compare by identity.

## Operators

```grid
var n = 0
n += 5; n -= 3; n *= 2; n /= 4; n %= 4   # compound assignment: += -= *= /= //= %=
print(n)                                  # 1
var arr = [10, 20]
arr[0] += 5
var obj = {x: 10}
obj.x /= 2
print(arr, obj)                           # [15, 20] {x: 5}
print(7 // 2, 7 % 3, 2 ** 10)             # 3 1 1024
```

Compound assignment works on variables, array elements and map properties.

### Bitwise operators and literals

`& | ^ ~ << >>` and the compound forms `&= |= ^= <<= >>=` work on integers of any size (two's complement, like Python;
results outside the safe-integer range become BigInts). Precedence is Python's: `+ -` bind tighter than shifts, then `&`,
then `^`, then `|`, then the comparisons, so `x & 1 == 0` means `(x & 1) == 0`. Literals: `0xff`, `0b1010`; add `L` for a
BigInt (`0xffL`). `hash.md5(s)` is in [stdlib.md](stdlib.md#hash).

```grid
print(0xff, 0b1010, 5 & 3, 5 | 3, 5 ^ 3, ~5)   # 255 10 1 7 6 -6
print(1 << 40, -8 >> 1, 1 << 70)               # 1099511627776 -4 1180591620717411303424
var x = 6
print(x & 1 == 0, 5 + 3 << 1)                  # true 16
```

### Membership: `in`, `not in`

```grid
var config = {"debug": true}
print("debug" in config)        # key in map
print(7 in [2, 3, 5, 7])        # element in array
print("world" in "hello world") # substring in string
print("admin" not in config)    # true
```

### Ternary `? :`

```grid
var age = 20
var status = age >= 18 ? "adult" : "minor"
var score = 85
var grade = score >= 90 ? "A" : score >= 80 ? "B" : "C"
print(status, grade)            # adult B
```

### Elvis `?:`, null-coalescing `??`, `??=`, optional chaining `?.`

```grid
var zero = 0
print(zero ?? 5)                # 0: ?? falls back only for null
print(zero ?: 5)                # 5: ?: falls back for any falsey value
var m = {"a": 1, "b": null}
print(m["a"] ?: 100, m["b"] ?: 100, m["c"] ?: 100)   # 1 100 100
var cfg = {}
cfg.items ??= []                # assign only if null/missing
cfg["k"] ??= 0
var s = null
print(s?.len())                 # null
print(s?.a.b.c)                 # null: the rest of the chain is skipped
print(cfg?.items?.len() ?? 0)   # 0
var arr = [7]
var fn = func(x) { return x + 1 }
print(arr?.[0], fn?.(3))        # 7 4: optional index / call
```

- `a ?: b` returns `a` if truthy, otherwise `b`. `a ?? b` returns `a` unless it is `null`.
- `?.` yields `null` instead of an error when the left side is null, and skips the rest of the chain.
- `in` tests key existence; `m["c"] == null` cannot tell a missing key from a `null` value (and on a map with a
  default, reading creates the key).

## Control flow

```grid
var x = 7
if x > 10 {
    print("big")
} elsif x > 5 {
    print("medium")
} else {
    print("small")
}
for i in range(3) { print(i) }
for item in [1, 2, 3] { print(item) }
for i, v in ["a", "b"] { print(i, v) }          # 0 a, 1 b
for k, v in {x: 10, y: 20} { print(k, v) }      # x 10, y 20
var w = 1
while w < 100 { w *= 2 }
print(w)                                        # 128
for i in range(100) {
    if i > 10 { break }
    if i % 2 == 0 { continue }
    print(i)
}
```

- Conditions need no parentheses; bodies always use braces. The keyword is `elsif`.
- `for v in x` iterates arrays, strings, maps (keys), ranges and iterables; `for i, v in array` enumerates;
  `for k, v in map` gives key and value.
- `break` leaves the loop, `continue` skips to the next iteration.
- Loop variables are implicitly declared.

## Destructuring

```grid
var a, b, c = [1, 2, 3]
a, b = b, a                    # swap: right side may be a list
print(a, b, c)                 # 2 1 3
[a, b] = [3, 4]                # bracket form
func getCoords() { return [10, 20] }
var x, y = getCoords()
var grid = Grid([[".", "S"], [".", "."]])
x, y = grid.find(func(v) { return v == "S" })
print(f"Found at ({x}, {y})")  # Found at (1, 0)
a, b, c = [1, 2]              # fewer values: the rest become null
print(c)                       # null
```

- Targets must already be declared unless written with `var`.
- With fewer values than targets, the remaining targets are `null`.

## Exact integers and math

```grid
var large = 9007199254740993L
print(large + 2)                       # 9007199254740995
print(bigint("12345678901234567890"))
print(math.gcd(84, 30))                # 6
print(math.modPow(2L, 100, 13))        # 3
print(math.choose(100L, 3))            # 161700
print(1 == 1L, int(5L), float(5L))     # true 5 5
```

- Ordinary numbers are floating point. A trailing `L` makes an exact BigInt; `bigint(value)` accepts a decimal
  string, a safe integer number or a BigInt.
- `+ - * / // % **` and the compound assignments work with BigInts. A mixed operand must be a safe whole number
  (magnitude at most `9007199254740991`) and is promoted; fractional or unsafe mixed operands are errors.
- BigInt division truncates toward zero, the remainder takes the dividend's sign, and division by zero or a negative
  BigInt exponent is an error. BigInt operations stay exact and return a BigInt.
- `str` and printing show the digits without `L`. `int(bigint)` works only in the safe range; `float(bigint)` may
  lose precision. `abs`, `pow`, `min`, `max` and `range` support BigInts; other numeric functions take ordinary numbers.
- `0L` is falsey. Comparisons work across numeric types; `1` and `1L` are the same map key, set element or array
  member. The first representation inserted as a key is kept on update.
- `math` helpers (`gcd`, `lcm`, `modPow`, `modInverse`, `isPrime`, `primes`, `isqrt`, `factorial`, `choose`) are
  listed in [stdlib.md](stdlib.md). They accept BigInts or safe integers and return a BigInt if any input is a BigInt
  or the exact result exceeds the safe range, otherwise an ordinary number.

## Imports

```grid norun
import "lib/helpers.grid"     # path relative to the importing file
print(helper(3))
```

- `import "file"` is top level only and CLI only (not available in the browser).
- It splices the file's statements into the importer's global scope: its functions and globals become the
  importer's. Each path is included once; repeats are no-ops.
- Imports inside an imported file resolve relative to that file. A cycle is an `ImportError`. Imports are resolved
  before anything runs, so a missing file fails fast. Error line numbers from imported code refer to the imported file.
- There is no module namespacing: a global in an imported file overwrites a same-named global.

## Naming

- One spelling only: `elsif` (no `elif`), `.len()` (no `.length`), `chr` / `.ord()`, no underscores in built-in names.
- Style for user code: lowerCamel for variables and functions, PascalCase for types (`Set`, `Grid`, `Point`).

## Design decisions

- **Go-style newlines.** No statement terminators to type, and the continuation rule is mechanical: end a line with
  an operator, `.` or `,` to continue. A leading-operator style would be ambiguous, so it is a syntax error instead.
- **`var` with function scope.** Declaration is explicit so a typo in an assignment is a compile-time `NameError`
  rather than a silent new variable. Scope is the function, not the block, matching JavaScript `var`: simple to
  state, and a value computed inside a loop or `if` stays usable afterwards, which suits short puzzle scripts.
- **No implicit conversions.** `"5" + 1` is an error, not `"51"` or `6`. Mixed-type surprises become loud failures;
  conversion is always visible (`str`, `int`, `float`, `bigint`, f-strings). `==` never converts either.
- **No `undefined`; reads out of range fail.** One null value, and `IndexError` for bad indexes. A soft read is
  spelled out (`.get(i, default)`, `??`).
- **One spelling for everything.** Each concept has one name: no aliases, no JS-compatibility names, no
  underscores. Multi-word names are lowerCamel (`isPrime`, `startsWith`), types are PascalCase. Prefer one word; the
  namespace carries the prefix.
- **Few globals, the rest namespaced.** Only the core functions (`print`, `assert`, `range`, `min`, `max`, `abs`,
  `zip`, `iterate`, `str`, `int`, `float`, `bool`, `bigint`, `chr`) and type constructors float; everything else is a
  method on its receiver or lives in a namespace (`math`, `search`, `hash`, `gfx`, `ui`, `input`, `file`, `time`,
  `rand`, `task`, `debug`).
- **Namespaces are pre-bound and read-only.** They are always available with no `import`, behave identically in the
  CLI and the browser, and cannot be assigned to or shadowed by accident. User modules can later become the same
  kind of object. This replaced the old per-name protection list.
- **Number methods stay methods.** `x.sqrt()`, `x.abs()` have a natural receiver, so `math` holds only functions
  without one (plus constants).
- **One interpreter.** The browser runs the same Go interpreter compiled to WebAssembly, so semantics cannot differ
  between CLI and browser.
