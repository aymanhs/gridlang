# GridLang CLI

Standalone Node.js command-line interpreter for GridLang scripts.

## Installation

No installation needed! Just run with Node.js:

```bash
node js/gridlang-cli.js script.grid
```

## Usage

### Basic Execution
```bash
# Run a script
node js/gridlang-cli.js example.grid

# Run with input file
node js/gridlang-cli.js examples/cli/solver.grid examples/cli/numbers.txt

# Pipe input
echo "42" | node js/gridlang-cli.js script.grid

# Test all features
node js/gridlang-cli.js examples/cli/comprehensive-test.grid
```

### Examples

**hello.grid**
```go
print("Hello from GridLang!")
x = 10
y = 20
sum = x + y
print(f"Result: {sum}")
```

**solver.grid** (Advent of Code style)
```go
data = file.read("input.txt")
lines = data.split("\n")

total = 0
for line in lines {
    if line.len() > 0 {
        num = int(line)
        total = total + num
    }
}

print(f"Answer: {total}")
```

## CLI-Specific Features

### File I/O (CLI-only)
- `file.read(filename)` - Read file contents as string
- `file.write(filename, content)` - Write string to file
- `file.exists(filename)` - Check if file exists

### Input/Output
- `print(...)` - Write to stdout
- `debug.log(...)` - Write to stderr (when debug enabled)
- `input.line(prompt)` - Read from stdin or input file

### What Works
✅ All core language features
✅ Variables, functions, loops, conditionals
✅ Arrays, Maps, Sets, Regex
✅ Counter, Stack, Queue, Deque, PriorityQueue (see the [quick guide](README.md#sample-count-and-rank-values))
✅ String operations, math
✅ File I/O (read/write)
✅ `break`, `continue`, ternary, elvis operators
✅ F-strings (variable interpolation only)

### What Doesn't Work
❌ `gfx.anim.run()` - requires browser
❌ Grid drawing (`rect`, `circle`, `line`, etc.)
❌ Canvas functions (`clear`, `color`, etc.)
❌ Mouse/keyboard input

## Perfect For
- Advent of Code solutions
- Data processing scripts
- File manipulation
- Algorithm testing
- CI/CD automation

## Error Handling

Errors print to stderr with line/column information:
```bash
node js/gridlang-cli.js bad.grid
RuntimeError at line 5, col 8: Undefined variable: foo
```

Exit codes:
- `0` - Success
- `1` - Error (parse error, runtime error, file not found)
