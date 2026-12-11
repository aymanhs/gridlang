// GridLang UI and Application Logic

// ============= UI =============
const editor = document.getElementById('editor');
const highlight = document.getElementById('highlight');
const highlightCode = highlight.querySelector('code');
const lineNumbers = document.getElementById('lineNumbers');
const canvas = document.getElementById('canvas');
const canvas3d = document.getElementById('canvas3d');
const canvasContainer = document.getElementById('canvasContainer');
const consoleEl = document.getElementById('console');
const runBtn = document.getElementById('runBtn');
const clearBtn = document.getElementById('clearBtn');
const helpBtn = document.getElementById('helpBtn');
const scriptSelect = document.getElementById('scriptSelect');
const debugCheckbox = document.getElementById('debugCheckbox');
const debugBtn = document.getElementById('debugBtn');
// File management elements
const saveFileBtn = document.getElementById('saveFileBtn');
const saveAsBtn = document.getElementById('saveAsBtn');
const renameFileBtn = document.getElementById('renameFileBtn');
const deleteFileBtn = document.getElementById('deleteFileBtn');
const dirtyIndicator = document.getElementById('dirtyIndicator');
// Help modal elements
const helpModal = document.getElementById('helpModal');
const helpCloseBtn = document.getElementById('helpCloseBtn');
const helpSearch = document.getElementById('helpSearch');
const helpBody = document.getElementById('helpBody');
// Share elements
const shareBtn = document.getElementById('shareBtn');
const shareModal = document.getElementById('shareModal');
const shareUrl = document.getElementById('shareUrl');
const copyUrlBtn = document.getElementById('copyUrlBtn');
const closeShareBtn = document.getElementById('closeShareBtn');
const toast = document.getElementById('toast');

// Autocomplete elements
const autocomplete = document.getElementById('autocomplete');
const functionHint = document.getElementById('functionHint');
// Version display
const versionTextEl = document.getElementById('versionText');

// Input panel elements
const inputSection = document.getElementById('inputSection');
const inputData = document.getElementById('inputData');
const inputSelect = document.getElementById('inputSelect');
const addInputBtn = document.getElementById('addInputBtn');
const renameInputBtn = document.getElementById('renameInputBtn');
const deleteInputBtn = document.getElementById('deleteInputBtn');
const horizontalResizer = document.getElementById('horizontalResizer');
const codeSection = document.querySelector('.code-section');

// State
let currentInputId = 'default';
let inputs = { default: '' };
let currentInterpreter = null; // Track active interpreter for stop button

// Current mode
let currentMode = '2d';
let currentErrorLine = null;

// Error highlighting functions
function clearErrorHighlight() {
    if (currentErrorLine !== null) {
        updateHighlight();
        currentErrorLine = null;
    }
}

function highlightErrorLine(lineNumber) {
    if (!lineNumber || lineNumber < 1) return;

    currentErrorLine = lineNumber;

    // Get the current code
    const code = editor.value;
    const lines = code.split('\n');

    // Scroll to the error line
    const lineHeight = 21; // 14px font * 1.5 line-height
    const scrollTo = (lineNumber - 1) * lineHeight;
    editor.scrollTop = scrollTo - editor.clientHeight / 3; // Center it roughly

    // Update syntax highlighting with error line marked
    const highlightedLines = lines.map((line, idx) => {
        const lineNum = idx + 1;
        const highlighted = Prism.highlight(line, Prism.languages.python, 'python');
        if (lineNum === lineNumber) {
            return `<span class="error-line">${highlighted}</span>`;
        }
        return highlighted;
    });

    highlightCode.innerHTML = highlightedLines.join('\n');
    highlight.scrollTop = editor.scrollTop;
}

// Mode switching
function switchMode(mode) {
    currentMode = mode;

    if (mode === 'console') {
        // Hide canvas, show only console
        canvasContainer.classList.add('console-only');
        canvas.style.display = 'none';
        canvas3d.style.display = 'none';
    } else if (mode === '2d') {
        // Show 2D canvas
        canvasContainer.classList.remove('console-only');
        canvas.style.display = 'block';
        canvas3d.style.display = 'none';
    } else if (mode === '3d') {
        // Show 3D canvas
        canvasContainer.classList.remove('console-only');
        canvas.style.display = 'none';
        canvas3d.style.display = 'block';
    }
}



// Initial mode
switchMode(currentMode);

