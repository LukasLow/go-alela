// Use the native multipart encoder, supplying the fields a browser would
// obtain from the form. No network connection or DOM package is needed.
const listeners = [];
globalThis.window = globalThis;
globalThis.document = {
  readyState: 'loading',
  addEventListener(name, fn) { if (name === 'submit') listeners.push(fn); }
};
globalThis.MutationObserver = class { observe() {} };
globalThis.Element = class {
  closest() { return null; }
  matches(selector) { return selector === 'form[data-live-form]'; }
  querySelector() { return null; }
  dispatchEvent(event) { if (event.type === 'alela:error') throw event.detail; }
};
globalThis.HTMLFormElement = class extends Element {
  get method() { return 'post'; }
  get dataset() { return this.state; }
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
const form = new HTMLFormElement();
form.state = {};
Object.defineProperty(form, 'action', {value: {name: 'action'}});
for (const listener of listeners) await listener({target: form, preventDefault() {}});
