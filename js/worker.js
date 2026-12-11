// Web Worker hosting the Go (wasm) interpreter. Protocol: see go/wasm.go.
importScripts('wasm_exec.js');
// Go's runtime writes panics and stray stdout/stderr through console.log; show them in the page console instead.
console.log = (...a) => postMessage({type: 'err', text: a.join(' ') + '\n'});
// Go's crypto init probes /proc/sys/crypto/fips_enabled and dies unless the error is ENOENT (wasm_exec reports ENOSYS).
{
  const open = fs.open;
  fs.open = (path, flags, mode, callback) => {
    if (String(path).startsWith('/proc/')) { const e = new Error('no such file'); e.code = 'ENOENT'; callback(e); return; }
    open.call(fs, path, flags, mode, callback);
  };
}
const go = new Go();
self.gridlangReady = () => postMessage({type: 'ready'});
const cb = {
  out: (text) => postMessage({type: 'out', text}),
  err: (text) => postMessage({type: 'err', text}),
  frame: (mode, w, h, rgba) => postMessage({type: 'frame', mode, w, h, rgba}, [rgba.buffer]),
  ctl: (json) => postMessage({type: 'ctl', json}),
  save: (name, bytes) => postMessage({type: 'save', name, bytes}, [bytes.buffer]),
  done: (error) => postMessage({type: 'done', error}),
};
onmessage = async (e) => {
  const m = e.data;
  switch (m.type) {
    case 'init':
      try {
        go.run(await WebAssembly.instantiate(m.module, go.importObject)); // never resolves (Go main blocks)
      } catch (err) { postMessage({type: 'fatal', error: String(err)}); }
      break;
    case 'start': gridlang.start(m.src, m.opts, cb); break;
    case 'control': gridlang.control(m.cmd, m.a, m.b); break;
    case 'camera': gridlang.camera(m.cmd, m.dx, m.dy); break;
    case 'stop': gridlang.stop(); break;
  }
};