// ============= HELP SYSTEM =============
const builtinFunctions = {
    "I/O": [
        { name: "print(...args)", desc: "Print values to console in blue." },
        { name: "debug.log(...args)", desc: "Print values in grey only when debug is enabled (checkbox or debug.enable(true))." },
        { name: "debug.enable(enabled)", desc: "Enable or disable debug output. Use with debug.log() for conditional logging." },
    ],
    "Functions": [
        { name: "func name(params) { ... }", desc: "Define named function." },
        { name: "func(params) { ... }", desc: "Anonymous function (lambda). Assign to variable: f = func(x) { return x * 2 }" },
        { name: "return value", desc: "Return value from function." },
    ],
    "Arrays & Iteration": [
        { name: "range(start, end, step=1)", desc: "Generate array of numbers. If only one arg, starts from 0." },
        { name: "Map(pairs, default)", desc: "Create a map from pairs. Optional default value or factory(key) is stored on a missing-key read." },
        { name: "for item in array { ... }", desc: "Iterate over array values." },
        { name: "for i, v in array { ... }", desc: "Iterate with index and value. Like enumerate in Python." },
        { name: "for key in map { ... }", desc: "Iterate over map keys." },
        { name: "for k, v in map { ... }", desc: "Iterate over map keys and values." },
    ],
    "Array Methods": [
        { name: "arr.push(value)", desc: "Add element to end of array (mutates, returns null)." },
        { name: "arr.pop()", desc: "Remove and return last element (mutates)." },
        { name: "arr.insert(index, value)", desc: "Insert element at index (mutates)." },
        { name: "arr.remove(value)", desc: "Remove first occurrence of value (mutates). Returns true if found." },
        { name: "arr.removeAt(index)", desc: "Remove element at index (mutates). Returns removed element." },
        { name: "arr.clear()", desc: "Remove all elements (mutates)." },
        { name: "arr.slice(start, end)", desc: "Extract subarray from start to end (returns new array)." },
        { name: "arr.concat(other)", desc: "Combine two arrays (returns new array)." },
        { name: "arr.merge(other)", desc: "Alias for concat. Combine two arrays (returns new array)." },
        { name: "arr.diff(other)", desc: "Set difference (this - other). Returns new array." },
        { name: "arr.intersect(other)", desc: "Set intersection. Returns new unique array." },
        { name: "arr.union(other)", desc: "Set union. Returns new unique array." },
        { name: "arr.reverse()", desc: "Reverse in place (returns null). Use arr.reversed() for a copy." },
        { name: "arr.sort(compareFn=null)", desc: "Sort in place (returns null). Use arr.sorted(compareFn) for a copy. Default order: numbers numerically, arrays/Points element-wise, else by string value." },
        { name: "arr.join(separator)", desc: "Join elements into string with separator." },
        { name: "arr.indexOf(value)", desc: "Find first index of value. Returns -1 if not found." },
        { name: "arr.contains(value)", desc: "Check if array contains value." },
        { name: "arr.count(value)", desc: "Count occurrences of value." },
        { name: "arr.length", desc: "Get array length (property, not method)." },
    ],
    "Higher-Order Array Methods": [
        { name: "arr.map(fn)", desc: "Transform each element. Returns new array." },
        { name: "arr.filter(fn)", desc: "Keep elements where fn returns true. Returns new array." },
        { name: "arr.reduce(fn, initial)", desc: "Accumulate to single value. fn(acc, item). Initial is optional." },
        { name: "arr.forEach(fn)", desc: "Execute fn for each element. Returns null." },
        { name: "arr.find(fn)", desc: "First element where fn returns true. Returns null if not found." },
        { name: "arr.some(fn)", desc: "True if any element makes fn return true." },
        { name: "arr.every(fn)", desc: "True if all elements make fn return true." },
    ],
    "Type Conversion": [
        { name: "str(value)", desc: "Convert any value to string." },
        { name: "int(value)", desc: "Convert to integer (floors floats, parses strings)." },
        { name: "bigint(value)", desc: "Create an exact integer from a decimal string or safe integer. Integer literals can use the L suffix." },
        { name: "float(value)", desc: "Convert to float (parses strings)." },
        { name: "bool(value)", desc: "Convert to boolean (truthy check)." },
    ],
    "Methods (strings, arrays, maps, numbers)": [
        { name: "x.len()", desc: "Length of a string, array, map, set, counter, stack, queue, deque or priority queue." },
        { name: "m.keys(), m.values()", desc: "Arrays of a map's keys / values. A real key with the same name wins." },
        { name: "a.sorted(cmp=null), a.reversed()", desc: "Return a sorted / reversed copy (arrays; sorted() also maps -> [key, value] pairs; reversed() also strings). Without cmp, sorted() uses the natural order (numbers numerically, arrays element-wise)." },
        { name: "a.sort(cmp=null), a.reverse()", desc: "Sort / reverse the array in place. Return null (use sorted()/reversed() for a copy)." },
        { name: "a.push(v), a.insert(i, v), a.clear()", desc: "Mutate the array and return null. insert() accepts negative indexes." },
        { name: "a.pop(), a.removeAt(i), a.remove(v)", desc: "pop()/removeAt() return the removed element; remove(v) returns whether v was found." },
        { name: "a.count(v), s.count(sub)", desc: "Count elements equal to v, or non-overlapping occurrences of sub in a string." },
        { name: "a.merge(b), a.diff(b), a.intersect(b), a.union(b)", desc: "Concatenate / set difference / intersection / union of two arrays (new array)." },
        { name: "s.slice(start, end), s[start:end]", desc: "Extract part of a string or array (slice also takes negative indexes)." },
        { name: "s.split(sep), a.join(sep)", desc: "Split a string into an array / join an array into a string." },
        { name: "s.upper(), s.lower(), s.trim(), s.repeat(n)", desc: "Case, whitespace and repetition helpers (return new strings)." },
        { name: "s.replace(search, replacement)", desc: "Replace all occurrences; search may be a string or a regex." },
        { name: "s.startsWith(p), s.endsWith(p), x.contains(v), x.indexOf(v)", desc: "Search strings and arrays; indexOf returns -1 when missing." },
        { name: "s[i], s.ord(i)", desc: "Character at index / its Unicode code. Inverse: chr(code)." },
        { name: "s.words(), s.ints()", desc: "Split on whitespace / all integers found in a string." },
        { name: "m.get(k, default), m.set(k, default), a.get(i, default)", desc: "Read with a fallback (null if omitted); m.set returns the value for k, storing default first when k is missing (setdefault)." },
        { name: "a.windows(n), a.chunks(n), a.enumerate(), a.cycle(), iterate(seed, f)", desc: "More lazy iterator builders. Iterators also have .take(n) .skip(n) .takeWhile(f) .skipWhile(f) .zip(b) .chain(b) .reduce(f, init) .find(f) .last() .contains(x) .forEach(f); min/max/sum(it) and Set(it) accept them." },
        { name: "a.permutations(r), a.combinations(k), a.product(b, ...)", desc: "Lazy single-use iterators (itertools order). Use in for loops or chain .map(f) .filter(f) .first() .count() .any(f) .all(f) .sum() .min() .max() .toArray()." },
        { name: "s.padStart(n, ch), s.padEnd(n, ch), a.popFront()", desc: "Pad a string to length n with ch (default space); remove and return the first array element (null when empty)." },
        { name: "a.sum(), a.any(pred), a.all(pred)", desc: "Sum of an array or set; truthiness tests with an optional predicate." },
        { name: "abs(x)", desc: "Absolute value; also available as x.abs()." },
        { name: "n.abs(), n.sqrt(), n.pow(y), n.floor(), n.ceil(), n.round()", desc: "Number methods." },
        { name: "n.sin(), n.cos(), n.tan(), n.sign(), n.clamp(lo, hi), n.lerp(end, t)", desc: "More number methods (radians for trig)." },
        { name: "hash.md5(str)", desc: "32-char lowercase hex MD5 digest of the string (UTF-8). hash is a namespace like math and search." },
        { name: "a & b, a | b, a ^ b, ~a, a << n, a >> n", desc: "Bitwise and/or/xor/not/shifts on integers (arbitrary precision, two's complement). Precedence like Python: tighter than comparisons, looser than + -. Also &= |= ^= <<= >>=. Literals 0xff and 0b1010." },
        { name: "n.mod(d), n.gcd(y), n.lcm(y), n.digits()", desc: "Floored modulo; gcd/lcm of integers; decimal digits of |n|." },
        { name: "n.divmod(d), n.toBase(b)", desc: "Floored [quotient, remainder]; integer to string in base 2-36 (int(s, base) parses back)." },
    ],
    "String Functions": [
        { name: "chr(code)", desc: "Create character from ASCII/Unicode code." },
    ],
    "String Methods": [
        { name: "str.upper()", desc: "Convert string to uppercase (returns new string)." },
        { name: "str.lower()", desc: "Convert string to lowercase (returns new string)." },
        { name: "str.trim()", desc: "Remove leading/trailing whitespace (returns new string)." },
        { name: "str.replace(search, replacement)", desc: "Replace all occurrences of search (returns new string)." },
        { name: "str.split(separator)", desc: "Split into array by separator (returns array)." },
        { name: "str.startsWith(prefix)", desc: "Check if string starts with prefix." },
        { name: "str.endsWith(suffix)", desc: "Check if string ends with suffix." },
        { name: "str.contains(substring)", desc: "Check if string contains substring." },
        { name: "str.indexOf(substring)", desc: "Find first index of substring. Returns -1 if not found." },
        { name: "str.slice(start, end)", desc: "Extract substring. Supports negative indices (returns new string)." },
        { name: "str.length", desc: "Get string length (property, not method)." },
    ],
    "Template Strings": [
        { name: "f\"text {var}\"", desc: "F-string with variable interpolation. IMPORTANT: No space between f and quote. Use {var} not ${var}." },
        { name: "f\"Hello {name}!\"", desc: "Basic interpolation. Evaluates to 'Hello Alice!' if name='Alice'." },
        { name: "f\"{obj.prop}\"", desc: "Supports dot notation. Access nested properties: f\"{person.name}\"." },
        { name: "f\"{{literal}}\"", desc: "Use {{ and }} for literal braces. f\"{{value}}\" outputs '{value}'." },
    ],
    "Collections": [
        { name: "Set(values)", desc: "Create a set from an optional array. Use add, remove, has, values, union, intersect, diff, size, isEmpty, and clear." },
        { name: "Point(x, y, z)", desc: "Immutable 2D or 3D coordinate; omitted z is zero. Use as a map key or set value." },
        { name: "point.manhattan(other)", desc: "Return Manhattan distance to another Point." },
        { name: "point.distance(other)", desc: "Return Euclidean distance to another Point." },
        { name: "point.inRect(corner1, corner2)", desc: "Check inclusive rectangle or 3D box bounds; all Points must have matching dimensions." },
        { name: "point.neighbors4()", desc: "Return four unbounded orthogonal neighbors in the same z plane." },
        { name: "point.neighbors8()", desc: "Return eight unbounded neighbors in the same z plane, including diagonals." },
        { name: "grid.n4(point), grid.n8(point)", desc: "In-bounds orthogonal (4) or all (8) neighbours of a point, as an array of Points." },
        { name: "grid.points(value_or_pred)", desc: "All cells equal to value (or where pred(cell) is truthy), as an array of Points." },
        { name: "grid.get(point), grid.set(point, value)", desc: "Access a grid by Point; grid.inBounds(point) and grid.neighbors(point, callback) also accept Points." },
        { name: "grid.rows()", desc: "Return copies of the grid's rows." },
        { name: "grid.columns()", desc: "Return copies of the grid's columns." },
        { name: "grid.transpose()", desc: "Return a new transposed Grid." },
        { name: "grid.rotateCW()", desc: "Return a new Grid rotated 90 degrees clockwise." },
        { name: "grid.draw(overlay)", desc: "Paint the grid on the canvas; overlay is an optional array of [point, color] pairs drawn on top." },
        { name: "grid.play(frames)", desc: "Show frames (each a draw() overlay) in order; does nothing when headless. Guard frame building with ui.viewing()." },
        { name: "grid.playPath(route)", desc: "Animate a route (array of points) growing one cell per frame; does nothing when headless." },
        { name: "grid.playFlood(dist)", desc: "Animate a flood: dist is a Map point -> distance; options {step, color, sps}. Does nothing when headless." },
        { name: "grid.trace(costs, to)", desc: "A cheapest route (array of Points) back to the start, rebuilt from a grid.dijkstra() cost map." },
        { name: "grid.rotateCCW()", desc: "Return a new Grid rotated 90 degrees counterclockwise." },
        { name: "Counter()", desc: "Count values with add(value, amount=1) and get(value). Missing values have count 0." },
        { name: "counter.mostCommon(n)", desc: "Return up to n [value, count] pairs, highest count first. Omit n for all." },
        { name: "counter.leastCommon(n)", desc: "Return up to n [value, count] pairs, lowest count first. Omit n for all." },
        { name: "counter.entries()", desc: "Return all [value, count] pairs, highest count first." },
        { name: "Stack()", desc: "Last-in-first-out collection: push(value), pop(), peek(), size(), isEmpty(), clear()." },
        { name: "Queue()", desc: "First-in-first-out collection: push(value), pop(), peek(), size(), isEmpty(), clear()." },
        { name: "Deque()", desc: "Double-ended queue: pushFront, pushBack, popFront, popBack, peekFront, peekBack, size, isEmpty, clear." },
        { name: "PriorityQueue()", desc: "Lowest-priority-first collection: push(value, priority), pop(), peek(), size(), isEmpty(), clear()." },
    ],
    "Regular Expressions": [
        { name: "r\"pattern\"", desc: "Create regex literal. Use raw strings (r\"...\") to avoid escaping backslashes." },
        { name: "pattern.test(str)", desc: "Returns true if pattern matches string, false otherwise." },
        { name: "pattern.match(str)", desc: "Returns matched string on first match, or null. Use if match { ... } to check." },
        { name: "pattern.groups(str)", desc: "Returns array of capture groups, or object with named groups if pattern uses (?<name>...). Returns null if no match." },
        { name: "pattern.findAll(str)", desc: "Returns array of all matched strings (no groups)." },
        { name: "pattern.replace(str, replacement)", desc: "Replace all pattern matches in string with replacement." },
        { name: "pattern.split(str)", desc: "Split string by pattern into array." },
        { name: "Named groups example", desc: "r\"(?<year>\\d{4})-(?<month>\\d{2})\".groups(\"2025-12\") returns {year: \"2025\", month: \"12\"}. Access via .year or [\"year\"]." },
    ],
    "Math": [
        { name: "math.gcd(a, b)", desc: "Greatest common divisor of two integers." },
        { name: "math.lcm(a, b)", desc: "Least common multiple of two integers." },
        { name: "math.modPow(base, exponent, modulus)", desc: "Exact modular exponentiation with non-negative exponent and positive modulus." },
        { name: "math.modInverse(value, modulus)", desc: "Modular inverse of coprime integers; modulus must exceed 1." },
        { name: "math.isPrime(n)", desc: "Test primality exactly; very large inputs can be slow." },
        { name: "math.primes(limit)", desc: "List primes up to and including limit." },
        { name: "math.isqrt(n)", desc: "Floor of the exact square root of a non-negative integer." },
        { name: "math.factorial(n)", desc: "Exact factorial of a non-negative integer." },
        { name: "math.choose(n, k)", desc: "Exact number of k-element combinations from n elements." },
        { name: "min(a, b, ...)", desc: "Return smallest value." },
        { name: "min(...args)", desc: "Find minimum value from arguments." },
        { name: "max(...args)", desc: "Find maximum value from arguments." },
        { name: "iterate(seed, f)", desc: "Infinite lazy iterator: seed, f(seed), f(f(seed)), ... Use .take(n), .takeWhile(f), .first(), .find(f) to stop." },
        { name: "zip(a, b, ...)", desc: "Array of tuples, as long as the shortest input." },
        { name: "search.reach(starts, next, maxDepth)", desc: "BFS over states: next(state) returns neighbour array. Returns a Map state -> steps." },
        { name: "search.path(starts, next, goal)", desc: "Shortest route by steps (BFS): returns [start, ..., goal] or null. goal is a predicate or a state." },
        { name: "search.walk(starts, next, init, step, stop)", desc: "BFS-order search with an accumulator per state: step(acc, from, to) returns the new accumulator or null to prune; stop(state, acc) ends early. Returns Map state -> acc." },
        { name: "search.best(starts, next, init, step, stop)", desc: "Like search.walk but cheapest-first; accumulators are non-decreasing numbers (cost so far)." },
        { name: "grid.path(from, to, passable)", desc: "Fewest-steps route of Points on a grid (to: Point or cell predicate; passable: predicate or wall value), or null." },
        { name: "grid.reach(start, passable, maxDepth)", desc: "BFS over grid cells: Map Point -> steps." },
        { name: "grid.dijkstra(from, cost, to)", desc: "Cheapest cost to each cell; cost(cell) is the price of entering it, null = wall." },
        { name: "search.trace(costs, next, goal)", desc: "A cheapest route [start, ..., goal] rebuilt from a dijkstra/astar cost Map; next is the same function given to dijkstra." },
        { name: "search.dijkstra(starts, next, goal)", desc: "Weighted search: next(state) returns [[state, cost], ...]. Returns a Map state -> cheapest cost; goal (optional) stops early." },
        { name: "search.astar(starts, next, goal, h)", desc: "A* search: like dijkstra with a goal, guided by h(state), a consistent lower bound on the cost left. Returns a Map state -> cheapest cost up to the goal." },
        { name: "rand.float()", desc: "Random number between 0 and 1." },
    ],
    "Timing & Animation": [
        { name: "time.now()", desc: "Current timestamp in seconds." },
        { name: "time.clock()", desc: "High-resolution performance timer in seconds." },
        { name: "time.bench(func, iterations=1)", desc: "Measure execution time of a function." },
        { name: "gfx.anim.run(callback, options)", desc: "Run callback at 60fps. Callback receives elapsed time. Return false to stop." },
        { name: "gfx.anim.stop()", desc: "Stop the current animation loop." },
        { name: "Chan()", desc: "A channel between tasks: send(v) copies and never blocks, recv() blocks until a value arrives (null once closed and empty), close(), len()." },
        { name: "task.spawn(f, args)", desc: "Run the top-level function f as a task (parallel in Go, serial in JS). Args and result are copied; no globals. t.join() returns the result." },
        { name: "ui.viewing()", desc: "True when the output is being watched or exported (a canvas exists, or --ui / --gif). Guard expensive frame building with it." },
        { name: "ui.exporting()", desc: "True when running with --gif (Go CLI); false elsewhere." },
        { name: "ui.arg(name, default)", desc: "Script argument: value of ?arg.NAME=... in the page URL (or --arg NAME=... in the CLI), converted to the default's type, else the default." },
        { name: "ui.select(name, options, default)", desc: "Add a dropdown to the animation bar; returns the current value. A matching script argument sets the initial choice. Changing it restarts the animation clock." },
        { name: "ui.get(name)", desc: "Current value of a ui.select dropdown." },
        { name: "ui.step(seconds)", desc: "Length of one press of the step buttons (default 0.1). The animate callback's time is a virtual clock driven by the animation bar." },
        { name: "gfx.anim.record()", desc: "Start recording animation frames with canvas snapshots." },
        { name: "gfx.anim.saveGif(filename, delay=33)", desc: "Save recorded frames as animated GIF. Delay in milliseconds (33ms ≈ 30fps)." },
        { name: "gfx.anim.stopRecording()", desc: "Stop recording frames." },
        { name: "gfx.anim.clearRecording()", desc: "Clear all recorded frames." },
        { name: "gfx.anim.frames()", desc: "Get recording info: frame count, recording status, mode." },
        { name: "assert(condition, message='Assertion failed')", desc: "Throws error if condition is false. Use for runtime checks and testing." },
    ],
    "2D Drawing": [
        { name: "gfx.canvas.init(gridSize, cellSize=20)", desc: "Initialize 2D grid. gridSize can be a number (square) or [rows, cols]." },
        { name: "gfx.canvas.cell(row, col, color)", desc: "Set cell color; alternatively use gfx.canvas.cell(point, color), with point.x as column and point.y as row." },
        { name: "gfx.canvas.clear()", desc: "Clear the 2D canvas." },
        { name: "gfx.canvas.pixel(x, y, color)", desc: "Set individual pixel; the x/y pair can be a Point." },
        { name: "gfx.canvas.line(x1, y1, x2, y2, color, width=1)", desc: "Draw a line; either endpoint can be a Point." },
        { name: "gfx.canvas.circle(x, y, radius, color, fill=true)", desc: "Draw a circle; the center can be a Point." },
        { name: "gfx.canvas.rect(x, y, width, height, color, fill=true)", desc: "Draw a rectangle; the origin can be a Point." },
    ],
    "Colors": [
        { name: "gfx.rgb(r, g, b)", desc: "Create RGB color. Values 0-255." },
        { name: "gfx.hsl(h, s, l)", desc: "Create HSL color. h: 0-360, s/l: 0-100." },
    ],
    "3D Voxels": [
        { name: "gfx.voxel.init(voxelSize=8, spacing=10)", desc: "Initialize 3D renderer with voxel size and spacing." },
        { name: "gfx.voxel.set(x, y, z, color)", desc: "Place a voxel; coordinates can be a Point (missing z is zero)." },
        { name: "gfx.voxel.remove(x, y, z)", desc: "Remove a voxel by coordinates or Point." },
        { name: "gfx.voxel.get(x, y, z)", desc: "Get voxel color by coordinates or Point, or null if empty." },
        { name: "gfx.voxel.clear()", desc: "Remove all voxels from scene." },
        { name: "gfx.voxel.begin()", desc: "Start batching 3D updates for better performance. Call gfx.voxel.end() when done." },
        { name: "gfx.voxel.end()", desc: "End batching and render all 3D updates at once." },
    ],
    "Input Data": [
        { name: "input.text(filename=null)", desc: "Get raw input data as string. If filename is provided, reads from that named input, otherwise reads from active input." },
        { name: "input.lines(filename=null, mapper=null)", desc: "Get non-empty lines, optionally mapping each. Also accepts input.lines(mapper) or input.lines(mapper, filename)." },
        { name: "input.line(prompt)", desc: "Read one line: the next line of the input file when one is given, otherwise from stdin. The optional prompt is printed first. Returns an empty string at the end of the input." },
        { name: "file.read(path)", desc: "Read a text file and return it as a string. Needs a file system: CLI only." },
        { name: "file.write(path, text)", desc: "Write a text file (CLI) or offer it as a download (browser). Returns true." },
        { name: "file.exists(path)", desc: "True if the file exists. Needs a file system: CLI only." },
        { name: "Grid(rows)", desc: "Create a Grid from an array of rows (also Grid(grid) to copy). Row/column helpers, neighbours, search and playback are methods; see the grid.* entries." },
        { name: "input.grid(type='int', separator=auto, filename=null)", desc: "Parse input as a Grid (rows readable as g[y]; also g.map(fn), g.copy()). type: 'int', 'float', 'char', 'word' or 'digit' (one int per character, for digit maps). Auto-detects separator (space/comma); int/float rows with no separator are an error - use 'digit'. If filename is provided, reads from that named input." },
    ],
    "Operators": [
        { name: "key in map", desc: "Check if a key exists without creating a default: returns true/false." },
        { name: "value in array", desc: "Check if value exists in an array or set: returns true/false." },
        { name: "substring in string", desc: "Check if substring exists in string: returns true/false." },
        { name: "condition ? true_val : false_val", desc: "Ternary operator: Returns true_val if condition is truthy, else false_val." },
        { name: "value ?: default", desc: "Elvis operator: Returns value if truthy, else default. Use for default values: port ?: 8080" },
        { name: "value ?? default, x ??= v", desc: "Null-coalescing: default only when value is null/undefined (0, \"\" and false are kept). ??= assigns only if the target is null." },
        { name: "a?.b, a?.f(x), a?.[i]", desc: "Optional chaining: null instead of an error when a is null; the rest of the chain is skipped (a?.b.c.d)." },
        { name: "break", desc: "Exit loop immediately (for/while)." },
        { name: "continue", desc: "Skip to next iteration of loop (for/while)." },
        { name: "null", desc: "The empty value (missing map keys read as null). Falsey. There is no undefined; out-of-range index reads are errors." },
    ]
};

