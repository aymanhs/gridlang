package main

// AST -> bytecode compiler. Mirrors the JS compiler (js/bytecode.js) in spirit: a stack machine
// with jumps for control flow. Scoping follows the JS VM: one scope per function call (loops and
// blocks do not create scopes); assigning to a name that already exists in an enclosing scope
// updates it, otherwise it defines a local.
//
// Names are resolved statically where that is exact:
//   - params, and names assigned in a function that no enclosing scope can define -> local slot
//   - names read but never assigned in the function and not defined by an enclosing function -> global table
//   - everything else (shadow-or-update cases) -> dynamic name walk (opLoadName/opStoreName)

type op uint8

const (
	opConst op = iota // a=const
	opNull
	opTrue
	opFalse
	opLoadLocal   // a=slot
	opStoreLocal  // a=slot (pops)
	opLoadGlobal  // a=name id
	opStoreGlobal // a=name id (pops)
	opLoadName    // a=name id, b=own slot or -1
	opStoreName   // a=name id, b=own slot or -1 (pops)
	opStoreGuard  // a=name id: assignment to a protected builtin object (throws)
	opPop
	opDup
	opAdd
	opSub
	opMul
	opDiv
	opMod
	opFloorDiv
	opBAnd
	opBOr
	opBXor
	opShl
	opShr
	opBNot
	opPow
	opEq
	opNe
	opLt
	opLe
	opGt
	opGe
	opIn
	opNeg
	opNot
	opJump         // a=target
	opJumpIfFalse  // a=target (pops)
	opJumpIfFalseK // a=target; keeps value when jumping, pops otherwise
	opJumpIfTrueK
	opJumpIfNotNullK // a=target; keeps value when jumping (not null/undefined), pops otherwise
	opCall           // a=argc, b=const idx of callee name or -1
	opReturn
	opMakeFunc // a=proto idx
	opArray    // a=n
	opMap      // a=n pairs (key const strings pushed as values)
	opIndex
	opStoreIndex  // obj idx val -> val
	opGetMember   // a=const (string)
	opStoreMember // obj val -> val ; a=const (string)
	opToStr
	opConcat // a=n
	opRegex  // a=const pattern
	opGetIter
	opRangeIter // a=argc: callee and args on the stack (for i in range(...) without building the array)
	opForIter   // a=exit target; b=1 for two-var (pushes key then value)
	opUnpack    // a=n: array -> n values (first element on top)
	opHalt
	// fused binary ops (arithmetic/comparison only): left operand on the stack, right operand fetched inline.
	opBinK // a=const idx, b=binary op
	opBinL // a=local slot, b=binary op
	opBinG // a=name id (global), b=binary op
)

type instr struct {
	op   op
	a, b int32
}

// Proto is a compiled function (or the main chunk).
type Proto struct {
	name        string
	nparams     int
	code        []instr
	lines       []int32
	cols        []int32
	consts      []Value
	cs          []slot // consts as slots (built after compilation)
	protos      []*Proto
	nslots      int
	hasClosures bool    // creates nested functions (its Scope may be captured, so it is never recycled)
	slotNames   []int32 // name id per slot
}

type loopCtx struct {
	breaks, conts []int // jump instruction indexes to patch
	isFor         bool
}

type fnCtx struct {
	p        *Proto
	slots    map[string]int
	assigned map[string]bool // names declared in this function (params, var, for variables, func names)
	declared map[string]bool // same, in compile order: lets `var` reject a second declaration
	isMain   bool
	outer    *fnCtx
	loops    []*loopCtx
}

type compiler struct {
	in       *Interp
	globals  map[string]bool // names assigned at top level, plus builtins
	cur      *fnCtx
	fstr     int             // >0 while compiling an f-string expression
	fRefs    []fRef          // names used inside f-strings, checked once the whole program is compiled
	ctxs     []*fnCtx        // every function context (for the whole-program bound-name check)
	mainDecl map[string]bool // names declared at top level (plus nothing else): assignable from anywhere
}

type fRef struct {
	name string
	p    P
}

