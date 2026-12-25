// SPDX-License-Identifier: MPL-2.0 — https://mozilla.org/MPL/2.0/
(() => {
  const modules = new Map();
  async function boot() {
    await new Promise((resolve, reject) => {
      const loader = document.createElement('script');
      loader.src = '/_alela/wasm_exec.js';
      loader.onload = resolve;
      loader.onerror = () => reject(new Error('Go WASM loader unavailable'));
      document.head.append(loader);
    });
    for (const root of document.querySelectorAll('[data-wasm]')) {
      const name = root.dataset.wasm;
      if (!/^[a-zA-Z0-9_-]+$/.test(name) || modules.has(name)) continue;
      const go = new Go();
      modules.set(name, go);
      WebAssembly.instantiateStreaming(fetch('/_alela/' + name + '.wasm'), go.importObject)
        .then(({instance}) => go.run(instance))
        .catch(error => {
          root.dataset.wasmError = 'true';
          root.dispatchEvent(new CustomEvent('alela:error', { detail: error, bubbles: true }));
          console.error(error);
        });
    }
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', boot);
  else boot();
})();
