// Completion for GridLang from builtins.json (generated: `go run . --names > vscode/builtins.json`; a Go test
// fails when it is stale). No LSP, no deps.
const vscode = require('vscode');
const names = require('./builtins.json');

const KEYWORDS = ['if', 'elsif', 'else', 'for', 'while', 'func', 'var', 'return', 'break', 'continue', 'in', 'and', 'or', 'not', 'true', 'false', 'null'];

// namespace path -> member names ("gfx" -> [canvas, voxel, ...]; "gfx.canvas" -> [pixel, ...])
const tree = {};
for (const m of names.members) {
  const parts = m.split('.');
  for (let i = 0; i < parts.length; i++) {
    const path = parts.slice(0, i).join('.');
    (tree[path] = tree[path] || new Set()).add(parts[i]);
  }
}
const namespaces = [...tree[''] || []];

const item = (label, kind) => new vscode.CompletionItem(label, kind);

function activate(ctx) {
  const sel = { language: 'gridlang' };
  const top = [
    ...names.globals.map(n => item(n, vscode.CompletionItemKind.Function)),
    ...namespaces.map(n => item(n, vscode.CompletionItemKind.Module)),
    ...KEYWORDS.map(k => item(k, vscode.CompletionItemKind.Keyword)),
  ];
  const methods = names.methods.map(n => item(n, vscode.CompletionItemKind.Method));

  ctx.subscriptions.push(
    vscode.languages.registerCompletionItemProvider(sel, {
      provideCompletionItems(doc, pos) {
        const before = doc.lineAt(pos).text.slice(0, pos.character);
        if (/#/.test(before.replace(/(["'])(?:\\.|(?!\1).)*\1/g, ''))) return []; // in a comment
        const dotted = /([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)\.\w*$/.exec(before);
        if (!dotted) return top;
        const kids = tree[dotted[1]];
        if (kids) return [...kids].map(n => item(n, tree[dotted[1] + '.' + n] ? vscode.CompletionItemKind.Module : vscode.CompletionItemKind.Function));
        return methods;
      },
    }, '.'),
  );
}

module.exports = { activate };
