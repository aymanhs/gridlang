package main

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Value is any GridLang value:
//
//	nil -> null, Undef -> undefined, bool, float64, *big.Int (BigInt), string,
//	*Array, *Map, *Point, *Set, *Counter, *Stack, *Queue, *Deque, *PQ,
//	*Regex, *Grid, *Func (user function), *Builtin (native function).
type Value = any

type undefinedT struct{}

var Undef Value = undefinedT{}

type Array struct{ A []Value }

func newArr(a []Value) *Array { return &Array{A: a} }

type Point struct {
	X, Y, Z float64
	HasZ    bool
}

type Func struct {
	Name  string
	Proto *Proto
	Scope *Scope
}

type Builtin struct {
	Name string
	Fn   func(in *Interp, args []Value) Value
}

func isCallable(v Value) bool {
	switch v.(type) {
	case *Func, *Builtin:
		return true
	}
	return false
}

func arg(args []Value, i int) Value {
	if i < len(args) {
		return args[i]
	}
	return Undef
}

// ---- type tests ----

func isNullish(v Value) bool { return v == nil || v == Undef }

func isUndef(v Value) bool { _, ok := v.(undefinedT); return ok }

func isSafeInt(f float64) bool {
	return f == math.Trunc(f) && math.Abs(f) <= 9007199254740991
}

func isNum(v Value) bool { _, ok := v.(float64); return ok }

// ---- truthiness / equality ----

func truthy(v Value) bool {
	switch x := v.(type) {
	case nil:
		return false
	case undefinedT:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case *big.Int:
		return x.Sign() != 0
	case string:
		return x != ""
	}
	return true
}

func equalValues(a, b Value) bool {
	switch x := a.(type) {
	case float64:
		switch y := b.(type) {
		case float64:
			return x == y
		case *big.Int:
			return bigEqFloat(y, x)
		}
		return false
	case *big.Int:
		switch y := b.(type) {
		case float64:
			return bigEqFloat(x, y)
		case *big.Int:
			return x.Cmp(y) == 0
		}
		return false
	case *Point:
		y, ok := b.(*Point)
		return ok && x.X == y.X && x.Y == y.Y && x.Z == y.Z
	case string:
		y, ok := b.(string)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case nil:
		return b == nil
	case undefinedT:
		return isUndef(b)
	case *Array: // element-wise, recursively (same as arrays used as Map/Set keys)
		y, ok := b.(*Array)
		return ok && equalArrays(x, y, 0)
	}
	return a == b // reference identity
}

const maxCmpDepth = 64

func equalArrays(x, y *Array, depth int) bool {
	if x == y {
		return true
	}
	if len(x.A) != len(y.A) {
		return false
	}
	if depth > maxCmpDepth {
		throwf("Array comparison is nested too deeply (cyclic array?)")
	}
	for i, e := range x.A {
		if ea, ok := e.(*Array); ok {
			fa, ok := y.A[i].(*Array)
			if !ok || !equalArrays(ea, fa, depth+1) {
				return false
			}
		} else if !equalValues(e, y.A[i]) {
			return false
		}
	}
	return true
}

// cmpArrays orders two arrays lexicographically, element by element with the
// same relational rules as scalars (numbers numerically, strings by code unit);
// a proper prefix is smaller. ok=false when two elements are incomparable (NaN).
func cmpArrays(x, y *Array, depth int) (lt, gt, ok bool) {
	if depth > maxCmpDepth {
		throwf("Array comparison is nested too deeply (cyclic array?)")
	}
	for i := 0; i < len(x.A) && i < len(y.A); i++ {
		if equalValues(x.A[i], y.A[i]) {
			continue
		}
		return cmpValuesD(x.A[i], y.A[i], depth+1)
	}
	return len(x.A) < len(y.A), len(x.A) > len(y.A), true
}

func bigEqFloat(b *big.Int, f float64) bool {
	if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
		return false
	}
	bf, _ := new(big.Float).SetInt(b).Float64()
	_ = bf
	return new(big.Float).SetInt(b).Cmp(big.NewFloat(f)) == 0
}

// ---- conversions ----

