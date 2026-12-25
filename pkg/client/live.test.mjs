import assert from 'node:assert/strict';
import test from 'node:test';

test('live forms preserve repeated text fields and multipart files', async () => {
  let submit;
  let request;
  globalThis.window = globalThis;
  globalThis.document = {
    readyState: 'loading',
    addEventListener(name, callback) {
      if (name === 'submit') submit = callback;
    }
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
    get action() { return 'https://example.test/save'; }
    get enctype() { return this.encoding; }
  };
  globalThis.FormData = class extends FormData {
    constructor(form) {
      super();
      this.append('tag', 'A & B');
      this.append('tag', 'C');
      if (form.upload) this.append('file', new Blob(['contents']), 'file.txt');
    }
  };
  globalThis.fetch = async (url, options) => {
    request = new Request(url, options);
    return new Response(null, {status: 204});
  };
  await import('./live.js');
  const form = new HTMLFormElement();
  form.state = {};
  Object.defineProperty(form, 'action', {value: {name: 'action'}});
  for (const [enctype, upload, media] of [
    ['application/x-www-form-urlencoded', false, 'application/x-www-form-urlencoded'],
    ['multipart/form-data', false, 'multipart/form-data'],
    ['application/x-www-form-urlencoded', true, 'multipart/form-data']
  ]) {
    Object.assign(form, {encoding: enctype, upload});
    await submit({target: form, preventDefault() {}});
    assert.equal(request.url, 'https://example.test/save');
    assert.equal(request.headers.get('Content-Type').split(';')[0], media);
    const data = await request.formData();
    assert.deepEqual(data.getAll('tag'), ['A & B', 'C']);
    if (upload) {
      const file = data.get('file');
      assert.equal(file.name, 'file.txt');
      assert.equal(await file.text(), 'contents');
    }
  }
  const submitter = {
    hasAttribute: key => ['formaction', 'formmethod'].includes(key),
    formAction: 'https://example.test/alternate', formMethod: 'post'
  };
  await submit({target: form, submitter, preventDefault() {}});
  assert.equal(request.url, submitter.formAction);
  for (const formMethod of ['get', 'dialog']) {
    request = null;
    await submit({target: form, submitter: {...submitter, formMethod}, preventDefault: assert.fail});
    assert.equal(request, null);
  }
});