// compileProgram compiles a parsed program into a main Proto.
func (in *Interp) compileProgram(prog *Program) *Proto {
	c := &compiler{in: in, globals: map[string]bool{}, mainDecl: map[string]bool{}}
	for name := range in.nameIDs {
		if in.gtab[in.nameIDs[name]].v != unset {
			c.globals[name] = true // builtins already defined
		}
	}
	collectAssigned(prog.Body, c.mainDecl)
	for n := range c.mainDecl {
		c.globals[n] = true
	}
	main := &Proto{name: "<main>"}
	c.cur = &fnCtx{p: main, isMain: true, slots: map[string]int{}, assigned: map[string]bool{}}
	c.ctxs = append(c.ctxs, c.cur)
	for _, s := range prog.Body {
		c.stmt(s)
	}
	c.emit(opHalt, 0, 0, P{})
	c.checkFRefs()
	finishProto(main)
	in.growGlobals()
	return main
}

// checkFRefs is the compile-time check for f-strings: a name used inside `{...}` that is neither a builtin nor
// bound anywhere in the program (assignment, parameter, loop variable, function) is an error even if that code never runs.
func (c *compiler) checkFRefs() {
	for _, r := range c.fRefs {
		ok := c.globals[r.name]
		for _, f := range c.ctxs {
			if ok {
				break
			}
			ok = f.assigned[r.name] || f.isParam(r.name)
		}
		if !ok {
			throwAt(r.p.Line, r.p.Col, "NameError", "Undefined variable: %s (in f-string)", r.name)
		}
	}
}

// collectAssigned adds every name a block of statements assigns (not descending into functions).
func collectAssigned(body []Node, set map[string]bool) {
	for _, n := range body {
		collectAssignedNode(n, set)
	}
}

func collectAssignedNode(n Node, set map[string]bool) {
	switch s := n.(type) {
	case nil:
	case *Block:
		collectAssigned(s.Body, set)
	case *If:
		collectAssignedExpr(s.Cond, set)
		collectAssignedNode(s.Then, set)
		collectAssignedNode(s.Else, set)
	case *For:
		set[s.Var] = true
		if s.ValVar != "" {
			set[s.ValVar] = true
		}
		collectAssignedExpr(s.Iter, set)
		collectAssignedNode(s.Body, set)
	case *While:
		collectAssignedExpr(s.Cond, set)
		collectAssignedNode(s.Body, set)
	case *FuncDef:
		set[s.Name] = true
	case *Return:
		collectAssignedExpr(s.Value, set)
	case *ExprStmt:
		collectAssignedExpr(s.X, set)
	default:
		collectAssignedExpr(n, set)
	}
}

// collectAssignedExpr finds assignments nested inside expressions (assignment is an expression).
func collectAssignedExpr(n Node, set map[string]bool) {
	switch e := n.(type) {
	case nil, *Lit, *Ident, *RegexLit, *Break, *Continue, *FuncExpr, *Import:
	case *FStr:
		for _, p := range e.Parts {
			if p.IsVar {
				collectAssignedExpr(p.X, set)
			}
		}
	case *Assign:
		if e.Var {
			set[e.Target] = true
		}
		collectAssignedExpr(e.Value, set)
	case *MultiAssign:
		if e.Var {
			for _, t := range e.Targets {
				set[t] = true
			}
		}
		collectAssignedExpr(e.Value, set)
	case *IndexAssign:
		collectAssignedExpr(e.Obj, set)
		collectAssignedExpr(e.Index, set)
		collectAssignedExpr(e.Value, set)
	case *MemberAssign:
		collectAssignedExpr(e.Obj, set)
		collectAssignedExpr(e.Value, set)
	case *Ternary:
		collectAssignedExpr(e.Cond, set)
		collectAssignedExpr(e.Then, set)
		collectAssignedExpr(e.Else, set)
	case *Elvis:
		collectAssignedExpr(e.L, set)
		collectAssignedExpr(e.R, set)
	case *Coalesce:
		collectAssignedExpr(e.L, set)
		collectAssignedExpr(e.R, set)
	case *OptChain:
		collectAssignedExpr(e.Obj, set)
		collectAssignedExpr(e.Tail, set)
	case *ChainHole:
	case *BinOp:
		collectAssignedExpr(e.L, set)
		collectAssignedExpr(e.R, set)
	case *UnOp:
		collectAssignedExpr(e.X, set)
	case *Call:
		collectAssignedExpr(e.Fn, set)
		for _, a := range e.Args {
			collectAssignedExpr(a, set)
		}
	case *Index:
		collectAssignedExpr(e.Obj, set)
		collectAssignedExpr(e.Idx, set)
	case *Member:
		collectAssignedExpr(e.Obj, set)
	case *ArrayLit:
		for _, x := range e.Elems {
			collectAssignedExpr(x, set)
		}
	case *MapLit:
		for _, en := range e.Entries {
			collectAssignedExpr(en.Val, set)
		}
	default:
		collectAssignedNode(n, set)
	}
}

