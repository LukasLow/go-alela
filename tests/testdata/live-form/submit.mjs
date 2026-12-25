// Use the native multipart encoder, supplying the fields a browser would
// obtain from the form. No network connection or DOM package is needed.
const listeners = [];
globalThis.window = globalThis;
globalThis.document = {
  readyState: 'loading',
  addEventListener(name, fn) { if (name === 'submit') listeners.push(fn); }
};
globalThis.MutationObserver = class { observe() {} };
globalThis.HTMLFormElement = class {
  get action() { return 'https://example.test/'; }
  get enctype() { return 'application/x-www-form-urlencoded'; }
};
globalThis.FormData = class extends FormData {
  constructor() {
    super();
    this.set('_csrf', process.argv[2]);
    this.set('title', 'A & B');
  }
};
globalThis.fetch = async (url, options) => {
  const request = new Request(url, options);
  console.log(JSON.stringify({
    contentType: request.headers.get('Content-Type'),
    body: Buffer.from(await request.arrayBuffer()).toString('base64')
  }));
  return new Response(null, {status: 204});
};
await import('../../../pkg/client/live.js');
const form = {
  matches: selector => selector === 'form[data-live-form]',
  closest: () => null, action: {name: 'action'}, dataset: {},
  dispatchEvent(event) { if (event.type === 'alela:error') throw event.detail; },
  querySelector: () => null
};
for (const listener of listeners) await listener({target: form, preventDefault() {}});