func numStr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e21 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	neg := f < 0
	if neg {
		f = -f
	}
	s := strconv.FormatFloat(f, 'e', -1, 64) // d.ddde+XX
	ei := strings.IndexByte(s, 'e')
	mant, expS := s[:ei], s[ei+1:]
	exp, _ := strconv.Atoi(expS)
	digits := strings.Replace(mant, ".", "", 1)
	k := len(digits)
	n := exp + 1
	var out string
	switch {
	case k <= n && n <= 21:
		out = digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		out = digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		out = "0." + strings.Repeat("0", -n) + digits
	default:
		e := n - 1
		sign := "+"
		if e < 0 {
			sign = "-"
			e = -e
		}
		if k == 1 {
			out = digits + "e" + sign + strconv.Itoa(e)
		} else {
			out = digits[:1] + "." + digits[1:] + "e" + sign + strconv.Itoa(e)
		}
	}
	if neg {
		return "-" + out
	}
	return out
}

// jsString mimics JS String(v) coercion.
func jsString(v Value) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case undefinedT:
		return "undefined"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return numStr(x)
	case *big.Int:
		return x.String()
	case string:
		return x
	case *Array:
		parts := make([]string, len(x.A))
		for i, e := range x.A {
			if isNullish(e) {
				parts[i] = ""
			} else {
				parts[i] = jsString(e)
			}
		}
		return strings.Join(parts, ",")
	case *Grid:
		return jsString(&Array{A: x.Data})
	case *Iter:
		return "[object Iterator]"
	case *Map:
		return "[object Map]"
	case *Point:
		return x.String()
	case *Regex:
		return x.String()
	case *Func, *Builtin:
		return "<function>"
	}
	return "[object Object]"
}

func (p *Point) String() string {
	if p.HasZ {
		return "Point(" + numStr(p.X) + ", " + numStr(p.Y) + ", " + numStr(p.Z) + ")"
	}
	return "Point(" + numStr(p.X) + ", " + numStr(p.Y) + ")"
}

// toStr is the interpreter's print/str formatting (Interpreter.toString in JS).
func toStr(v Value) string {
	switch x := v.(type) {
	case *Set:
		vals := x.Values()
		parts := make([]string, len(vals))
		for i, e := range vals {
			parts[i] = toStr(e)
		}
		return "Set([" + strings.Join(parts, ", ") + "])"
	case *Array:
		parts := make([]string, len(x.A))
		for i, e := range x.A {
			parts[i] = toStr(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Stack:
		return "Stack(" + toStr(&Array{A: x.snapshot()}) + ")"
	case *Queue:
		return "Queue(" + toStr(&Array{A: x.snapshot()}) + ")"
	case *Deque:
		return "Deque(" + toStr(&Array{A: x.snapshot()}) + ")"
	case *PQ:
		return "PriorityQueue(" + toStr(&Array{A: x.snapshot()}) + ")"
	case *Counter:
		return "Counter(" + toStr(x.m) + ")"
	case *Grid:
		return toStr(&Array{A: x.Data})
	case *Iter:
		return "Iterator"
	case *Map:
		var parts []string
		x.Each(func(k, val Value) bool {
			parts = append(parts, jsString(k)+": "+toStr(val))
			return true
		})
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return jsString(v)
}

func parseJSNumber(s string) float64 {
	s = trimSpace(s)
	if s == "" {
		return 0
	}
	switch s {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		if n, err := strconv.ParseUint(s[2:], 16, 64); err == nil {
			return float64(n)
		}
		return math.NaN()
	}
	if strings.ContainsAny(s, "_xXnN") || strings.HasPrefix(strings.ToLower(strings.TrimLeft(s, "+-")), "inf") {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return f
		}
		return math.NaN()
	}
	return f
}

// toNum is the number a builtin argument must be: anything but a number is a TypeError (no coercion).
func toNum(v Value) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case undefinedT:
		return math.NaN()
	}
	throwf("TypeError: expected a number, got %s", typeLabel(v))
	return 0
}

func toInt(v Value) int {
	f := toNum(v)
	if math.IsNaN(f) {
		return 0
	}
	if f > 1e15 {
		return 1e15
	}
	if f < -1e15 {
		return -1e15
	}
	return int(f)
}