function renderHelp(filter = '') {
    helpBody.innerHTML = '';
    const filterLower = filter.toLowerCase();

    for (const [category, functions] of Object.entries(builtinFunctions)) {
        const filteredFuncs = filter
            ? functions.filter(f =>
                f.name.toLowerCase().includes(filterLower) ||
                f.desc.toLowerCase().includes(filterLower)
            )
            : functions;

        if (filteredFuncs.length === 0) continue;

        const categoryDiv = document.createElement('div');
        categoryDiv.className = 'help-category';

        const categoryTitle = document.createElement('h3');
        categoryTitle.textContent = category;
        categoryDiv.appendChild(categoryTitle);

        filteredFuncs.forEach(func => {
            const funcDiv = document.createElement('div');
            funcDiv.className = 'help-function';

            const funcName = document.createElement('div');
            funcName.className = 'help-function-name';
            funcName.innerHTML = `<code>${func.name}</code>`;

            const funcDesc = document.createElement('div');
            funcDesc.className = 'help-function-desc';
            funcDesc.textContent = func.desc;

            funcDiv.appendChild(funcName);
            funcDiv.appendChild(funcDesc);
            categoryDiv.appendChild(funcDiv);
        });

        helpBody.appendChild(categoryDiv);
    }
}

helpBtn.addEventListener('click', () => {
    helpModal.style.display = 'block';
    renderHelp();
    helpSearch.value = '';
    helpSearch.focus();
});

helpCloseBtn.addEventListener('click', () => {
    helpModal.style.display = 'none';
});

helpModal.addEventListener('click', (e) => {
    if (e.target === helpModal) {
        helpModal.style.display = 'none';
    }
});

helpSearch.addEventListener('input', (e) => {
    renderHelp(e.target.value);
});

// Keyboard shortcut for help
document.addEventListener('keydown', (e) => {
    if (e.key === 'F1' || (e.ctrlKey && e.key === '/')) {
        e.preventDefault();
        helpBtn.click();
    }
});

// ============= SHARE FUNCTIONALITY =============
// URL compression/decompression using pako
function compressCode(code) {
    try {
        const bytes = new TextEncoder().encode(code);
        const compressed = pako.gzip(bytes);
        const base64 = btoa(String.fromCharCode(...compressed));
        // URL-safe base64
        return base64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=/g, '');
    } catch (e) {
        console.error('Compression failed:', e);
        // Fallback to plain base64 without compression
        return btoa(encodeURIComponent(code)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=/g, '');
    }
}

function decompressCode(compressed) {
    try {
        // Convert back from URL-safe base64
        const base64 = compressed.replace(/-/g, '+').replace(/_/g, '/');
        // Add padding if needed
        const padded = base64 + '=='.slice(0, (4 - base64.length % 4) % 4);
        const binary = atob(padded);
        const bytes = Uint8Array.from(binary, c => c.charCodeAt(0));
        const decompressed = pako.ungzip(bytes);
        return new TextDecoder().decode(decompressed);
    } catch (e) {
        // Fallback: try to decompress as plain base64
        try {
            const base64 = compressed.replace(/-/g, '+').replace(/_/g, '/');
            const padded = base64 + '=='.slice(0, (4 - base64.length % 4) % 4);
            return decodeURIComponent(atob(padded));
        } catch (e2) {
            console.error('Decompression failed:', e, e2);
            return null;

            // Set version text if available
            try {
                if (versionTextEl && window.GRIDLANG_VERSION) {
                    versionTextEl.textContent = String(window.GRIDLANG_VERSION).slice(0, 8);
                }
            } catch (e) {
                console.warn('Version display failed:', e);
            }
        }
    }
}

function showToast(message, isError = false) {
    toast.textContent = message;
    toast.className = 'toast show' + (isError ? ' error' : '');
    setTimeout(() => {
        toast.className = 'toast';
    }, 3000);
}

function generateShareURL() {
    const code = editor.value;
    if (!code.trim()) {
        showToast('No code to share!', true);
        return null;
    }

    try {
        const compressed = compressCode(code);
        const url = new URL(window.location.href);
        url.search = '';
        url.searchParams.set('code', compressed);

        // Check URL length (most browsers support ~2000 chars)
        const urlString = url.toString();
        if (urlString.length > 2000) {
            showToast('Warning: URL is very long (' + urlString.length + ' chars). May not work in all browsers.', true);
        }

        return urlString;
    } catch (e) {
        console.error('Failed to generate share URL:', e);
        showToast('Failed to generate URL: ' + e.message, true);
        return null;
    }
}

function loadFromURL() {
    const params = new URLSearchParams(window.location.search);
    const codeParam = params.get('code');

    if (codeParam) {
        try {
            const code = decompressCode(codeParam);
            if (code) {
                editor.value = code;
                // Update Ace editor if it exists
                if (window.setEditorCode) {
                    window.setEditorCode(code);
                }
                updateHighlight();
                updateLineNumbers();
                showToast('Code loaded from URL!');

                // Set dropdown to show it's shared code
                scriptSelect.value = '';

                // Mark as unsaved so user can save it if they want
                hasUnsavedChanges = true;
                lastSavedContent = '';
                if (dirtyIndicator) {
                    dirtyIndicator.style.color = '#fbbf24';
                    dirtyIndicator.title = 'Shared code - not saved yet';
                }

                // Clear URL after loading (keeps URL clean)
                const url = new URL(window.location.href);
                url.search = '';
                window.history.replaceState({}, document.title, url.toString());

                return true; // Successfully loaded from URL
            } else {
                showToast('Failed to decode URL', true);
            }
        } catch (e) {
            console.error('Failed to load code from URL:', e);
            showToast('Failed to load code from URL', true);
        }
    }
    return false; // No URL code to load
}

