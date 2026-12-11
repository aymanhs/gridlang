/**
 * Ace Editor Initialization for GridLang
 * Simple, lightweight, works without module loaders
 */

let aceEditor = null;

function initAceEditor() {
    const container = document.getElementById('ace-editor-container');
    if (!container) {
        console.warn('Ace container not found, using textarea');
        return false;
    }

    try {
        // Create Ace editor
        aceEditor = ace.edit('ace-editor-container', {
            mode: 'ace/mode/gridlang',
            theme: 'ace/theme/tomorrow_night',
            fontSize: 14,
            fontFamily: "'Consolas', 'Monaco', monospace",
            tabSize: 4,
            useSoftTabs: true,
            wrap: true,
            showLineNumbers: true,
            showFoldWidgets: true,
            highlightActiveLine: true,
            displayIndentGuides: true,
            showInvisibles: false,
            scrollPastEnd: 0.1,
            enableLiveAutocompletion: true,
            enableSnippets: true
        });

        // Enable context menu on editor container
        const editorContainer = document.getElementById('ace-editor-container');
        if (editorContainer) {
            editorContainer.addEventListener('contextmenu', (e) => {
                e.preventDefault();
                showAceContextMenu(e, aceEditor);
            });
        }

        // Get initial code from textarea
        const textarea = document.getElementById('editor');
        if (textarea && textarea.value) {
            aceEditor.setValue(textarea.value.trim(), -1);
        } else {
            aceEditor.setValue(getDefaultCode(), -1);
        }

        // Sync back to textarea
        aceEditor.session.on('change', () => {
            if (textarea) {
                textarea.value = aceEditor.getValue();
                // Trigger input event for ui.js to detect changes
                textarea.dispatchEvent(new Event('input', { bubbles: true }));
            }
        });

        // Create proxy for ui.js compatibility
        setupAceProxy();

        // Hide textarea and fallback elements
        if (textarea) textarea.style.display = 'none';
        const lineNumbers = document.getElementById('lineNumbers');
        if (lineNumbers) lineNumbers.style.display = 'none';
        const highlight = document.getElementById('highlight');
        if (highlight) highlight.style.display = 'none';

        console.log('✓ Ace Editor initialized');

        // Dispatch event for ui.js to know editor is ready
        window.dispatchEvent(new CustomEvent('GridLangAceReady', { detail: { editor: aceEditor } }));

        return true;
    } catch (error) {
        console.error('Failed to initialize Ace:', error);
        return false;
    }
}

function setupAceProxy() {
    if (!aceEditor) return;

    // Add GridLang completers
    addGridLangCompleters();

    const proxy = {
        get value() {
            return aceEditor.getValue();
        },
        set value(code) {
            aceEditor.setValue(code, -1);
        },
        get selectionStart() {
            const pos = aceEditor.getSession().getDocument().positionToIndex(aceEditor.getCursorPosition());
            return pos;
        },
        set selectionStart(val) {
            const pos = aceEditor.getSession().getDocument().indexToPosition(val);
            aceEditor.moveCursorToPosition(pos);
        },
        get scrollTop() {
            return aceEditor.getSession().getScrollTop();
        },
        set scrollTop(val) {
            aceEditor.getSession().setScrollTop(val);
        },
        get clientHeight() {
            return aceEditor.container.clientHeight;
        },
        get clientWidth() {
            return aceEditor.container.clientWidth;
        },
        get offsetHeight() {
            return aceEditor.container.offsetHeight;
        },
        get offsetWidth() {
            return aceEditor.container.offsetWidth;
        },
        get textContent() {
            return this.value;
        },
        set textContent(code) {
            this.value = code;
        },
        dispatchEvent(event) {
            // No-op
        },
        focus() {
            aceEditor.focus();
        },
        blur() {
            // No-op
        },
        addEventListener(event, handler) {
            if (event === 'scroll') {
                aceEditor.session.on('changeScrollTop', () => handler({ target: proxy }));
            } else if (event === 'input' || event === 'change') {
                aceEditor.session.on('change', () => handler({ target: proxy }));
            }
        },
        contains(element) {
            return aceEditor.container.contains(element);
        }
    };

    // Override document.getElementById
    const originalGetElementById = document.getElementById;
    document.getElementById = function (id) {
        if (id === 'editor') {
            return proxy;
        }
        return originalGetElementById.call(document, id);
    };

    window.aceEditor = aceEditor;
    window.getEditorCode = () => aceEditor.getValue();
    window.setEditorCode = (code) => aceEditor.setValue(code, -1);
}