// jsParseInt mimics parseInt(s, 10).
func jsParseInt(s string) float64 {
	s = trimSpace(s)
	i := 0
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	st := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == st {
		return math.NaN()
	}
	f, _ := strconv.ParseFloat(s[st:i], 64)
	if neg {
		f = -f
	}
	return f
}

// jsParseFloat mimics parseFloat(s).
func jsParseFloat(s string) float64 {
	s = trimSpace(s)
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	if strings.HasPrefix(s[i:], "Infinity") {
		if s[0] == '-' {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	st := i
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return math.NaN()
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			i = k
		}
	}
	_ = st
	f, _ := strconv.ParseFloat(s[:i], 64)
	return f
}

// ---- BigInt helpers ----

func bigOperand(v Value) *big.Int {
	switch x := v.(type) {
	case *big.Int:
		return x
	case float64:
		if isSafeInt(x) {
			return big.NewInt(int64(x))
		}
	}
	throwf("BigInt arithmetic requires BigInts or safe integer numbers")
	return nil
}

func bigToFloat(b *big.Int) float64 {
	f, _ := new(big.Float).SetInt(b).Float64()
	return f
}

var maxSafe = big.NewInt(9007199254740991)
var minSafe = big.NewInt(-9007199254740991)

// ---- operators ----

func toPrim(v Value) Value {
	switch v.(type) {
	case *Array, *Map, *Point, *Regex, *Func, *Builtin, *Set, *Counter, *Stack, *Queue, *Deque, *PQ, *Grid:
		return jsString(v)
	}
	return v
}

func arith(op string, a, b Value) Value {
	switch x := a.(type) {
	case *Array: // array + array concatenates into a new array
		if y, ok := b.(*Array); ok && op == "+" {
			out := make([]Value, 0, len(x.A)+len(y.A))
			return &Array{A: append(append(out, x.A...), y.A...)}
		}
	case string:
		if y, ok := b.(string); ok && op == "+" {
			return x + y
		}
	}
	_, fa := a.(float64)
	_, fb := b.(float64)
	_, ba := a.(*big.Int)
	_, bb := b.(*big.Int)
	if !(fa || ba) || !(fb || bb) {
		throwf("TypeError: unsupported operand types for %s: %s and %s", op, typeLabel(a), typeLabel(b))
	}
	if ba || bb {
		x, y := bigOperand(a), bigOperand(b)
		r := new(big.Int)
		switch op {
		case "+":
			return r.Add(x, y)
		case "-":
			return r.Sub(x, y)
		case "*":
			return r.Mul(x, y)
		case "/":
			if y.Sign() == 0 {
				throwf("Division by zero")
			}
			return r.Quo(x, y)
		case "%":
			if y.Sign() == 0 {
				throwf("Division by zero")
			}
			return r.Rem(x, y)
		case "//":
			if y.Sign() == 0 {
				throwf("Division by zero")
			}
			m := new(big.Int)
			r.QuoRem(x, y, m)
			if m.Sign() != 0 && (m.Sign() < 0) != (y.Sign() < 0) {
				r.Sub(r, big.NewInt(1))
			}
			return r
		case "**":
			if y.Sign() < 0 {
				throwf("Exponent must be non-negative")
			}
			if !y.IsInt64() || y.Int64() > 10_000_000 {
				throwf("Maximum BigInt size exceeded")
			}
			return r.Exp(x, y, nil)
		}
	}
	x, y := a.(float64), b.(float64)
	switch op {
	case "+":
		return x + y
	case "-":
		return x - y
	case "*":
		return x * y
	case "/":
		return x / y
	case "%":
		return jsMod(x, y)
	case "//":
		return math.Floor(x / y)
	case "**":
		return jsPow(x, y)
	}
	throwf("Unknown arithmetic operator: %s", op)
	return nil
}

