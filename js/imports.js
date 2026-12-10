// Node-only: splices `import "file.grid"` statements (top level) into the AST. The imported file's statements
// replace the import in place, so its functions and globals land in the importer's global scope.
// Paths are relative to the importing file; each file is included once; a cycle is an error.
const fs = require('fs');
const path = require('path');
const { Lexer } = require('./lexer.js');
const { Parser } = require('./parser.js');

function importError(msg, node) {
    const e = new (global.GridLangError || Error)(msg, node.line, node.col, 'ImportError');
    return e;
}

function resolveImports(ast, file) {
    const abs = path.resolve(file);
    const seen = new Set([abs]);
    const active = new Set([abs]);
    const splice = (body, dir) => {
        const out = [];
        for (const n of body) {
            if (n.type !== 'Import') { out.push(n); continue; }
            const p = path.resolve(dir, n.path);
            if (active.has(p)) throw importError(`import cycle: ${n.path}`, n);
            if (seen.has(p)) continue;
            if (!fs.existsSync(p)) throw importError(`cannot import "${n.path}": file not found`, n);
            const sub = new Parser(new Lexer(fs.readFileSync(p, 'utf8')).tokenize()).parse();
            seen.add(p);
            active.add(p);
            out.push(...splice(sub.body, path.dirname(p)));
            active.delete(p);
        }
        return out;
    };
    ast.body = splice(ast.body, path.dirname(abs));
    return ast;
}

module.exports = { resolveImports };