// ---- emit helpers ----

func (c *compiler) emit(o op, a, b int32, p P) int {
	pr := c.cur.p
	pr.code = append(pr.code, instr{o, a, b})
	pr.lines = append(pr.lines, int32(p.Line))
	pr.cols = append(pr.cols, int32(p.Col))
	return len(pr.code) - 1
}

func (c *compiler) here() int32 { return int32(len(c.cur.p.code)) }

func (c *compiler) patch(at int, target int32) { c.cur.p.code[at].a = target }

func (c *compiler) konst(v Value) int32 {
	pr := c.cur.p
	for i, k := range pr.consts {
		if constEq(k, v) {
			return int32(i)
		}
	}
	pr.consts = append(pr.consts, v)
	return int32(len(pr.consts) - 1)
}

func constEq(a, b Value) bool {
	switch x := a.(type) {
	case float64:
		y, ok := b.(float64)
		return ok && x == y && (x != 0 || (1/x == 1/y))
	case string:
		y, ok := b.(string)
		return ok && x == y
	}
	return false
}

// ---- variables ----

func (c *compiler) isOuterFnDefined(name string) bool {
	for f := c.cur.outer; f != nil; f = f.outer {
		if !f.isMain && f.assigned[name] {
			return true
		}
	}
	return false
}

func (c *compiler) slotFor(name string) int {
	f := c.cur
	if s, ok := f.slots[name]; ok {
		return s
	}
	s := f.p.nslots
	f.p.nslots++
	f.slots[name] = s
	f.p.slotNames = append(f.p.slotNames, int32(c.in.nameID(name)))
	return s
}

func (c *compiler) load(name string, p P) {
	o, a, b := c.loadOp(name)
	c.emit(o, a, b, p)
}

// loadOp picks the instruction that reads name.
func (c *compiler) loadOp(name string) (op, int32, int32) {
	id := int32(c.in.nameID(name))
	f := c.cur
	switch {
	case f.isMain:
		return opLoadGlobal, id, 0
	case f.assigned[name] || f.isParam(name):
		return opLoadLocal, int32(c.slotFor(name)), 0
	case c.isOuterFnDefined(name):
		return opLoadName, id, -1
	}
	return opLoadGlobal, id, 0
}

// fusedBin is the set of binary ops that have an inline-right-operand form (opBinK/L/G).
func fusedBin(o op) bool {
	switch o {
	case opAdd, opSub, opMul, opDiv, opMod, opLt, opLe, opGt, opGe, opEq, opNe:
		return true
	}
	return false
}

// simpleOperand reports how n can be fetched inline by a fused binary op: a constant, a local or a global.
func (c *compiler) simpleOperand(n Node) (op, int32, bool) {
	switch e := n.(type) {
	case *Lit:
		switch e.V.(type) {
		case nil, bool:
		default:
			return opBinK, c.konst(e.V), true
		}
	case *Ident:
		if c.fstr > 0 {
			return 0, 0, false
		}
		switch o, a, _ := c.loadOp(e.Name); o {
		case opLoadLocal:
			return opBinL, a, true
		case opLoadGlobal:
			return opBinG, a, true
		}
	}
	return 0, 0, false
}

func (f *fnCtx) isParam(name string) bool {
	s, ok := f.slots[name]
	return ok && s < f.p.nparams
}

// store pops the value on top of the stack into name. decl is a declaration (`var`, loop variable, func name,
// which always binds in the current scope); otherwise name must already be declared somewhere visible.
func (c *compiler) store(name string, p P, decl bool) {
	id := int32(c.in.nameID(name))
	f := c.cur
	if decl {
		if f.declared == nil {
			f.declared = map[string]bool{}
		}
		f.declared[name] = true
	}
	switch {
	case c.in.protected[name] && (f.isMain || !(f.assigned[name] || f.isParam(name) || c.isOuterFnDefined(name))):
		c.emit(opStoreGuard, id, 0, p) // would overwrite builtin `math`, `search`...
	case f.isMain:
		if !decl && !c.mainDecl[name] {
			c.undeclared(name, p)
		}
		c.emit(opStoreGlobal, id, 0, p)
	case f.assigned[name] || f.isParam(name):
		c.emit(opStoreLocal, int32(c.slotFor(name)), 0, p)
	case c.isOuterFnDefined(name):
		c.emit(opStoreName, id, -1, p)
	case c.mainDecl[name]:
		c.emit(opStoreGlobal, id, 0, p)
	default:
		c.undeclared(name, p)
	}
}

