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

function addGridLangCompleters() {
    if (!aceEditor) return;

    const gridLangCompleter = {
        getCompletions: (editor, session, pos, prefix, callback) => {
            const builtins = [
                { name: 'Counter', value: 'Counter', score: 100, meta: 'collection' },
                { name: 'Stack', value: 'Stack', score: 100, meta: 'collection' },
                { name: 'Queue', value: 'Queue', score: 100, meta: 'collection' },
                { name: 'Deque', value: 'Deque', score: 100, meta: 'collection' },
                { name: 'PriorityQueue', value: 'PriorityQueue', score: 100, meta: 'collection' },
                { name: 'Set', value: 'Set', score: 100, meta: 'collection' },
                { name: 'Point', value: 'Point', score: 100, meta: 'coordinate' },
                { name: 'math', value: 'math', score: 100, meta: 'math' },
                { name: 'Map', value: 'Map', score: 100, meta: 'collection' },
                { name: 'print', value: 'print', score: 100, meta: 'function' },
                { name: 'debug.log', value: 'debug.log', score: 100, meta: 'function' },
                { name: 'debug.enable', value: 'debug.enable', score: 100, meta: 'function' },
                { name: 'assert', value: 'assert', score: 100, meta: 'function' },
                { name: 'range', value: 'range', score: 100, meta: 'function' },
                { name: 'abs', value: 'abs', score: 100, meta: 'math' },
                { name: 'sqrt', value: 'sqrt', score: 100, meta: 'math' },
                { name: 'pow', value: 'pow', score: 100, meta: 'math' },
                { name: 'floor', value: 'floor', score: 100, meta: 'math' },
                { name: 'ceil', value: 'ceil', score: 100, meta: 'math' },
                { name: 'round', value: 'round', score: 100, meta: 'math' },
                { name: 'sin', value: 'sin', score: 100, meta: 'math' },
                { name: 'cos', value: 'cos', score: 100, meta: 'math' },
                { name: 'tan', value: 'tan', score: 100, meta: 'math' },
                { name: 'arr.slice', value: 'slice', score: 100, meta: 'method' },
                { name: 'arr.concat', value: 'concat', score: 100, meta: 'method' },
                { name: 'arr.merge', value: 'merge', score: 100, meta: 'method' },
                { name: 'arr.diff', value: 'diff', score: 100, meta: 'method' },
                { name: 'arr.intersect', value: 'intersect', score: 100, meta: 'method' },
                { name: 'arr.union', value: 'union', score: 100, meta: 'method' },
                { name: 'arr.reverse', value: 'reverse', score: 100, meta: 'method' },
                { name: 'grid.get', value: 'get', score: 100, meta: 'method' },
                { name: 'grid.set', value: 'set', score: 100, meta: 'method' },
                { name: 'grid.inBounds', value: 'inBounds', score: 100, meta: 'method' },
                { name: 'grid.neighbors', value: 'neighbors', score: 100, meta: 'method' },
                { name: 'grid.n4', value: 'n4', score: 100, meta: 'method' },
                { name: 'grid.n8', value: 'n8', score: 100, meta: 'method' },
                { name: 'grid.points', value: 'points', score: 100, meta: 'method' },
                { name: 'grid.find', value: 'find', score: 100, meta: 'method' },
                { name: 'grid.count', value: 'count', score: 100, meta: 'method' },
                { name: 'grid.visit', value: 'visit', score: 100, meta: 'method' },
                { name: 'grid.rows', value: 'rows', score: 100, meta: 'method' },
                { name: 'grid.columns', value: 'columns', score: 100, meta: 'method' },
                { name: 'grid.transpose', value: 'transpose', score: 100, meta: 'method' },
                { name: 'grid.rotateCW', value: 'rotateCW', score: 100, meta: 'method' },
                { name: 'grid.draw', value: 'draw', score: 100, meta: 'method' },
                { name: 'grid.play', value: 'play', score: 100, meta: 'method' },
                { name: 'grid.playPath', value: 'playPath', score: 100, meta: 'method' },
                { name: 'grid.playFlood', value: 'playFlood', score: 100, meta: 'method' },
                { name: 'grid.trace', value: 'trace', score: 100, meta: 'method' },
                { name: 'search.trace', value: 'trace', score: 100, meta: 'method' },
                { name: 'grid.rotateCCW', value: 'rotateCCW', score: 100, meta: 'method' },
                { name: 'point.neighbors4', value: 'neighbors4', score: 100, meta: 'method' },
                { name: 'point.neighbors8', value: 'neighbors8', score: 100, meta: 'method' },
                { name: 'point.manhattan', value: 'manhattan', score: 100, meta: 'method' },
                { name: 'point.inRect', value: 'inRect', score: 100, meta: 'method' },
                { name: 'min', value: 'min', score: 100, meta: 'math' },
                { name: 'max', value: 'max', score: 100, meta: 'math' },
                { name: 'any', value: 'any', score: 100, meta: 'collection' },
                { name: 'all', value: 'all', score: 100, meta: 'collection' },
                { name: 'zip', value: 'zip', score: 100, meta: 'collection' },
                { name: 'iterate', value: 'iterate', score: 100, meta: 'collection' },
                { name: 'sum', value: 'sum', score: 100, meta: 'math' },
                { name: 'divmod', value: 'divmod', score: 100, meta: 'math' },
                { name: 'to_base', value: 'to_base', score: 100, meta: 'math' },
                { name: 'ints', value: 'ints', score: 100, meta: 'string' },
                { name: 'words', value: 'words', score: 100, meta: 'string' },
                { name: 'hash', value: 'hash', score: 100, meta: 'namespace' },
                { name: 'hash.md5', value: 'md5', score: 100, meta: 'method' },
                { name: 'search.reach', value: 'search.reach', score: 100, meta: 'collection' },
                { name: 'search', value: 'search', score: 100, meta: 'namespace' },
                { name: 'search.walk', value: 'walk', score: 100, meta: 'method' },
                { name: 'search.best', value: 'best', score: 100, meta: 'method' },
                { name: 'search.path', value: 'path', score: 100, meta: 'method' },
                { name: 'search.dijkstra', value: 'dijkstra', score: 100, meta: 'method' },
                { name: 'search.astar', value: 'astar', score: 100, meta: 'method' },
                { name: 'grid.path', value: 'path', score: 100, meta: 'method' },
                { name: 'grid.reach', value: 'reach', score: 100, meta: 'method' },
                { name: 'grid.dijkstra', value: 'dijkstra', score: 100, meta: 'method' },
                { name: 'clamp', value: 'clamp', score: 100, meta: 'math' },
                { name: 'lerp', value: 'lerp', score: 100, meta: 'math' },
                { name: 'sign', value: 'sign', score: 100, meta: 'math' },
                { name: 'rand.float', value: 'rand.float', score: 100, meta: 'math' },
                { name: 'len', value: 'len', score: 100, meta: 'array' },
                { name: 'merge', value: 'merge', score: 100, meta: 'array' },
                { name: 'diff', value: 'diff', score: 100, meta: 'array' },
                { name: 'intersect', value: 'intersect', score: 100, meta: 'array' },
                { name: 'union', value: 'union', score: 100, meta: 'array' },
                { name: 'keys', value: 'keys', score: 100, meta: 'map' },
                { name: 'values', value: 'values', score: 100, meta: 'map' },
                { name: 'count', value: 'count', score: 100, meta: 'array' },
                { name: 'range', value: 'range', score: 100, meta: 'array' },
                { name: 'str', value: 'str', score: 100, meta: 'convert' },
                { name: 'int', value: 'int', score: 100, meta: 'convert' },
                { name: 'bigint', value: 'bigint', score: 100, meta: 'convert' },
                { name: 'float', value: 'float', score: 100, meta: 'convert' },
                { name: 'bool', value: 'bool', score: 100, meta: 'convert' },
                { name: 'startsWith', value: 'startsWith', score: 90, meta: 'string' },
                { name: 'endsWith', value: 'endsWith', score: 90, meta: 'string' },
                { name: 'indexOf', value: 'indexOf', score: 90, meta: 'string' },
                { name: 'slice', value: 'slice', score: 100, meta: 'string' },
                { name: 'split', value: 'split', score: 100, meta: 'string' },
                { name: 'join', value: 'join', score: 100, meta: 'string' },
                { name: 'upper', value: 'upper', score: 100, meta: 'string' },
                { name: 'lower', value: 'lower', score: 100, meta: 'string' },
                { name: 'trim', value: 'trim', score: 100, meta: 'string' },
                { name: 'replace', value: 'replace', score: 100, meta: 'string' },
                { name: 'contains', value: 'contains', score: 100, meta: 'string' },
                { name: 'repeat', value: 'repeat', score: 100, meta: 'string' },
                { name: 'gfx.canvas.init', value: 'gfx.canvas.init', score: 100, meta: 'graphics' },
                { name: 'gfx.canvas.cell', value: 'gfx.canvas.cell', score: 100, meta: 'graphics' },
                { name: 'gfx.canvas.clear', value: 'gfx.canvas.clear', score: 100, meta: 'graphics' },
                { name: 'gfx.canvas.pixel', value: 'gfx.canvas.pixel', score: 100, meta: 'graphics' },
                { name: 'gfx.canvas.line', value: 'gfx.canvas.line', score: 100, meta: 'graphics' },
                { name: 'gfx.canvas.circle', value: 'gfx.canvas.circle', score: 100, meta: 'graphics' },
                { name: 'gfx.canvas.rect', value: 'gfx.canvas.rect', score: 100, meta: 'graphics' },
                { name: 'gfx.rgb', value: 'gfx.rgb', score: 100, meta: 'color' },
                { name: 'gfx.hsl', value: 'gfx.hsl', score: 100, meta: 'color' },
                { name: 'gfx.voxel.init', value: 'gfx.voxel.init', score: 100, meta: '3d' },
                { name: 'gfx.voxel.set', value: 'gfx.voxel.set', score: 100, meta: '3d' },
                { name: 'gfx.voxel.remove', value: 'gfx.voxel.remove', score: 100, meta: '3d' },
                { name: 'gfx.voxel.get', value: 'gfx.voxel.get', score: 100, meta: '3d' },
                { name: 'gfx.voxel.clear', value: 'gfx.voxel.clear', score: 100, meta: '3d' },
                { name: 'gfx.voxel.begin', value: 'gfx.voxel.begin', score: 100, meta: '3d' },
                { name: 'gfx.voxel.end', value: 'gfx.voxel.end', score: 100, meta: '3d' },
                { name: 'input.text', value: 'input.text', score: 100, meta: 'input' },
                { name: 'input.lines', value: 'input.lines', score: 100, meta: 'input' },
                { name: 'input.grid', value: 'input.grid', score: 100, meta: 'input' },
                { name: 'time.now', value: 'time.now', score: 100, meta: 'time' },
                { name: 'time.clock', value: 'time.clock', score: 100, meta: 'time' },
                { name: 'time.bench', value: 'time.bench', score: 100, meta: 'time' },
                { name: 'gfx.anim.run', value: 'gfx.anim.run', score: 100, meta: 'animation' },
                { name: 'gfx.anim.stop', value: 'gfx.anim.stop', score: 100, meta: 'animation' },
                { name: 'task.spawn', value: 'task.spawn', score: 100, meta: 'function' },
                { name: 'Chan', value: 'Chan', score: 100, meta: 'collection' },
                { name: 'ui.viewing', value: 'ui.viewing', score: 100, meta: 'animation' },
                { name: 'ui.exporting', value: 'ui.exporting', score: 100, meta: 'animation' },
                { name: 'ui.arg', value: 'ui.arg', score: 100, meta: 'animation' },
                { name: 'ui.select', value: 'ui.select', score: 100, meta: 'animation' },
                { name: 'ui.get', value: 'ui.get', score: 100, meta: 'animation' },
                { name: 'ui.step', value: 'ui.step', score: 100, meta: 'animation' },
                { name: 'gfx.anim.record', value: 'gfx.anim.record', score: 100, meta: 'animation' },
                { name: 'gfx.anim.saveGif', value: 'gfx.anim.saveGif', score: 100, meta: 'animation' },
                { name: 'gfx.anim.stopRecording', value: 'gfx.anim.stopRecording', score: 100, meta: 'animation' },
                { name: 'gfx.anim.clearRecording', value: 'gfx.anim.clearRecording', score: 100, meta: 'animation' },
                { name: 'ord', value: 'ord', score: 100, meta: 'method' },
                { name: 'reversed', value: 'reversed', score: 100, meta: 'method' },
                { name: 'sorted', value: 'sorted', score: 100, meta: 'method' },
                { name: 'toBase', value: 'toBase', score: 100, meta: 'method' },
                { name: 'mod', value: 'mod', score: 100, meta: 'method' },
                { name: 'gcd', value: 'gcd', score: 100, meta: 'method' },
                { name: 'lcm', value: 'lcm', score: 100, meta: 'method' },
                { name: 'digits', value: 'digits', score: 100, meta: 'method' },
                { name: 'chr', value: 'chr', score: 100, meta: 'method' },
                { name: 'gfx.anim.frames', value: 'gfx.anim.frames', score: 100, meta: 'animation' }
            ];

            // Filter by prefix
            const completions = builtins.filter(c => c.name.startsWith(prefix));
            callback(null, completions);
        }
    };

    // Add to completers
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
