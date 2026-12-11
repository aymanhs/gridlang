// GoVM: the page's handle on one run of the Go interpreter (wasm, in a Web Worker).
// ui.js creates one per Run; terminate() hard-stops it (the only way to interrupt a compute loop).
class GoVM {
    static modulePromise = null;
    static module() {
        if (!GoVM.modulePromise) {
            const url = (typeof withVersion === 'function') ? withVersion('js/gridlang.wasm') : 'js/gridlang.wasm';
            GoVM.modulePromise = WebAssembly.compileStreaming(fetch(url));
        }
        return GoVM.modulePromise;
    }

    constructor({ canvas, canvas3d, consoleEl, canvasContainer, onMode }) {
        this.canvas = canvas;
        this.canvas3d = canvas3d;
        this.consoleElement = consoleEl;
        this.container = canvasContainer;
        this.onMode = onMode || (() => {});
        this.debugEnabled = false;
        this.scriptArgs = {};
        this.onControlsChange = null;
        this.onAnimationStop = null;
        this.controls = [];
        this.vclock = { paused: false, speed: 1 };
        this.animationRunning = false;
        this.animationId = null; // kept for ui.js compatibility
        this.cachedConsoleHTML = '';
        this.mode = null;
        this.worker = null;
        this.finished = false;
        this._shape = '';
        this._cam = { dx: 0, dy: 0, pan: false, scheduled: false };
    }

    escapeHtml(t) { return t.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;'); }

    appendConsole(text, color) {
        this.cachedConsoleHTML += `<span style="color:${color}">${this.escapeHtml(text)}</span>`;
        if (this.consoleElement) {
            this.consoleElement.innerHTML = this.cachedConsoleHTML;
            this.consoleElement.scrollTop = this.consoleElement.scrollHeight;
        }
    }

    // start runs src; resolves with the error text ('' on success) when the script and any animation have ended.
    async start(src, input, inputs) {
        const module = await GoVM.module();
        return new Promise((resolve) => {
            const worker = this.worker = new Worker((typeof withVersion === 'function') ? withVersion('js/worker.js') : 'js/worker.js');
            this._resolve = resolve;
            worker.onmessage = (e) => this.onMessage(e.data);
            worker.onerror = (e) => { this.finish('Worker error: ' + e.message); };
            worker.postMessage({ type: 'init', module });
            this._pending = {
                type: 'start', src,
                opts: {
                    input, inputs, args: this.scriptArgs, debug: this.debugEnabled,
                    w3d: Math.max(320, (this.container.clientWidth || 840) - 40),
                    h3d: Math.max(240, (this.container.clientHeight || 640) - 40),
                },
            };
        });
    }

    onMessage(m) {
        switch (m.type) {
            case 'ready': this.worker.postMessage(this._pending); break;
            case 'out': this.appendConsole(m.text, '#4fc1ff'); break;
            case 'err': this.appendConsole(m.text, '#9cdcfe'); break;
            case 'frame': this.drawFrame(m); break;
            case 'ctl': this.applyControls(JSON.parse(m.json)); break;
            case 'save': this.download(m.name, m.bytes); break;
            case 'done': this.finish(m.error); break;
            case 'fatal': this.finish(m.error); break;
        }
    }

    drawFrame({ mode, w, h, rgba }) {
        if (mode !== this.mode) { this.mode = mode; this.onMode(mode); }
        const cv = mode === '3d' ? this.canvas3d : this.canvas;
        if (cv.width !== w || cv.height !== h) { cv.width = w; cv.height = h; }
        cv.getContext('2d').putImageData(new ImageData(new Uint8ClampedArray(rgba.buffer), w, h), 0, 0);
    }

    applyControls(s) {
        const wasAnimating = this.animationRunning;
        this.controls = s.controls;
        this.vclock.paused = s.paused;
        this.vclock.speed = s.speed;
        this.animationRunning = s.animating;
        const shape = JSON.stringify(s.controls.map(c => [c.name, c.labels])) + s.animating;
        const changed = shape !== this._shape;
        this._shape = shape;
        if (this.onControlsChange) this.onControlsChange(changed);
        if (wasAnimating && !s.animating && this.onAnimationStop) this.onAnimationStop();
    }

    download(name, bytes) {
        const type = name.endsWith('.gif') ? 'image/gif' : name.endsWith('.png') ? 'image/png' : 'text/plain';
        const a = document.createElement('a');
        a.href = URL.createObjectURL(new Blob([bytes], { type }));
        a.download = name.split('/').pop();
        document.body.appendChild(a);
        a.click();
        a.remove();
        setTimeout(() => URL.revokeObjectURL(a.href), 10000);
    }

    finish(error) {
        if (this.finished) return;
        this.finished = true;
        this.animationRunning = false; // the worker stays alive so a finished 3D scene can still be orbited; terminate() ends it
        if (this._resolve) this._resolve(error || '');
    }

    // terminate stops the run immediately (compute loops cannot be interrupted any other way).
    terminate() {
        if (this.worker) { this.worker.terminate(); this.worker = null; }
        this.finish('');
    }

    // stop asks the script to end (animations end at the next frame).
    stop() { if (this.worker) this.worker.postMessage({ type: 'stop' }); }

    send(msg) { if (this.worker) this.worker.postMessage(msg); }
    clockRestart() { this.send({ type: 'control', cmd: 'restart' }); }
    clockStep(dir) { this.send({ type: 'control', cmd: 'step', a: dir }); }
    clockTogglePause() { this.send({ type: 'control', cmd: 'pause' }); }
    clockFaster(up) { this.send({ type: 'control', cmd: 'faster', a: up }); }
    controlSet(name, idx) { this.send({ type: 'control', cmd: 'set', a: name, b: idx }); }

    // 3D camera: orbit (drag), pan (shift/right drag), zoom (wheel), fit (double click). Drags are coalesced per frame.
    camera(cmd, dx, dy) {
        if (cmd === 'orbit' || cmd === 'pan') {
            const c = this._cam;
            if (c.dx || c.dy) { if (c.pan !== (cmd === 'pan')) this.flushCamera(); }
            c.pan = cmd === 'pan'; c.dx += dx; c.dy += dy;
            if (!c.scheduled) { c.scheduled = true; requestAnimationFrame(() => this.flushCamera()); }
        } else {
            this.flushCamera();
            this.send({ type: 'camera', cmd, dx, dy });
        }
    }
    flushCamera() {
        const c = this._cam;
        c.scheduled = false;
        if (c.dx || c.dy) this.send({ type: 'camera', cmd: c.pan ? 'pan' : 'orbit', dx: c.dx, dy: c.dy });
        c.dx = c.dy = 0;
    }
}