// redeclared rejects a second `var` for a name already declared in this function (param, var, loop variable, func).
func (c *compiler) redeclared(name string, p P, isVar bool) {
	f := c.cur
	if isVar && f.declared[name] {
		throwAt(p.Line, p.Col, "NameError", "'%s' is already declared in this scope (assign without `var` to update it)", name)
	}
}

func (c *compiler) undeclared(name string, p P) {
	throwAt(p.Line, p.Col, "NameError", "'%s' is not declared (use `var %s = ...` to create it)", name, name)
}

// ---- statements ----

func (c *compiler) block(n Node) {
	if b, ok := n.(*Block); ok {
		for _, s := range b.Body {
			c.stmt(s)
		}
		return
	}
	c.stmt(n)
}

func (c *compiler) stmt(n Node) {
	switch s := n.(type) {
	case nil:
	case *Block:
		c.block(s)
	case *ExprStmt:
		c.exprStmt(s.X)
	case *If:
		c.expr(s.Cond)
		jf := c.emit(opJumpIfFalse, 0, 0, s.P)
		c.block(s.Then)
		if s.Else != nil {
			je := c.emit(opJump, 0, 0, s.P)
			c.patch(jf, c.here())
			c.block(s.Else)
			c.patch(je, c.here())
		} else {
			c.patch(jf, c.here())
		}
	case *While:
		start := c.here()
		c.expr(s.Cond)
		jf := c.emit(opJumpIfFalse, 0, 0, s.P)
		lc := &loopCtx{}
		c.cur.loops = append(c.cur.loops, lc)
		c.block(s.Body)
		c.cur.loops = c.cur.loops[:len(c.cur.loops)-1]
		c.emit(opJump, start, 0, s.P)
		end := c.here()
		c.patch(jf, end)
		for _, b := range lc.breaks {
			c.patch(b, end)
		}
		for _, k := range lc.conts {
			c.patch(k, start)
		}
	case *For:
		if call, ok := s.Iter.(*Call); ok && len(call.Args) >= 1 && len(call.Args) <= 3 && isNamedIdent(call.Fn, "range") {
			c.expr(call.Fn)
			for _, a := range call.Args {
				c.expr(a)
			}
			c.emit(opRangeIter, int32(len(call.Args)), 0, call.P)
		} else {
			c.expr(s.Iter)
			c.emit(opGetIter, 0, 0, s.P)
		}
		start := c.here()
		two := int32(0)
		if s.ValVar != "" {
			two = 1
		}
		fi := c.emit(opForIter, 0, two, s.P)
		if two == 1 { // stack: key, value (value on top)
			c.store(s.ValVar, s.P, true)
		}
		c.store(s.Var, s.P, true)
		lc := &loopCtx{isFor: true}
		c.cur.loops = append(c.cur.loops, lc)
		c.block(s.Body)
		c.cur.loops = c.cur.loops[:len(c.cur.loops)-1]
		c.emit(opJump, start, 0, s.P)
		brk := c.here()
		c.emit(opPop, 0, 0, s.P) // break lands here: drop the iterator
		end := c.here()
		c.patch(fi, end)
		for _, b := range lc.breaks {
			c.patch(b, brk)
		}
		for _, k := range lc.conts {
			c.patch(k, start)
		}
	case *Break:
		if len(c.cur.loops) == 0 {
			throwAt(s.Line, s.Col, "SyntaxError", "break outside loop")
		}
		lc := c.cur.loops[len(c.cur.loops)-1]
		lc.breaks = append(lc.breaks, c.emit(opJump, 0, 0, s.P))
	case *Import:
		throwAt(s.Line, s.Col, "SyntaxError", "import is only allowed at the top level of a script run from a file")
	case *Continue:
		if len(c.cur.loops) == 0 {
			throwAt(s.Line, s.Col, "SyntaxError", "continue outside loop")
		}
		lc := c.cur.loops[len(c.cur.loops)-1]
		lc.conts = append(lc.conts, c.emit(opJump, 0, 0, s.P))
	case *Return:
		if s.Value != nil {
			c.expr(s.Value)
		} else {
			c.emit(opNull, 0, 0, s.P)
		}
		c.emit(opReturn, 0, 0, s.P)
	case *FuncDef:
		c.funcValue(s.Name, s.Params, s.Body, s.P)
		c.store(s.Name, s.P, true)
	default:
		c.exprStmt(n)
	}
}