// Share button handler
shareBtn.addEventListener('click', () => {
    const url = generateShareURL();
    if (url) {
        shareUrl.textContent = url;
        shareModal.classList.add('show');
    }
});

// Copy URL button
copyUrlBtn.addEventListener('click', () => {
    const url = shareUrl.textContent;
    navigator.clipboard.writeText(url).then(() => {
        showToast('URL copied to clipboard!');
    }).catch(err => {
        showToast('Failed to copy URL', true);
        console.error('Copy failed:', err);
    });
});

// Close share modal
closeShareBtn.addEventListener('click', () => {
    shareModal.classList.remove('show');
});

shareModal.addEventListener('click', (e) => {
    if (e.target === shareModal) {
        shareModal.classList.remove('show');
    }
});

// ============= AUTOCOMPLETE =============
// Flatten builtin functions for autocomplete
const allBuiltins = [];
for (const [category, functions] of Object.entries(builtinFunctions)) {
    functions.forEach(func => {
        const match = func.name.match(/^([a-z_][a-z0-9_]*)\(([^)]*)\)/);
        if (match) {
            allBuiltins.push({
                name: match[1],
                args: match[2] || '',
                desc: func.desc,
                full: func.name
            });
        }
    });
}

let selectedIndex = -1;
let filteredBuiltins = [];

function showAutocomplete(prefix) {
    if (prefix.length < 2) {
        hideAutocomplete();
        return;
    }

    filteredBuiltins = allBuiltins.filter(f =>
        f.name.toLowerCase().startsWith(prefix.toLowerCase())
    );

    if (filteredBuiltins.length === 0) {
        hideAutocomplete();
        return;
    }

    autocomplete.innerHTML = '';
    selectedIndex = 0;

    filteredBuiltins.forEach((func, index) => {
        const item = document.createElement('div');
        item.className = 'autocomplete-item' + (index === 0 ? ' selected' : '');

        const nameSpan = document.createElement('span');
        nameSpan.className = 'autocomplete-name';
        nameSpan.textContent = func.name;

        const argsSpan = document.createElement('span');
        argsSpan.className = 'autocomplete-args';
        argsSpan.textContent = `(${func.args})`;

        const descDiv = document.createElement('div');
        descDiv.className = 'autocomplete-desc';
        descDiv.textContent = func.desc;

        item.appendChild(nameSpan);
        item.appendChild(argsSpan);
        item.appendChild(descDiv);

        item.addEventListener('click', () => {
            insertAutocomplete(func, prefix);
        });

        autocomplete.appendChild(item);
    });

    positionAutocomplete();
    autocomplete.style.display = 'block';
}

function hideAutocomplete() {
    autocomplete.style.display = 'none';
    selectedIndex = -1;
}

function positionAutocomplete() {
    const pos = getCaretCoordinates();
    autocomplete.style.left = pos.left + 'px';
    autocomplete.style.top = (pos.top + 20) + 'px';
}

function getCaretCoordinates() {
    const style = window.getComputedStyle(editor);
    const lineHeight = parseFloat(style.lineHeight);
    const paddingLeft = parseFloat(style.paddingLeft);
    const paddingTop = parseFloat(style.paddingTop);

    const textBeforeCaret = editor.value.substring(0, editor.selectionStart);
    const lines = textBeforeCaret.split('\n');
    const currentLine = lines.length - 1;
    const currentLineText = lines[lines.length - 1];

    // Measure actual text width using canvas for accuracy
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');
    ctx.font = style.font;
    const textWidth = ctx.measureText(currentLineText).width;

    // Position relative to editor's own position, not viewport
    return {
        left: paddingLeft + textWidth - editor.scrollLeft + 60, // +60 for line numbers width
        top: paddingTop + (currentLine * lineHeight) - editor.scrollTop
    };
}

function insertAutocomplete(func, prefix) {
    const pos = editor.selectionStart;
    const text = editor.value;
    const before = text.substring(0, pos - prefix.length);
    const after = text.substring(pos);

    // Insert function name with parentheses and position cursor inside
    editor.value = before + func.name + '()' + after;
    editor.selectionStart = editor.selectionEnd = before.length + func.name.length + 1;

    hideAutocomplete();
    updateHighlight();
    saveToLocalStorage();
    editor.focus();

    // Show function hint after insertion
    setTimeout(() => showFunctionHint(func.name), 50);
}

function showFunctionHint(funcName) {
    const func = allBuiltins.find(f => f.name === funcName);
    if (!func) {
        hideFunctionHint();
        return;
    }

    functionHint.innerHTML = `
        <div class="function-hint-name">${func.name}</div>
        <div class="function-hint-args">(${func.args})</div>
        <div class="function-hint-desc">${func.desc}</div>
    `;

    const pos = getCaretCoordinates();
    functionHint.style.left = pos.left + 'px';
    functionHint.style.top = (pos.top + 20) + 'px';
    functionHint.style.display = 'block';
}

function hideFunctionHint() {
    functionHint.style.display = 'none';
}

function getCurrentWord() {
    const pos = editor.selectionStart;
    const text = editor.value;

    let start = pos;
    while (start > 0 && /[a-z0-9_]/i.test(text[start - 1])) {
        start--;
    }

    return text.substring(start, pos);
}

function getFunctionAtCursor() {
    const pos = editor.selectionStart;
    const text = editor.value;

    // Look backwards for function name before opening paren
    let parenCount = 0;
    let i = pos - 1;

    while (i >= 0) {
        if (text[i] === ')') parenCount++;
        if (text[i] === '(') {
            if (parenCount === 0) {
                // Found the opening paren, now get function name
                let j = i - 1;
                while (j >= 0 && /\s/.test(text[j])) j--;
                let nameEnd = j + 1;
                while (j >= 0 && /[a-z0-9_]/i.test(text[j])) j--;
                let nameStart = j + 1;
                return text.substring(nameStart, nameEnd);
            }
            parenCount--;
        }
        i--;
    }

    return null;
}

// Editor event handlers
editor.addEventListener('input', () => {
    markAsChanged();
    updateHighlight();
    updateLineNumbers();
    clearErrorHighlight();
    // Don't auto-save code - only save inputs

    const word = getCurrentWord();
    if (word.length >= 2) {
        showAutocomplete(word);
    } else {
        hideAutocomplete();
    }

    // Show function hint if inside function call
    const funcName = getFunctionAtCursor();
    if (funcName) {
        showFunctionHint(funcName);
    } else {
        hideFunctionHint();
    }
});

editor.addEventListener('keydown', (e) => {
    // Handle autocomplete navigation
    if (autocomplete.style.display === 'block') {
        if (e.key === 'ArrowDown') {
            e.preventDefault();
            selectedIndex = Math.min(selectedIndex + 1, filteredBuiltins.length - 1);
            updateAutocompleteSelection();
            return;
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            selectedIndex = Math.max(selectedIndex - 1, 0);
            updateAutocompleteSelection();
            return;
        } else if (e.key === 'Enter' || e.key === 'Tab') {
            if (selectedIndex >= 0 && selectedIndex < filteredBuiltins.length) {
                e.preventDefault();
                const word = getCurrentWord();
                insertAutocomplete(filteredBuiltins[selectedIndex], word);
                return;
            }
        } else if (e.key === 'Escape') {
            e.preventDefault();
            hideAutocomplete();
            return;
        }
    }

    // Ctrl+Space to trigger autocomplete
    if (e.ctrlKey && e.key === ' ') {
        e.preventDefault();
        const word = getCurrentWord();
        showAutocomplete(word || 'a'); // Show all if no word
        return;
    }

    // Ctrl+Enter to run code
    if (e.ctrlKey && e.key === 'Enter') {
        e.preventDefault();
        runCode();
        return;
    }

    // Tab support (only when autocomplete not showing)
    if (e.key === 'Tab') {
        e.preventDefault();
        const start = editor.selectionStart;
        const end = editor.selectionEnd;
        editor.value = editor.value.substring(0, start) + '    ' + editor.value.substring(end);
        editor.selectionStart = editor.selectionEnd = start + 4;
        updateHighlight();
    }
});

function updateAutocompleteSelection() {
    const items = autocomplete.querySelectorAll('.autocomplete-item');
    items.forEach((item, index) => {
        if (index === selectedIndex) {
            item.classList.add('selected');
            item.scrollIntoView({ block: 'nearest' });
        } else {
            item.classList.remove('selected');
        }
    });
}

// Hide autocomplete when clicking outside
document.addEventListener('click', (e) => {
    if (!autocomplete.contains(e.target) && e.target !== editor) {
        hideAutocomplete();
    }
    if (!functionHint.contains(e.target) && e.target !== editor) {
        hideFunctionHint();
    }
});

// ============= LOCAL STORAGE =============
function saveToLocalStorage() {
    try {
        // Only save inputs to localStorage automatically, not code
        localStorage.setItem('gridlang_inputs', JSON.stringify(inputs));
        localStorage.setItem('gridlang_currentInput', currentInputId);
    } catch (e) {
        console.error('Failed to save to localStorage:', e);
    }
}

function loadFromLocalStorage() {
    try {
        const savedInputs = localStorage.getItem('gridlang_inputs');
        const savedCurrentInput = localStorage.getItem('gridlang_currentInput');

        // Don't load old single 'gridlang_code' - we use the file system now

        if (savedInputs !== null) {
            inputs = JSON.parse(savedInputs);
            updateInputSelect();
        }

        if (savedCurrentInput !== null && inputs[savedCurrentInput] !== undefined) {
            currentInputId = savedCurrentInput;
            inputSelect.value = currentInputId;
            inputData.value = inputs[currentInputId];
        }
    } catch (e) {
        console.error('Failed to load from localStorage:', e);
    }
}

// Auto-save on changes (handled in autocomplete input handler now)

inputData.addEventListener('input', () => {
    inputs[currentInputId] = inputData.value;
    saveToLocalStorage();
});

// ============= INPUT MANAGEMENT =============
function updateInputSelect() {
    inputSelect.innerHTML = '';
    Object.keys(inputs).forEach(id => {
        const option = document.createElement('option');
        option.value = id;
        option.textContent = id;
        inputSelect.appendChild(option);
    });
    inputSelect.value = currentInputId;
}

function switchInput(inputId) {
    // Save current input
    inputs[currentInputId] = inputData.value;

    // Switch to new input
    currentInputId = inputId;
    inputData.value = inputs[currentInputId] || '';
    inputSelect.value = currentInputId;

    saveToLocalStorage();
}

inputSelect.addEventListener('change', (e) => {
    switchInput(e.target.value);
});

addInputBtn.addEventListener('click', () => {
    const name = prompt('Enter input name:');
    if (name && name.trim() && !inputs[name]) {
        inputs[name.trim()] = '';
        updateInputSelect();
        switchInput(name.trim());
    } else if (inputs[name]) {
        alert('Input with that name already exists!');
    }
});

renameInputBtn.addEventListener('click', () => {
    if (currentInputId === 'default') {
        alert('Cannot rename default input!');
        return;
    }

    const newName = prompt('Enter new name:', currentInputId);
    if (newName && newName.trim() && newName !== currentInputId) {
        if (inputs[newName]) {
            alert('Input with that name already exists!');
            return;
        }
        inputs[newName.trim()] = inputs[currentInputId];
        delete inputs[currentInputId];
        currentInputId = newName.trim();
        updateInputSelect();
        saveToLocalStorage();
    }
});