func jsMod(x, y float64) float64 {
	// Fast path: integer-valued operands (exact in int64), the common case.
	if xi, yi := int64(x), int64(y); float64(xi) == x && float64(yi) == y && yi != 0 &&
		x > -(1<<53) && x < 1<<53 && y > -(1<<53) && y < 1<<53 {
		r := float64(xi % yi)
		if r == 0 && x < 0 {
			return math.Copysign(0, -1)
		}
		return r
	}
	if y == 0 || math.IsInf(x, 0) || math.IsNaN(x) || math.IsNaN(y) {
		return math.NaN()
	}
	if math.IsInf(y, 0) {
		return x
	}
	return math.Mod(x, y)
}

func jsPow(x, y float64) float64 {
	if math.IsNaN(y) {
		return math.NaN()
	}
	if (x == 1 || x == -1) && math.IsInf(y, 0) {
		return math.NaN()
	}
	return math.Pow(x, y)
}

// compare implements JS relational comparison; returns (less, greater, comparable).
func cmpValues(a, b Value) (lt, gt, ok bool) { return cmpValuesD(a, b, 0) }

func cmpValuesD(a, b Value, depth int) (lt, gt, ok bool) {
	switch x := a.(type) {
	case *Array:
		if y, ok2 := b.(*Array); ok2 {
			return cmpArrays(x, y, depth)
		}
	case string:
		if y, ok2 := b.(string); ok2 {
			return x < y, x > y, true
		}
	case *Point:
		if y, ok2 := b.(*Point); ok2 {
			for _, d := range [3][2]float64{{x.X, y.X}, {x.Y, y.Y}, {x.Z, y.Z}} {
				if d[0] != d[1] {
					return d[0] < d[1], d[0] > d[1], true
				}
			}
			return false, false, true
		}
	}
	_, fa := a.(float64)
	_, fb := b.(float64)
	_, ba0 := a.(*big.Int)
	_, bb0 := b.(*big.Int)
	if !(fa || ba0) || !(fb || bb0) {
		throwf("TypeError: cannot compare %s with %s", typeLabel(a), typeLabel(b))
	}
	pa, pb := a, b
	ba, aBig := pa.(*big.Int)
	bb, bBig := pb.(*big.Int)
	switch {
	case aBig && bBig:
		c := ba.Cmp(bb)
		return c < 0, c > 0, true
	case aBig:
		y := toNum(pb)
		if math.IsNaN(y) {
			return false, false, false
		}
		c := new(big.Float).SetInt(ba).Cmp(big.NewFloat(clampInf(y)))
		if math.IsInf(y, 1) {
			c = -1
		} else if math.IsInf(y, -1) {
			c = 1
		}
		return c < 0, c > 0, true
	case bBig:
		x := toNum(pa)
		if math.IsNaN(x) {
			return false, false, false
		}
		c := big.NewFloat(clampInf(x)).Cmp(new(big.Float).SetInt(bb))
		if math.IsInf(x, 1) {
			c = 1
		} else if math.IsInf(x, -1) {
			c = -1
		}
		return c < 0, c > 0, true
	}
	x, y := pa.(float64), pb.(float64)
	if math.IsNaN(x) || math.IsNaN(y) {
		return false, false, false
	}
	return x < y, x > y, true
}

func clampInf(f float64) float64 {
	if math.IsInf(f, 0) {
		return 0
	}
	return f
}

func lessValues(a, b Value) bool { lt, _, _ := cmpValues(a, b); return lt }

func containsValue(arr []Value, v Value) bool {
	for _, e := range arr {
		if equalValues(e, v) {
			return true
		}
	}
	if f, ok := v.(float64); ok && math.IsNaN(f) {
		for _, e := range arr {
			if g, ok := e.(float64); ok && math.IsNaN(g) {
				return true
			}
		}
	}
	return false
}

func indexOfValue(arr []Value, v Value) int {
	for i, e := range arr {
		if equalValues(e, v) {
			return i
		}
	}
	return -1
}

// typeLabel names a value's type for error messages.
func typeLabel(v Value) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "bool"
	case float64:
		return "number"
	case *big.Int:
		return "bigint"
	case string:
		return "string"
	case *Array:
		return "array"
	case *Map:
		return "map"
	case *Point:
		return "point"
	case *Set:
		return "set"
	case *Grid:
		return "grid"
	case *Func, *Builtin:
		return "function"
	}
	return strings.ToLower(strings.TrimPrefix(fmt.Sprintf("%T", v), "*main."))
}
