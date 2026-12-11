// Web Worker: hosts the Go wasm interpreter so a busy script never blocks the page.
importScripts('wasm_exec.js');
let ready = false;
self.gridlangReady = () => { ready = true; postMessage({type: 'ready', version: self.gridlang.version}); };
const go = new Go();
WebAssembly.instantiateStreaming(fetch('gridlang.wasm'), go.importObject)
  .then(r => go.run(r.instance))
  .catch(e => postMessage({type: 'fatal', error: String(e)}));
onmessage = (e) => {
  const m = e.data;
  if (m.type === 'run') {
    const err = self.gridlang.run(m.src, {input: m.input || '', debug: !!m.debug},
      (s) => postMessage({type: 'out', text: s}),
      (mode, w, h, rgba) => postMessage({type: 'frame', mode, w, h, rgba}, [rgba.buffer]));
    postMessage({type: 'done', error: err});
  }
};