function showAceContextMenu(event, editor) {
    const menu = document.createElement('div');
    menu.style.position = 'fixed';
    menu.style.left = event.clientX + 'px';
    menu.style.top = event.clientY + 'px';
    menu.style.backgroundColor = '#2d2d30';
    menu.style.border = '1px solid #3e3e42';
    menu.style.borderRadius = '3px';
    menu.style.boxShadow = '0 2px 8px rgba(0,0,0,0.3)';
    menu.style.zIndex = '10000';
    menu.style.minWidth = '200px';
    menu.style.fontFamily = "'Consolas', 'Monaco', monospace";
    menu.style.fontSize = '13px';

    const items = [
        { label: 'Cut', key: 'Ctrl+X', action: () => editor.execCommand('cut') },
        { label: 'Copy', key: 'Ctrl+C', action: () => editor.execCommand('copy') },
        { label: 'Paste', key: 'Ctrl+V', action: () => editor.execCommand('paste') },
        { sep: true },
        { label: 'Find', key: 'Ctrl+F', action: () => editor.execCommand('find') },
        { label: 'Replace', key: 'Ctrl+H', action: () => editor.execCommand('replace') },
        { sep: true },
        { label: 'Select All', key: 'Ctrl+A', action: () => editor.execCommand('selectAll') }
    ];

    items.forEach(item => {
        if (item.sep) {
            const sep = document.createElement('div');
            sep.style.height = '1px';
            sep.style.backgroundColor = '#3e3e42';
            sep.style.margin = '4px 0';
            menu.appendChild(sep);
        } else {
            const btn = document.createElement('div');
            btn.style.padding = '8px 12px';
            btn.style.color = '#d4d4d4';
            btn.style.cursor = 'pointer';
            btn.style.display = 'flex';
            btn.style.justifyContent = 'space-between';
            btn.style.alignItems = 'center';

            const label = document.createElement('span');
            label.textContent = item.label;
            btn.appendChild(label);

            if (item.key) {
                const key = document.createElement('span');
                key.textContent = item.key;
                key.style.fontSize = '11px';
                key.style.color = '#858585';
                key.style.marginLeft = '20px';
                btn.appendChild(key);
            }

            btn.addEventListener('mouseover', () => {
                btn.style.backgroundColor = '#0e639c';
            });
            btn.addEventListener('mouseout', () => {
                btn.style.backgroundColor = 'transparent';
            });
            btn.addEventListener('click', () => {
                item.action();
                document.body.removeChild(menu);
            });

            menu.appendChild(btn);
        }
    });

    document.body.appendChild(menu);

    // Close menu when clicking elsewhere
    const closeMenu = () => {
        if (menu.parentNode) {
            document.body.removeChild(menu);
        }
        document.removeEventListener('click', closeMenu);
    };

    setTimeout(() => {
        document.addEventListener('click', closeMenu);
    }, 100);
}

// Completion comes from window.GRIDLANG_NAMES (js/names.js, generated by `gridlang --names`): global functions and
// constructors, namespace members (`gfx.canvas.pixel`), and methods after a `.` on anything that is not a namespace.
function addGridLangCompleters() {
    if (!aceEditor) return;

    const names = window.GRIDLANG_NAMES || { globals: [], methods: [], members: [] };
    const keywords = ['if', 'elsif', 'else', 'for', 'while', 'func', 'var', 'return', 'break', 'continue', 'in', 'and', 'or', 'not', 'true', 'false', 'null'];
    // namespace path -> child names ("" -> top level, "gfx" -> canvas, voxel, ...)
    const tree = {};
    for (const m of names.members) {
        const parts = m.split('.');
        for (let i = 0; i < parts.length; i++) {
            const path = parts.slice(0, i).join('.');
            (tree[path] = tree[path] || new Set()).add(parts[i]);
        }
    }
    const item = (name, meta) => ({ caption: name, value: name, score: 100, meta });

    const gridLangCompleter = {
        getCompletions: (editor, session, pos, prefix, callback) => {
            const before = session.getLine(pos.row).slice(0, pos.column);
            const m = /([A-Za-z_][\w]*(?:\.[A-Za-z_][\w]*)*)\.\w*$/.exec(before);
            let out;
            if (m) {
                const kids = tree[m[1]];
                out = kids
                    ? [...kids].map(n => item(n, tree[m[1] + '.' + n] ? 'namespace' : 'function'))
                    : names.methods.map(n => item(n, 'method'));
            } else {
                out = [
                    ...names.globals.map(n => item(n, /^[A-Z]/.test(n) ? 'type' : 'function')),
                    ...[...(tree[''] || [])].map(n => item(n, 'namespace')),
                    ...keywords.map(n => item(n, 'keyword')),
                ];
            }
            callback(null, out.filter(c => c.value.startsWith(prefix)));
        }
    };

    aceEditor.completers = [gridLangCompleter];
}

function getDefaultCode() {
    return `# Welcome to GridLang!
# Try examples from the dropdown or press F1 for help

gfx.canvas.init(20, 20)

for i in range(20) {
    for j in range(20) {
        if (i + j) % 2 == 0 {
            gfx.canvas.cell(i, j, "#4ec9b0")
        } else {
            gfx.canvas.cell(i, j, "#ce9178")
        }
    }
}

print("Pattern complete!")`;
}

// Initialize on DOM ready
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initAceEditor);
} else {
    initAceEditor();
}