deleteInputBtn.addEventListener('click', () => {
    if (currentInputId === 'default') {
        alert('Cannot delete default input!');
        return;
    }

    if (confirm(`Delete input "${currentInputId}"?`)) {
        delete inputs[currentInputId];
        currentInputId = 'default';
        updateInputSelect();
        switchInput('default');
    }
});

// ============= FILE MANAGEMENT =============
let savedFiles = { 'default': '' };
let currentFileId = 'default';
let hasUnsavedChanges = false;
let lastSavedContent = '';

function markAsChanged() {
    if (editor.value !== lastSavedContent) {
        hasUnsavedChanges = true;
        if (dirtyIndicator) {
            dirtyIndicator.style.color = '#fbbf24'; // Amber for unsaved
            dirtyIndicator.title = 'Unsaved changes';
        }
    } else {
        hasUnsavedChanges = false;
        if (dirtyIndicator) {
            dirtyIndicator.style.color = '#10b981'; // Green for saved
            dirtyIndicator.title = 'All changes saved';
        }
    }
}

function checkUnsavedChanges(action) {
    if (hasUnsavedChanges) {
        return confirm(`You have unsaved changes in "${currentFileId}". ${action} will discard these changes. Continue?`);
    }
    return true;
}

function updateScriptSelect() {
    // Build the YOUR FILES section
    const filesGroup = document.createElement('optgroup');
    filesGroup.label = '📁 YOUR FILES';
    Object.keys(savedFiles).forEach(id => {
        const option = document.createElement('option');
        option.value = 'file:' + id;
        
        // Check if this file is synced to a gist
        const hasGist = window.gistStorage && gistStorage.getGistIdForFile(id);
        option.textContent = hasGist ? `☁️ ${id}` : id;
        
        filesGroup.appendChild(option);
    });

    // Build the EXAMPLES section
    const examplesGroup = document.createElement('optgroup');
    examplesGroup.label = '📚 EXAMPLES';
    const exampleList = [
        ['hello', 'Hello World'],
        ['input_demo', 'Input Data Demo'],
        ['grid', 'Simple Grid'],
        ['checkerboard', 'Checkerboard'],
        ['spiral', 'Spiral Pattern'],
        ['wave_animation', '🎬 Wave Animation'],
        ['bouncing_ball', '🎬 Bouncing Ball'],
        ['recursive', 'Recursive Factorial'],
        ['benchmark', 'Benchmarking'],
        ['cube3d', '3D Cube'],
        ['checker3d', '3D Checkerboard'],
        ['spiral3d', '3D Spiral Tower'],
        ['rotating_cube', '🎬 3D Wave Animation'],
        ['mandelbrot', 'Mandelbrot Set']
    ];
    exampleList.forEach(([value, label]) => {
        const option = document.createElement('option');
        option.value = 'example:' + value;
        option.textContent = label;
        examplesGroup.appendChild(option);
    });

    // Rebuild the select
    scriptSelect.innerHTML = '';
    scriptSelect.appendChild(filesGroup);
    scriptSelect.appendChild(examplesGroup);
    scriptSelect.value = 'file:' + currentFileId;
}

function switchFile(fileId) {
    if (!checkUnsavedChanges('Switching files')) {
        // Reset select to current file
        scriptSelect.value = 'file:' + currentFileId;
        return;
    }

    // Don't save current file automatically - user must explicitly save
    // Switch to new file
    currentFileId = fileId;
    editor.value = savedFiles[currentFileId] || '';
    // Update Ace editor if it exists
    if (window.setEditorCode) {
        window.setEditorCode(savedFiles[currentFileId] || '');
    }
    scriptSelect.value = 'file:' + currentFileId;

    lastSavedContent = editor.value;
    hasUnsavedChanges = false;
    if (dirtyIndicator) {
        dirtyIndicator.style.color = '#10b981';
        dirtyIndicator.title = 'All changes saved';
    }
    updateHighlight();
    updateLineNumbers();
}

function saveFilesToLocalStorage() {
    try {
        savedFiles[currentFileId] = editor.value;
        lastSavedContent = editor.value;
        hasUnsavedChanges = false;
        if (dirtyIndicator) {
            dirtyIndicator.style.color = '#10b981';
            dirtyIndicator.title = 'All changes saved';
        }
        localStorage.setItem('gridlang_files', JSON.stringify(savedFiles));
        localStorage.setItem('gridlang_currentFile', currentFileId);
    } catch (e) {
        console.error('Failed to save files to localStorage:', e);
    }
}

function loadFilesFromLocalStorage() {
    try {
        const saved = localStorage.getItem('gridlang_files');
        const savedCurrent = localStorage.getItem('gridlang_currentFile');

        if (saved !== null) {
            savedFiles = JSON.parse(saved);
            updateScriptSelect();
        }

        // Only load the current file if no URL code is being loaded
        const params = new URLSearchParams(window.location.search);
        const hasUrlCode = params.get('code');

        if (!hasUrlCode && savedCurrent !== null && savedFiles[savedCurrent] !== undefined) {
            currentFileId = savedCurrent;
            scriptSelect.value = 'file:' + currentFileId;
            editor.value = savedFiles[currentFileId];
            // Update Ace editor if it exists
            if (window.setEditorCode) {
                window.setEditorCode(savedFiles[currentFileId]);
            }
            lastSavedContent = editor.value;
            hasUnsavedChanges = false;
            if (dirtyIndicator) {
                dirtyIndicator.style.color = '#10b981';
                dirtyIndicator.title = 'All changes saved';
            }
            updateHighlight();
            updateLineNumbers();
        }
    } catch (e) {
        console.error('Failed to load files from localStorage:', e);
    }
}

scriptSelect.addEventListener('change', (e) => {
    const selection = e.target.value;
    if (!selection) return;

    if (selection.startsWith('file:')) {
        // User selected a saved file
        const fileId = selection.substring(5); // Remove 'file:' prefix
        switchFile(fileId);
    } else if (selection.startsWith('example:')) {
        // User selected an example
        const exampleId = selection.substring(8); // Remove 'example:' prefix
        if (examples[exampleId]) {
            if (!checkUnsavedChanges('Loading an example')) {
                // Reset select to current file
                scriptSelect.value = 'file:' + currentFileId;
                return;
            }

            editor.value = examples[exampleId];
            // Update Ace editor if it exists
            if (window.setEditorCode) {
                window.setEditorCode(examples[exampleId]);
            }
            lastSavedContent = editor.value;
            hasUnsavedChanges = false;
            if (dirtyIndicator) {
                dirtyIndicator.style.color = '#10b981';
                dirtyIndicator.title = 'All changes saved';
            }
            updateHighlight();
            updateLineNumbers();

            // Auto-switch mode based on example name
            if (exampleId.includes('3d') || exampleId.includes('cube')) {
                switchMode('3d');
            } else {
                switchMode('2d');
            }

            // Keep showing the example name in selector
            scriptSelect.value = 'example:' + exampleId;
        }
    }
});

saveFileBtn.addEventListener('click', () => {
    savedFiles[currentFileId] = editor.value;
    saveFilesToLocalStorage();
    // No alert - just update the dirty indicator
});

saveAsBtn.addEventListener('click', () => {
    const name = prompt('Enter file name:');
    if (name && name.trim()) {
        const trimmedName = name.trim();
        savedFiles[trimmedName] = editor.value;
        currentFileId = trimmedName;
        lastSavedContent = editor.value;
        hasUnsavedChanges = false;
        if (dirtyIndicator) {
            dirtyIndicator.style.color = '#10b981';
            dirtyIndicator.title = 'All changes saved';
        }
        updateScriptSelect();
        saveFilesToLocalStorage();
    }
});

renameFileBtn.addEventListener('click', () => {
    if (currentFileId === 'default') {
        alert('Cannot rename default file!');
        return;
    }

    const newName = prompt('Enter new name:', currentFileId);
    if (newName && newName.trim() && newName !== currentFileId) {
        if (savedFiles[newName]) {
            alert('File with that name already exists!');
            return;
        }
        savedFiles[newName.trim()] = savedFiles[currentFileId];
        delete savedFiles[currentFileId];
        currentFileId = newName.trim();
        updateScriptSelect();
        saveFilesToLocalStorage();
    }
});

deleteFileBtn.addEventListener('click', () => {
    if (currentFileId === 'default') {
        alert('Cannot delete default file!');
        return;
    }

    if (confirm(`Delete file "${currentFileId}"?`)) {
        delete savedFiles[currentFileId];
        currentFileId = 'default';
        updateScriptSelect();
        switchFile('default');
    }
});

// Horizontal resizer (code/input)
let isResizingHorizontal = false;
let startYHorizontal = 0;
let startCodeHeight = 0;
let startInputHeight = 0;

horizontalResizer.addEventListener('mousedown', (e) => {
    isResizingHorizontal = true;
    startYHorizontal = e.clientY;
    startCodeHeight = codeSection.offsetHeight;
    startInputHeight = inputSection.offsetHeight;
    document.body.style.cursor = 'ns-resize';
    document.body.style.userSelect = 'none';
    e.preventDefault();
});

document.addEventListener('mousemove', (e) => {
    if (!isResizingHorizontal) return;

    const delta = e.clientY - startYHorizontal;
    const newCodeHeight = startCodeHeight + delta;
    const newInputHeight = startInputHeight - delta;

    if (newCodeHeight >= 200 && newInputHeight >= 100) {
        codeSection.style.flex = 'none';
        codeSection.style.height = newCodeHeight + 'px';
        inputSection.style.height = newInputHeight + 'px';
    }
});

document.addEventListener('mouseup', () => {
    if (isResizingHorizontal) {
        isResizingHorizontal = false;
        document.body.style.cursor = '';
        document.body.style.userSelect = '';
    }
});

// Load saved data on startup
loadFromLocalStorage();
loadFilesFromLocalStorage(); // This now checks for URL params internally
updateInputSelect();
updateScriptSelect();

// Load code from URL if present (after files are loaded)
loadFromURL();

// Warn on page unload if there are unsaved changes
window.addEventListener('beforeunload', (e) => {
    if (hasUnsavedChanges) {
        e.preventDefault();
        e.returnValue = 'You have unsaved changes. Are you sure you want to leave?';
        return e.returnValue;
    }
});

// Syntax highlighting using Prism
function updateHighlight() {
    const code = editor.value;
    highlightCode.textContent = code;
    Prism.highlightElement(highlightCode);
}

// Sync scrolling
function syncScroll() {
    highlight.scrollTop = editor.scrollTop;
    highlight.scrollLeft = editor.scrollLeft;
    lineNumbers.scrollTop = editor.scrollTop;
}

// Update line numbers
function updateLineNumbers() {
    const lines = editor.value.split('\n');
    const lineCount = lines.length;
    let html = '';
    for (let i = 1; i <= lineCount; i++) {
        html += i + '\n';
    }
    lineNumbers.textContent = html;
}

// Jump to a specific line (for error navigation)
function jumpToLine(lineNumber) {
    const lines = editor.value.split('\n');
    if (lineNumber < 1 || lineNumber > lines.length) return;

    // Calculate position of the line
    let position = 0;
    for (let i = 0; i < lineNumber - 1; i++) {
        position += lines[i].length + 1; // +1 for newline
    }

    // Set cursor and select the error line
    editor.focus();
    editor.setSelectionRange(position, position + lines[lineNumber - 1].length);

    // Scroll to make the line visible
    const lineHeight = parseFloat(getComputedStyle(editor).lineHeight);
    const scrollTop = (lineNumber - 1) * lineHeight - editor.clientHeight / 2;
    editor.scrollTop = Math.max(0, scrollTop);
}