// exprStmt compiles an expression evaluated for its effect.
func (c *compiler) exprStmt(n Node) {
	switch e := n.(type) {
	case *Assign:
		c.expr(e.Value)
		c.redeclared(e.Target, e.Start, e.Var)
		c.store(e.Target, e.Start, e.Var)
	case *MultiAssign:
		c.multiAssign(e, false)
	default:
		c.expr(n)
		c.emit(opPop, 0, 0, P{})
	}
}

func (c *compiler) multiAssign(e *MultiAssign, keep bool) {
	c.expr(e.Value)
	if keep {
		c.emit(opDup, 0, 0, e.P)
	}
	c.emit(opUnpack, int32(len(e.Targets)), 0, e.P)
	for _, t := range e.Targets {
		c.redeclared(t, e.Start, e.Var)
		c.store(t, e.Start, e.Var)
	}
}

// funcValue compiles a function body into a Proto and emits opMakeFunc.
func (c *compiler) funcValue(name string, params []string, body Node, p P) {
	pr := &Proto{name: name, nparams: len(params)}
	fc := &fnCtx{p: pr, slots: map[string]int{}, assigned: map[string]bool{}, outer: c.cur}
	fc.declared = map[string]bool{}
	for _, prm := range params {
		fc.assigned[prm] = true
		fc.declared[prm] = true
		if _, dup := fc.slots[prm]; !dup {
			fc.slots[prm] = pr.nslots
			pr.slotNames = append(pr.slotNames, int32(c.in.nameID(prm)))
			pr.nslots++
		} else { // duplicate param name: later one wins in the same slot
			pr.slotNames = append(pr.slotNames, int32(c.in.nameID(prm)))
			pr.nslots++
		}
	}
	collectAssignedNode(body, fc.assigned)
	c.ctxs = append(c.ctxs, fc)
	saved := c.cur
	c.cur = fc
	// Parameters occupy the first nparams slots (duplicates handled above).
	c.block(body)
	c.emit(opNull, 0, 0, p)
	c.emit(opReturn, 0, 0, p)
	finishProto(pr)
	c.cur = saved
	c.cur.p.protos = append(c.cur.p.protos, pr)
	c.cur.p.hasClosures = true
	c.emit(opMakeFunc, int32(len(c.cur.p.protos)-1), 0, p)
}

// ---- expressions ----

var binOps = map[string]op{
	"+": opAdd, "-": opSub, "*": opMul, "/": opDiv, "%": opMod, "//": opFloorDiv, "&": opBAnd, "|": opBOr, "^": opBXor, "<<": opShl, ">>": opShr, "**": opPow,
	"==": opEq, "!=": opNe, "<": opLt, "<=": opLe, ">": opGt, ">=": opGe, "in": opIn,
}

