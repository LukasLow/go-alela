
let ready;
export default function init() {
  return ready ??= (async () => {
    const go = new globalThis.Go();
    const url = new URL('./digest.wasm', import.meta.url);
    const {instance} = await WebAssembly.instantiateStreaming(fetch(url),go.importObject);
    const running = go.run(instance);
    if (!globalThis.alelaDigestSHA256) {
      await running;
      throw new Error('Go digest export unavailable');
    }
    return globalThis.alelaDigestSHA256;
  })();
}