// Override Prism to highlight our built-in functions and keywords
Prism.languages.insertBefore('python', 'function', {
    'bigint-literal': {
        pattern: /\b\d+L\b/,
        alias: 'number'
    },
    'builtin-function': {
        pattern: /\b(gfx|ui|input|file|time|rand|task|debug|search|math|hash|Counter|Chan|Stack|Queue|Deque|PriorityQueue|Set|Point|Map|sort|print|range|len|append|str|int|bigint|float|bool|slice|split|join|upper|lower|trim|replace|starts_with|ends_with|startsWith|endsWith|contains|index_of|indexOf|char_at|char_code|from_char_code|repeat|reverse|insert|removeAt|clear|count|abs|sqrt|pow|floor|ceil|round|sin|cos|tan|min|max)(?=\s*\()/,
        alias: 'function'
    }
});

// Override Python's def keyword with func for GridLang
Prism.languages.python.keyword = /\b(?:and|as|assert|async|await|break|case|class|continue|else|elif|except|exec|finally|for|from|global|if|import|in|is|lambda|match|nonlocal|not|or|pass|print|raise|return|try|while|with|yield|func|var)\b/;

// Highlight and scroll sync (handled in autocomplete input handler now for highlight)
editor.addEventListener('scroll', syncScroll);

// Initial highlight
updateHighlight();
updateLineNumbers();

const examples = {
    hello: `# Hello World
print("Hello, GridLang!")
print("2 + 2 =", 2 + 2)

var arr = [1, 2, 3, 4, 5]
print("Array:", arr)
print("Sum:", arr[0] + arr[1] + arr[2] + arr[3] + arr[4])`,

    input_demo: `# Input Data Demo
# Try adding input data in the Input panel below!
# Example input:
# 5
# 10
# 15
# 20

# Read from active input
var raw = input.text()
print("Raw input:", raw)
print("")

# Read from named input file
var data1 = input.text("data1")
print("Data1:", data1)
print("")

# Read as lines (from active or named input)
var lines = input.lines()
print("Lines:", lines.len())
for line in lines {
    print("  ", line)
}
print("")

# Read as integer grid (space-separated)
# Input: 1 2 3
#        4 5 6
var grid = input.grid("int")
print("Int grid:", grid)
print("")

# Read from specific named input file
var grid2 = input.grid("int", " ", "data2")
print("Grid from data2:", grid2)`,

    grid: `# Simple Grid Drawing
gfx.canvas.init(10, 40)

# Color some cells
gfx.canvas.cell(0, 0, "#ff0000")
gfx.canvas.cell(0, 9, "#00ff00")
gfx.canvas.cell(9, 0, "#0000ff")
gfx.canvas.cell(9, 9, "#ffff00")
gfx.canvas.cell(5, 5, "#ff00ff")

print("Grid complete!")`,

    checkerboard: `# Checkerboard Pattern
gfx.canvas.init(20, 30)

for i in range(20) {
    for j in range(20) {
        if (i + j) % 2 == 0 {
            gfx.canvas.cell(i, j, "#4ec9b0")
        } else {
            gfx.canvas.cell(i, j, "#ce9178")
        }
    }
}

print("Checkerboard complete!")`,

    spiral: `# Spiral Pattern
gfx.canvas.init(40, 15)

func spiral(n) {
    var x = n / 2
    var y = n / 2
    var steps = 1
    
    for i in range(n * n) {
        gfx.canvas.cell(y.floor(), x.floor(), gfx.hsl(i * 360 / (n * n), 70, 50))
        
        if i % steps == 0 {
            if i % (steps * 2) == 0 {
                steps = steps + 1
            }
        }
        
        var dx = (i * 0.1).cos() * 0.5
        var dy = (i * 0.1).sin() * 0.5
        x = x + dx
        y = y + dy
    }
}

spiral(40)
print("Spiral complete!")`,

    recursive: `# Recursive Factorial
func factorial(n) {
    if n <= 1 {
        return 1
    }
    return n * factorial(n - 1)
}

print("Factorial of 5:", factorial(5))
print("Factorial of 10:", factorial(10))
print("Factorial of 15:", factorial(15))

# Fibonacci
func fib(n) {
    if n <= 1 {
        return n
    }
    return fib(n - 1) + fib(n - 2)
}

print("Fibonacci 10:", fib(10))
print("Fibonacci 15:", fib(15))

# Visualize factorials
gfx.canvas.init(10, 30)
for i in range(10) {
    for j in range(10) {
        var val = factorial(i + 1) % 256
        gfx.canvas.cell(i, j, gfx.rgb(val, 100, 150))
    }
}`,

    benchmark: `# Performance Benchmarking
print("=== GridLang Benchmarking Demo ===")
print("")

# Simple fibonacci function
func fib(n) {
    if n <= 1 {
        return n
    }
    return fib(n - 1) + fib(n - 2)
}

# Test different values
print("Computing Fibonacci numbers...")
print("fib(10) =", fib(10))
print("fib(15) =", fib(15))
print("fib(20) =", fib(20))
print("")

# Benchmark fibonacci
print("Benchmarking fib(10):")
var start = time.clock()
var result = fib(10)
var end = time.clock()
print("Result:", result)
print("Time:", (end - start), "seconds")
print("")

print("Benchmarking fib(15):")
start = time.clock()
result = fib(15)
end = time.clock()
print("Result:", result)
print("Time:", (end - start), "seconds")
print("")

print("Benchmarking fib(20):")
start = time.clock()
result = fib(20)
end = time.clock()
print("Result:", result)
print("Time:", (end - start), "seconds")
print("")

# Using benchmark function
print("Using time.bench() function:")

func test_fib_10() {
    fib(10)
}

func test_fib_15() {
    fib(15)
}

time.bench(test_fib_10, 100)
time.bench(test_fib_15, 10)

# Benchmark array operations
print("")
print("Array operations:")

func array_test() {
    var arr = []
    for i in range(1000) {
        arr.push(i)
    }
}

time.bench(array_test, 10)`,

    cube3d: `# 3D Cube (Switch to 3D mode!)
gfx.voxel.init(7, 10)

# Draw a simple cube
var size = 5
for x in range(size) {
    for y in range(size) {
        for z in range(size) {
            # Only draw edges of cube
            if x == 0 or x == size-1 or y == 0 or y == size-1 or z == 0 or z == size-1 {
                gfx.voxel.set(x, y, z, "#4ec9b0")
            }
        }
    }
}

print("3D Cube complete!")
print("Use mouse to rotate, pan, zoom")`,

    checker3d: `# 3D Checkerboard (Switch to 3D mode!)
gfx.voxel.init(6, 9)

var size = 10
for x in range(size) {
    for y in range(size) {
        for z in range(size) {
            if (x + y + z) % 2 == 0 {
                gfx.voxel.set(x, y, z, "#4ec9b0")
            } else {
                gfx.voxel.set(x, y, z, "#ce9178")
            }
        }
    }
}

print("3D Checkerboard complete!")`,

    spiral3d: `# 3D Spiral Tower (Switch to 3D mode!)
gfx.voxel.init(5, 8)

var height = 30
var radius = 8

for i in range(height) {
    var angle = i * 0.5
    var x = (angle.cos() * radius).floor() + 10
    var z = (angle.sin() * radius).floor() + 10
    var y = i
    
    # Color gradient based on height
    var hue = (i * 360 / height)
    gfx.voxel.set(x, y, z, gfx.hsl(hue, 80, 60))
}

print("Spiral tower complete!")`,

    mandelbrot: `# Mandelbrot Set
var width = 80
var height = 60
gfx.canvas.init([height, width], 8)

var max_iter = 50

for py in range(height) {
    for px in range(width) {
        var x0 = (px / width) * 3.5 - 2.5
        var y0 = (py / height) * 2.0 - 1.0
        
        var x = 0
        var y = 0
        var iteration = 0
        
        while x*x + y*y <= 4 and iteration < max_iter {
            var xtemp = x*x - y*y + x0
            y = 2*x*y + y0
            x = xtemp
            iteration = iteration + 1
        }
        
        if iteration < max_iter {
            var color = gfx.hsl(iteration * 360 / max_iter, 80, 50)
            gfx.canvas.cell(py, px, color)
        } else {
            gfx.canvas.cell(py, px, "#000000")
        }
    }
}

print("Mandelbrot set complete!")`,

    wave_animation: `# Wave Animation (2D)
gfx.canvas.init(30, 20)

func draw_wave(t) {
    gfx.canvas.clear()
    
    for x in range(30) {
        # Calculate wave height
        var wave_height = (x * 0.3 + t * 2).sin() * 5 + 15
        var y = wave_height.floor()
        
        # Draw water column
        for dy in range(y, 30) {
            var brightness = 40 + dy * 2
            gfx.canvas.cell(dy, x, gfx.hsl(200, 80, brightness))
        }
    }
}

gfx.anim.run(draw_wave, 30)
print("Wave animation started! Run again to restart.")`,

    bouncing_ball: `# Bouncing Ball Animation (2D)
gfx.canvas.init(20, 15)

# Ball state with JS-style object syntax
var state = {x: 10.0, y: 5.0, vx: 0.3, vy: 0.2, gravity: 0.02}

func draw_frame(t) {
    gfx.canvas.clear()
    
    # Update physics - dot notation!
    state.vy = state.vy + state.gravity
    state.x = state.x + state.vx
    state.y = state.y + state.vy
    
    # Bounce off walls
    if state.x < 0 or state.x >= 20 {
        state.vx = -state.vx
        state.x = max(0, min(19, state.x))
    }
    if state.y >= 20 {
        state.vy = -state.vy * 0.8  # Energy loss
        state.y = 20
    }
    
    # Draw ball
    var ball_x = state.x.floor()
    var ball_y = state.y.floor()
    gfx.canvas.cell(ball_y, ball_x, "#ff6b6b")
    
    # Draw trail
    if ball_x > 0 {
        gfx.canvas.cell(ball_y, ball_x - 1, "#ff6b6b80")
    }
}

gfx.anim.run(draw_frame, 60)
print("Ball animation started!")`,

    rotating_cube: `# 3D Wave Animation (Switch to 3D mode!)
gfx.voxel.init(5, 8)

var width = 20
var depth = 20

func draw_wave(t) {
    for x in range(width) {
        for z in range(depth) {
            # Calculate wave height using sine waves
            var wave1 = (x * 0.3 + t * 2).sin() * 3
            var wave2 = (z * 0.3 + t * 2).cos() * 3
            var height = ((wave1 + wave2) / 2).floor() + 8
            
            # Draw only the top voxel
            var hue = (height * 20 + t * 30) % 360
            var brightness = 50 + height * 3
            gfx.voxel.set(x, height, z, gfx.hsl(hue, 80, brightness))
        }
    }
}

# gfx.anim.run() with clear3d and batch3d options
gfx.anim.run(draw_wave, 30, { clear3d: true })
print("3D Wave animation started!")
print("Use mouse to rotate, pan, zoom")`,

    mandelbrot: `# Mandelbrot Set
var width = 80
var height = 60
gfx.canvas.init([height, width], 8)

var max_iter = 50

for py in range(height) {
    for px in range(width) {
        var x0 = (px / width) * 3.5 - 2.5
        var y0 = (py / height) * 2.0 - 1.0
        
        var x = 0
        var y = 0
        var iteration = 0
        
        while x*x + y*y <= 4 and iteration < max_iter {
            var xtemp = x*x - y*y + x0
            y = 2*x*y + y0
            x = xtemp
            iteration = iteration + 1
        }
        
        if iteration < max_iter {
            var color = gfx.hsl(iteration * 360 / max_iter, 80, 50)
            gfx.canvas.cell(py, px, color)
        } else {
            gfx.canvas.cell(py, px, "#000000")
        }
    }
}

print("Mandelbrot set complete!")`
};

function runCode() {
    // Auto-save if we are editing a file (not an example)
    if (scriptSelect.value && scriptSelect.value.startsWith('file:')) {
        saveFilesToLocalStorage();
    }

    const code = editor.value;
    consoleEl.innerHTML = '';
    const startTime = performance.now();

    // Stop any run still going
    if (currentInterpreter) currentInterpreter.terminate();
    clearErrorHighlight();

    const vm = currentInterpreter = new GoVM({ canvas, canvas3d, consoleEl, canvasContainer, onMode: switchMode });
    vm.debugEnabled = debugCheckbox.checked;
    vm.scriptArgs = urlScriptArgs();
    vm.onControlsChange = (shapeChanged) => { if (shapeChanged) buildTransport(); else updateTransport(); };
    vm.onAnimationStop = buildTransport;

    // The run button becomes a stop button while the script (or its animation) is running
    runBtn.textContent = '⏹';
    runBtn.title = 'Stop';
    runBtn.style.backgroundColor = '#dc2626';
    runBtn.style.color = 'white';

    vm.start(code, inputs[currentInputId] || '', inputs).then((errorText) => {
        if (currentInterpreter !== vm) return; // a newer run took over
        resetRunButton();
        const formattedTime = formatExecutionTime(performance.now() - startTime);
        if (!errorText) {
            vm.appendConsole(`\n✓ Completed in ${formattedTime}\n`, '#10b981');
        } else {
            vm.appendConsole(errorText + '\n', '#f48771');
            vm.appendConsole(`\n✗ Failed after ${formattedTime}\n`, '#ef4444');
            const lineMatch = errorText.match(/at line (\d+)/);
            if (lineMatch) {
                const errorLine = parseInt(lineMatch[1]);
                highlightErrorLine(errorLine);
                jumpToLine(errorLine);
            }
        }
        buildTransport();
    });
}

function formatExecutionTime(ms) {
    if (ms < 1) {
        return `${(ms * 1000).toFixed(2)}µs`;
    } else if (ms < 1000) {
        return `${ms.toFixed(2)}ms`;
    } else if (ms < 60000) {
        return `${(ms / 1000).toFixed(2)}s`;
    } else {
        const minutes = Math.floor(ms / 60000);
        const seconds = ((ms % 60000) / 1000).toFixed(2);
        return `${minutes}m ${seconds}s`;
    }
}

// ---- animation bar: restart / step / play-pause / speed buttons + ui.select dropdowns ----
const TRANSPORT_SVG = {
    rest: '<path d="M12 5V1L6 6l6 5V7a6 6 0 1 1-6 6H4a8 8 0 1 0 8-8z"/>',
    prev: '<path d="M20 4L9 12l11 8zM4 4h3v16H4z"/>',
    play: '<path d="M7 4l13 8-13 8z"/>',
    pause: '<path d="M6 4h4v16H6zM14 4h4v16h-4z"/>',
    next: '<path d="M4 4l11 8-11 8zM17 4h3v16h-3z"/>',
    slow: '<path d="M5 11h14v2H5z"/>',
    fast: '<path d="M5 11h14v2H5zM11 5h2v14h-2z"/>'
};

function urlScriptArgs() {
    const out = {};
    for (const [k, v] of new URLSearchParams(location.search)) {
        if (k.startsWith('arg.')) out[k.slice(4)] = v;
    }
    return out;
}

function transportButton(name, title, action) {
    const b = document.createElement('button');
    b.className = 'small';
    b.title = title;
    b.dataset.icon = name;
    b.innerHTML = `<svg viewBox="0 0 24 24">${TRANSPORT_SVG[name]}</svg>`;
    b.addEventListener('click', () => { action(); updateTransport(); });
    return b;
}

function buildTransport() {
    const vm = currentInterpreter;
    const bar = document.getElementById('transport');
    if (!vm || !bar) return;
    if (!vm.controls.length && !vm.animationRunning) { bar.hidden = true; return; }
    bar.hidden = false;
    const btns = document.getElementById('transportBtns');
    btns.textContent = '';
    btns.appendChild(transportButton('rest', 'Restart (R)', () => vm.clockRestart()));
    btns.appendChild(transportButton('prev', 'Step back (,)', () => vm.clockStep(-1)));
    const pp = transportButton('play', 'Play / pause (P)', () => vm.clockTogglePause());
    pp.id = 'transportPlay';
    btns.appendChild(pp);
    btns.appendChild(transportButton('next', 'Step forward (.)', () => vm.clockStep(1)));
    btns.appendChild(transportButton('slow', 'Slower (-)', () => vm.clockFaster(false)));
    const sp = document.createElement('span');
    sp.className = 'tspeed';
    sp.id = 'transportSpeed';
    btns.appendChild(sp);
    btns.appendChild(transportButton('fast', 'Faster (+)', () => vm.clockFaster(true)));

    const sel = document.getElementById('transportSel');
    sel.textContent = '';
    for (const c of vm.controls) {
        const label = document.createElement('label');
        label.append(c.name + ' ');
        const select = document.createElement('select');
        c.labels.forEach((l, i) => {
            const o = document.createElement('option');
            o.value = i;
            o.textContent = l;
            select.appendChild(o);
        });
        select.value = c.cur;
        select.addEventListener('change', () => vm.controlSet(c.name, parseInt(select.value, 10)));
        label.appendChild(select);
        sel.appendChild(label);
    }
    updateTransport();
}

function updateTransport() {
    const vm = currentInterpreter;
    const pp = document.getElementById('transportPlay');
    if (!vm || !pp) return;
    const icon = vm.vclock.paused ? 'play' : 'pause';
    if (pp.dataset.icon !== icon) {
        pp.dataset.icon = icon;
        pp.innerHTML = `<svg viewBox="0 0 24 24">${TRANSPORT_SVG[icon]}</svg>`;
    }
    const speed = document.getElementById('transportSpeed');
    if (speed) speed.textContent = `${Number(vm.vclock.speed.toPrecision(2))}x`;
}

document.addEventListener('keydown', (e) => {
    const vm = currentInterpreter;
    if (!vm || (!vm.animationRunning && !vm.controls.length)) return;
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const t = e.target;
    if (t && (/^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName) || t.isContentEditable)) return;
    const keys = {
        p: () => vm.clockTogglePause(), ',': () => vm.clockStep(-1), '.': () => vm.clockStep(1),
        '=': () => vm.clockFaster(true), '+': () => vm.clockFaster(true), '-': () => vm.clockFaster(false),
        r: () => vm.clockRestart()
    };
    const fn = keys[e.key.toLowerCase()];
    if (fn) { e.preventDefault(); fn(); updateTransport(); }
});