func (c *compiler) expr(n Node) {
	switch e := n.(type) {
	case *Lit:
		switch v := e.V.(type) {
		case nil:
			c.emit(opNull, 0, 0, e.P)
		case bool:
			if v {
				c.emit(opTrue, 0, 0, e.P)
			} else {
				c.emit(opFalse, 0, 0, e.P)
			}
		default:
			c.emit(opConst, c.konst(e.V), 0, e.P)
		}
	case *Ident:
		if c.fstr > 0 {
			c.fRefs = append(c.fRefs, fRef{e.Name, e.P})
		}
		c.load(e.Name, e.P)
	case *BinOp:
		switch e.Op {
		case "and":
			c.expr(e.L)
			j := c.emit(opJumpIfFalseK, 0, 0, e.P)
			c.expr(e.R)
			c.patch(j, c.here())
		case "or":
			c.expr(e.L)
			j := c.emit(opJumpIfTrueK, 0, 0, e.P)
			c.expr(e.R)
			c.patch(j, c.here())
		default:
			o, ok := binOps[e.Op]
			if !ok {
				throwAt(e.Line, e.Col, "RuntimeError", "Unknown operator: %s", e.Op)
			}
			c.expr(e.L)
			if fusedBin(o) {
				if fo, a, ok := c.simpleOperand(e.R); ok {
					c.emit(fo, a, int32(o), e.P)
					break
				}
			}
			c.expr(e.R)
			c.emit(o, 0, 0, e.P)
		}
	case *UnOp:
		c.expr(e.X)
		switch e.Op {
		case "-":
			c.emit(opNeg, 0, 0, e.P)
		case "not":
			c.emit(opNot, 0, 0, e.P)
		case "~":
			c.emit(opBNot, 0, 0, e.P)
		default:
			throwAt(e.Line, e.Col, "RuntimeError", "Unknown unary operator: %s", e.Op)
		}
	case *Call:
		c.expr(e.Fn)
		for _, a := range e.Args {
			c.expr(a)
		}
		name := int32(-1)
		if id, ok := e.Fn.(*Ident); ok {
			name = c.konst(id.Name)
		} else if m, ok := e.Fn.(*Member); ok {
			name = c.konst("." + m.Prop) // for the "member 'x' is not a function" error
		}
		c.emit(opCall, int32(len(e.Args)), name, e.P)
	case *Index:
		c.expr(e.Obj)
		c.expr(e.Idx)
		c.emit(opIndex, 0, 0, e.P)
	case *Member:
		c.expr(e.Obj)
		c.emit(opGetMember, c.konst(e.Prop), 0, e.P)
	case *Assign:
		c.expr(e.Value)
		c.emit(opDup, 0, 0, e.P)
		c.redeclared(e.Target, e.Start, e.Var)
		c.store(e.Target, e.Start, e.Var)
	case *MultiAssign:
		c.multiAssign(e, true)
	case *IndexAssign:
		c.expr(e.Obj)
		c.expr(e.Index)
		c.expr(e.Value)
		c.emit(opStoreIndex, 0, 0, e.P)
	case *MemberAssign:
		c.expr(e.Obj)
		c.expr(e.Value)
		c.emit(opStoreMember, c.konst(e.Prop), 0, e.P)
	case *Ternary:
		c.expr(e.Cond)
		jf := c.emit(opJumpIfFalse, 0, 0, e.P)
		c.expr(e.Then)
		je := c.emit(opJump, 0, 0, e.P)
		c.patch(jf, c.here())
		c.expr(e.Else)
		c.patch(je, c.here())
	case *Elvis:
		c.expr(e.L)
		j := c.emit(opJumpIfTrueK, 0, 0, e.P)
		c.expr(e.R)
		c.patch(j, c.here())
	case *Coalesce:
		c.expr(e.L)
		j := c.emit(opJumpIfNotNullK, 0, 0, e.P)
		c.expr(e.R)
		c.patch(j, c.here())
	case *OptChain:
		c.expr(e.Obj)
		jc := c.emit(opJumpIfNotNullK, 0, 0, e.P)
		c.emit(opNull, 0, 0, e.P)
		je := c.emit(opJump, 0, 0, e.P)
		c.patch(jc, c.here())
		c.expr(e.Tail)
		c.patch(je, c.here())
	case *ChainHole:
		// value is already on the stack
	case *FuncExpr:
		c.funcValue("", e.Params, e.Body, e.P)
	case *FStr:
		n := 0
		for _, p := range e.Parts {
			if !p.IsVar {
				c.emit(opConst, c.konst(p.Str), 0, e.P)
			} else {
				c.fstr++
				c.expr(p.X)
				c.fstr--
				c.emit(opToStr, 0, 0, e.P)
			}
			n++
		}
		c.emit(opConcat, int32(n), 0, e.P)
	case *RegexLit:
		c.emit(opRegex, c.konst(e.Pattern), 0, e.P)
	case *ArrayLit:
		for _, x := range e.Elems {
			c.expr(x)
		}
		c.emit(opArray, int32(len(e.Elems)), 0, e.P)
	case *MapLit:
		for _, en := range e.Entries {
			c.emit(opConst, c.konst(en.Key), 0, e.P)
			c.expr(en.Val)
		}
		c.emit(opMap, int32(len(e.Entries)), 0, e.P)
	case *ExprStmt:
		c.expr(e.X)
	case *Block, *If, *For, *While, *FuncDef, *Return, *Break, *Continue:
		// statements in expression position (e.g. a lambda body wrapper): run, yield null
		c.stmt(n)
		c.emit(opNull, 0, 0, P{})
	default:
		throwf("Unknown node type: %T", n)
	}
}

func finishProto(p *Proto) {
	p.cs = make([]slot, len(p.consts))
	for i, k := range p.consts {
		p.cs[i] = fromValue(k)
	}
}

func isNamedIdent(n Node, name string) bool {
	id, ok := n.(*Ident)
	return ok && id.Name == name
}