function resetRunButton() {
    runBtn.textContent = '▶';
    runBtn.title = 'Run (Ctrl+Enter)';
    runBtn.style.backgroundColor = '';
    runBtn.style.color = '';
}

function stopAnimation() {
    const vm = currentInterpreter;
    if (!vm) return;
    vm.stop(); // ends an animation at its next frame
    setTimeout(() => { if (currentInterpreter === vm) vm.terminate(); }, 400); // a compute loop cannot hear it
    const line = document.createElement('div');
    line.className = 'console-line output';
    line.textContent = 'Stopped.';
    consoleEl.appendChild(line);
}

function clearCanvas() {
    // Clear 2D canvas
    const ctx = canvas.getContext('2d');
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    canvas.width = 600;
    canvas.height = 400;

    canvas3d.getContext('2d').clearRect(0, 0, canvas3d.width, canvas3d.height);
}

runBtn.addEventListener('click', () => {
    // Check if we're in stop mode (animation running)
    if (currentInterpreter && !currentInterpreter.finished) {
        stopAnimation();
    } else {
        runCode();
    }
});
clearBtn.addEventListener('click', clearCanvas);

// Debug button toggle
debugBtn.addEventListener('click', () => {
    debugCheckbox.checked = !debugCheckbox.checked;
    updateDebugButtonStyle();
});

function updateDebugButtonStyle() {
    if (debugCheckbox.checked) {
        debugBtn.style.background = '#0e639c';
    } else {
        debugBtn.style.background = '#6c6c6c';
    }
}
updateDebugButtonStyle(); // Set initial state

// Resizer functionality
const resizer = document.getElementById('resizer');
const consolePanel = document.getElementById('console');

let isResizing = false;
let startY = 0;
let startCanvasHeight = 0;
let startConsoleHeight = 0;

resizer.addEventListener('mousedown', (e) => {
    isResizing = true;
    startY = e.clientY;
    startCanvasHeight = canvasContainer.offsetHeight;
    startConsoleHeight = consolePanel.offsetHeight;
    document.body.style.cursor = 'ns-resize';
    document.body.style.userSelect = 'none';
    e.preventDefault();
});

document.addEventListener('mousemove', (e) => {
    if (!isResizing) return;

    const delta = e.clientY - startY;
    const newCanvasHeight = startCanvasHeight + delta;
    const newConsoleHeight = startConsoleHeight - delta;

    // Minimum heights
    if (newCanvasHeight >= 100 && newConsoleHeight >= 50) {
        canvasContainer.style.flex = 'none';
        canvasContainer.style.height = newCanvasHeight + 'px';
        consolePanel.style.height = newConsoleHeight + 'px';
    }
});

document.addEventListener('mouseup', () => {
    if (isResizing) {
        isResizing = false;
        document.body.style.cursor = '';
        document.body.style.userSelect = '';
    }
});

// Keyboard shortcuts setup
function setupKeyboardShortcuts(aceInstance) {
    if (!aceInstance) return;

    // Run Code: Ctrl+Enter (Cmd+Enter on Mac)
    aceInstance.commands.addCommand({
        name: 'runCode',
        bindKey: { win: 'Ctrl-Enter', mac: 'Command-Enter' },
        exec: function (editor) {
            console.log('Shortcut: Run Code');
            // Trigger the run button click to reuse logic (animation handling etc)
            runBtn.click();
        },
        readOnly: true // Allow in read only mode if needed
    });

    // Save File: Ctrl+S (Cmd+S on Mac)
    aceInstance.commands.addCommand({
        name: 'saveFile',
        bindKey: { win: 'Ctrl-S', mac: 'Command-S' },
        exec: function (editor) {
            console.log('Shortcut: Save File');
            saveFileBtn.click();
            // Prevent browser save dialog
            return true;
        },
        readOnly: true
    });

    // Cut or Remove Line: Ctrl+X (Cmd+X on Mac)
    // If selection is empty, remove line. If selection exists, perform standard cut.
    aceInstance.commands.addCommand({
        name: 'cutOrRemoveLine',
        bindKey: { win: 'Ctrl-X', mac: 'Command-X' },
        exec: function (editor) {
            if (editor.selection.isEmpty()) {
                editor.removeLines();
                return true;
            }
            // If selection exists, return false to let Ace handle the default behavior (Cut)
            return false;
        },
        readOnly: false
    });


    // --- VS Code Compatibility ---

    // Move Line Up: Alt+Up
    aceInstance.commands.addCommand({
        name: 'moveLineUp',
        bindKey: { win: 'Alt-Up', mac: 'Option-Up' },
        exec: function (editor) { editor.execCommand('movelinesup'); },
        readOnly: false
    });

    // Move Line Down: Alt+Down
    aceInstance.commands.addCommand({
        name: 'moveLineDown',
        bindKey: { win: 'Alt-Down', mac: 'Option-Down' },
        exec: function (editor) { editor.execCommand('movelinesdown'); },
        readOnly: false
    });

    // Copy Line Up: Shift+Alt+Up
    aceInstance.commands.addCommand({
        name: 'copyLineUp',
        bindKey: { win: 'Shift-Alt-Up', mac: 'Shift-Option-Up' },
        exec: function (editor) { editor.execCommand('copylinesup'); },
        readOnly: false
    });

    // Copy Line Down: Shift+Alt+Down
    aceInstance.commands.addCommand({
        name: 'copyLineDown',
        bindKey: { win: 'Shift-Alt-Down', mac: 'Shift-Option-Down' },
        exec: function (editor) { editor.execCommand('copylinesdown'); },
        readOnly: false
    });

    // Delete Line: Ctrl+Shift+K
    aceInstance.commands.addCommand({
        name: 'deleteLineVSCode',
        bindKey: { win: 'Ctrl-Shift-K', mac: 'Command-Shift-K' },
        exec: function (editor) { editor.execCommand('removeline'); },
        readOnly: false
    });

    // Select Next Occurrence (Multi-cursor): Ctrl+D
    aceInstance.commands.addCommand({
        name: 'selectNextOccurrence',
        bindKey: { win: 'Ctrl-D', mac: 'Command-D' },
        exec: function (editor) { editor.execCommand('selectMoreAfter'); },
        readOnly: false
    });

    console.log('✓ Keyboard shortcuts initialized');
}

// Listen for Ace Editor ready event
window.addEventListener('GridLangAceReady', (e) => {
    console.log('GridLangAceReady received');
    setupKeyboardShortcuts(e.detail.editor);
});

// Fallback: Check if already loaded (race condition safety)
if (window.aceEditor) {
    setupKeyboardShortcuts(window.aceEditor);
}

// Don't auto-run code on load - user must explicitly run

// ============= GITHUB GIST INTEGRATION =============

// Get UI elements for gist functionality
const gistConfigModal = document.getElementById('gistConfigModal');
const gistBrowserModal = document.getElementById('gistBrowserModal');
const gistConfigBtn = document.getElementById('gistConfigBtn');
const gistSyncBtn = document.getElementById('gistSyncBtn');
const gistLoadBtn = document.getElementById('gistLoadBtn');
const gistStatus = document.getElementById('gistStatus');
const githubToken = document.getElementById('githubToken');
const showTokenCheckbox = document.getElementById('showToken');
const saveGistConfigBtn = document.getElementById('saveGistConfigBtn');
const testGistConnectionBtn = document.getElementById('testGistConnectionBtn');
const closeGistConfigBtn = document.getElementById('closeGistConfigBtn');
const gistList = document.getElementById('gistList');
const refreshGistListBtn = document.getElementById('refreshGistListBtn');
const closeGistBrowserBtn = document.getElementById('closeGistBrowserBtn');

// Update gist status indicator
function updateGistStatus() {
    if (!window.gistStorage) return;
    
    const gistId = gistStorage.getGistIdForFile(currentFileId);
    if (gistId) {
        gistStatus.textContent = '☁️ Synced';
        gistStatus.style.color = '#10b981';
        gistStatus.title = `Linked to gist: ${gistId}`;
    } else {
        gistStatus.textContent = '';
        gistStatus.title = 'Not synced to GitHub';
    }
    
    // Update the file dropdown to show cloud icon
    updateScriptSelect();
}

// Show gist config modal
gistConfigBtn.addEventListener('click', () => {
    if (!window.gistStorage) {
        showToast('Gist storage not available', 'error');
        return;
    }
    
    githubToken.value = gistStorage.getToken();
    gistConfigModal.classList.add('show');
});

// Close gist config modal
closeGistConfigBtn.addEventListener('click', () => {
    gistConfigModal.classList.remove('show');
});

// Toggle token visibility
showTokenCheckbox.addEventListener('change', (e) => {
    githubToken.type = e.target.checked ? 'text' : 'password';
});

// Save GitHub token
saveGistConfigBtn.addEventListener('click', () => {
    const token = githubToken.value.trim();
    if (!token) {
        showToast('Please enter a valid token', 'error');
        return;
    }
    
    gistStorage.setToken(token);
    showToast('GitHub token saved successfully! ✓');
    gistConfigModal.classList.remove('show');
});

// Test GitHub connection
testGistConnectionBtn.addEventListener('click', async () => {
    const token = githubToken.value.trim();
    if (!token) {
        showToast('Please enter a token first', 'error');
        return;
    }
    
    gistStorage.setToken(token);
    testGistConnectionBtn.disabled = true;
    testGistConnectionBtn.textContent = 'Testing...';
    
    try {
        await gistStorage.listGists(1, 1);
        showToast('Connection successful! ✓');
    } catch (error) {
        showToast(`Connection failed: ${error.message}`, 'error');
    } finally {
        testGistConnectionBtn.disabled = false;
        testGistConnectionBtn.textContent = '🔍 Test Connection';
    }
});

// Save current file to GitHub Gist
gistSyncBtn.addEventListener('click', async () => {
    if (!window.gistStorage) {
        showToast('Gist storage not available', 'error');
        return;
    }
    
    if (!gistStorage.hasToken()) {
        showToast('Please configure your GitHub token first', 'error');
        gistConfigModal.classList.add('show');
        return;
    }
    
    const code = editor.value;
    if (!code || !code.trim()) {
        showToast('Cannot save empty file', 'error');
        return;
    }
    
    gistSyncBtn.disabled = true;
    gistSyncBtn.textContent = '☁️⏳';
    
    try {
        const gistId = gistStorage.getGistIdForFile(currentFileId);
        const result = await gistStorage.saveFile(currentFileId, code, gistId);
        
        // Map this file to the gist
        gistStorage.mapFileToGist(currentFileId, result.id);
        
        updateGistStatus();
        showToast(`Saved to GitHub Gist! ✓`);
        
        // Optionally show the gist URL
        console.log('Gist URL:', result.url);
    } catch (error) {
        showToast(`Failed to save to gist: ${error.message}`, 'error');
        console.error('Gist save error:', error);
    } finally {
        gistSyncBtn.disabled = false;
        gistSyncBtn.textContent = '☁️↑';
    }
});

// Browse and load from GitHub Gists
gistLoadBtn.addEventListener('click', async () => {
    if (!window.gistStorage) {
        showToast('Gist storage not available', 'error');
        return;
    }
    
    if (!gistStorage.hasToken()) {
        showToast('Please configure your GitHub token first', 'error');
        gistConfigModal.classList.add('show');
        return;
    }
    
    gistBrowserModal.classList.add('show');
    await loadGistList();
});

// Close gist browser modal
closeGistBrowserBtn.addEventListener('click', () => {
    gistBrowserModal.classList.remove('show');
});

// Refresh gist list
refreshGistListBtn.addEventListener('click', async () => {
    await loadGistList();
});

// Load and display list of gists
async function loadGistList() {
    gistList.innerHTML = '<p style="text-align: center; color: #858585;">Loading...</p>';
    refreshGistListBtn.disabled = true;
    
    try {
        const gists = await gistStorage.listGists(50, 1);
        
        if (gists.length === 0) {
            gistList.innerHTML = '<p style="text-align: center; color: #858585;">No gists found. Create one by saving a file!</p>';
            return;
        }
        
        gistList.innerHTML = '';
        gists.forEach(gist => {
            const item = document.createElement('div');
            item.className = 'gist-item';
            
            const title = document.createElement('div');
            title.className = 'gist-item-title';
            const icon = gist.hasGridFile ? '📄 ' : '📝 ';
            title.textContent = icon + (gist.description || 'Untitled');
            
            const info = document.createElement('div');
            info.className = 'gist-item-info';
            const updated = new Date(gist.updated_at).toLocaleString();
            const fileInfo = gist.filename ? `${gist.filename} • ` : '';
            info.textContent = `${fileInfo}Updated: ${updated} • ${gist.public ? 'Public' : 'Private'}`;
            
            item.appendChild(title);
            item.appendChild(info);
            
            item.addEventListener('click', () => loadGistIntoEditor(gist.id, gist.filename));
            
            gistList.appendChild(item);
        });
        
        console.log(`Loaded ${gists.length} gists`);
    } catch (error) {
        gistList.innerHTML = `<p style="text-align: center; color: #f48771;">Error: ${error.message}</p>`;
        showToast(`Failed to load gists: ${error.message}`, 'error');
    } finally {
        refreshGistListBtn.disabled = false;
    }
}

// Load a specific gist into the editor
async function loadGistIntoEditor(gistId, filename) {
    try {
        const gist = await gistStorage.getGist(gistId);
        
        if (!checkUnsavedChanges('Loading a gist')) {
            return;
        }
        
        // Create or use existing file
        const localFilename = filename.replace('.grid', '');
        savedFiles[localFilename] = gist.content;
        currentFileId = localFilename;
        
        // Map to gist
        gistStorage.mapFileToGist(localFilename, gist.id);
        
        // Update editor
        editor.value = gist.content;
        if (window.setEditorCode) {
            window.setEditorCode(gist.content);
        }
        
        lastSavedContent = gist.content;
        hasUnsavedChanges = false;
        
        updateScriptSelect();
        saveFilesToLocalStorage();
        updateGistStatus();
        updateHighlight();
        updateLineNumbers();
        
        gistBrowserModal.classList.remove('show');
        showToast(`Loaded: ${filename} ✓`);
    } catch (error) {
        showToast(`Failed to load gist: ${error.message}`, 'error');
    }
}

// Close modals when clicking outside
gistConfigModal.addEventListener('click', (e) => {
    if (e.target === gistConfigModal) {
        gistConfigModal.classList.remove('show');
    }
});

gistBrowserModal.addEventListener('click', (e) => {
    if (e.target === gistBrowserModal) {
        gistBrowserModal.classList.remove('show');
    }
});

// Update gist status when switching files
const originalSwitchFile = switchFile;
switchFile = function(fileId) {
    originalSwitchFile(fileId);
    updateGistStatus();
};

// Initialize gist status on load
updateGistStatus();

// ============= 3D camera (the scene is rendered by the Go interpreter; drags are forwarded to it) =============
(function () {
    let down = null;
    const scale = () => canvas3d.width / Math.max(1, canvas3d.clientWidth);
    canvas3d.addEventListener('pointerdown', (e) => {
        canvas3d.setPointerCapture(e.pointerId);
        down = { x: e.clientX, y: e.clientY, pan: e.button !== 0 || e.shiftKey };
    });
    canvas3d.addEventListener('pointermove', (e) => {
        if (!down || !currentInterpreter) return;
        const k = scale();
        currentInterpreter.camera(down.pan ? 'pan' : 'orbit', (e.clientX - down.x) * k, (e.clientY - down.y) * k);
        down.x = e.clientX; down.y = e.clientY;
    });
    const up = () => { down = null; };
    canvas3d.addEventListener('pointerup', up);
    canvas3d.addEventListener('pointercancel', up);
    canvas3d.addEventListener('contextmenu', (e) => e.preventDefault());
    canvas3d.addEventListener('wheel', (e) => {
        if (!currentInterpreter) return;
        e.preventDefault();
        currentInterpreter.camera('zoom', -e.deltaY, 0);
    }, { passive: false });
    canvas3d.addEventListener('dblclick', () => currentInterpreter && currentInterpreter.camera('fit', 0, 0));
})();
