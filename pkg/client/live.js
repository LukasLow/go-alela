// SPDX-License-Identifier: MPL-2.0 — https://mozilla.org/MPL/2.0/
(() => {
  // Trusted component scripts register actions explicitly. No expression evaluation.
  if (window.alela) return;
  const scopes = new WeakMap(), streams = new Map();
  const owner = el => el.closest('[data-scope]') || document;
  function write(el, attr, value) {
    if (attr === 'c:text') el.textContent = String(value);
    if (attr === 'c:show') el.hidden = !value;
    if (attr === 'c:value' || attr === 'c:bind') {
      if (el.type === 'checkbox') el.checked = Boolean(value);
      else if (el.value !== String(value)) el.value = value;
    }
    if (attr.startsWith('c:class:')) el.classList.toggle(attr.slice(8), Boolean(value));
    if (attr.startsWith('c:attr:aria-')) el.setAttribute(attr.slice(7), String(value));
  }
  function scope(root) {
    if (scopes.has(root)) return scopes.get(root);
    if (root !== document) root.setAttribute('data-scope', '');
    const cleanups = new Set();
    const signals = new Map(), actions = new Map(), bindings = new Map(), effects = new Map();
    function update(name, value) {
      if (signals.has(name) && Object.is(signals.get(name), value)) return;
      signals.set(name, value);
      for (const [el, attr] of bindings.get(name) || []) {
        if (owner(el) === root) write(el, attr, value);
      }
      for (const run of effects.get(name) || []) run();
    }
    function bind() {
      bindings.clear();
      for (const el of root === document ? root.querySelectorAll('*') : [root, ...root.querySelectorAll('*')]) {
        if (owner(el) !== root) continue;
        for (const attr of el.attributes) {
          if (!attr.name.startsWith('c:') || attr.name.startsWith('c:on:')) continue;
          const key = attr.value.trim();
          if (!bindings.has(key)) bindings.set(key, []);
          bindings.get(key).push([el, attr.name]);
          if (signals.has(key)) write(el, attr.name, signals.get(key));
        }
      }
    }
    const api = {
      set: update, get: name => signals.get(name), action: (name, fn) => actions.set(name, fn),
      dispatch(name, e, el) {
        const fn = actions.get(name);
        if (fn) {e.preventDefault(); fn(e, el);}
      },
      bind, scope,
      onCleanup(fn) {cleanups.add(fn); return () => cleanups.delete(fn);},
      dispose() {
        scopes.delete(root);
        for (const fn of cleanups) {
          try {fn();} catch (error) {console.error(error);}
        }
        cleanups.clear(); bindings.clear(); actions.clear(); effects.clear(); signals.clear();
      },
      keyed(container, key, create, patch) {
        let nodes = new Map();
        return items => {
          const keys = items.map(key);
          if (new Set(keys).size !== items.length) throw new Error('Duplicate key');
          const next = new Map();
          let cursor = container.firstChild;
          items.forEach((item, index) => {
            const id = keys[index];
            const node = nodes.get(id) || create(item);
            patch(node, item, index);
            if (node !== cursor) {
              if (node.parentNode === container && container.moveBefore) container.moveBefore(node, cursor);
              else container.insertBefore(node, cursor);
            }
            cursor = node.nextSibling;
            next.set(id, node);
          });
          while (cursor) {const after = cursor.nextSibling; cursor.remove(); cursor = after;}
          nodes = next;
        };
      },
      signal(name, initial) {
        update(name, initial);
        return {get value() {return signals.get(name);}, set value(v) {update(name, v);}};
      },
      derived(name, keys, compute) {
        const run = () => update(name, compute(...keys.map(k => signals.get(k))));
        for (const k of keys) {
          if (!effects.has(k)) effects.set(k, new Set());
          effects.get(k).add(run);
        }
        run();
        return () => {for (const k of keys) effects.get(k).delete(run);};
      }
    };
    scopes.set(root, api);
    if (root !== document) bind();
    return api;
  }
  const global = scope(document), indexGlobal = global.bind;
  window.alela = global;
  document.addEventListener('input', ({target}) => {
    const key = target.getAttribute('c:bind');
    if (key) scope(owner(target)).set(key, target.type === 'checkbox' ? target.checked : target.value);
  });
  for (const event of ['click','change','input','submit']) {
    document.addEventListener(event, e => {
      const el = Element.prototype.closest.call(e.target, '[c\\:on\\:' + event + ']');
      if (el) scope(owner(el)).dispatch(el.getAttribute('c:on:' + event), e, el);
    });
  }
  function bind() {
    for (const [root, state] of streams) {
      if (!root.isConnected || root.dataset.live !== state.source) {
        state.stream.close();
        streams.delete(root);
      }
    }
    for (const root of document.querySelectorAll('[data-live]')) {
      const url = new URL(root.dataset.live, location.href);
      if (url.origin !== location.origin) continue;
      let state = streams.get(root);
      if (!state) {
        const stream = new EventSource(url);
        state = {stream, source:root.dataset.live, slots:new Map(), values:new Map()};
        streams.set(root, state);
        stream.onopen = () => root.dataset.connection = 'live';
        stream.onerror = () => root.dataset.connection = 'retry';
        stream.onmessage = ({data}) => {
          for (const [name, value] of Object.entries(JSON.parse(data))) {
            state.values.set(name, value);
            for (const el of state.slots.get(name) || []) el.textContent = value;
          }
        };
      }
      state.slots.clear();
      for (const el of root.querySelectorAll('[data-slot]')) {
        if (el.closest('[data-live]') !== root) continue;
        const key = el.dataset.slot;
        if (!state.slots.has(key)) state.slots.set(key, []);
        state.slots.get(key).push(el);
        if (state.values.has(key)) el.textContent = state.values.get(key);
      }
    }
    indexGlobal();
    for (const root of document.querySelectorAll('[data-scope]')) scope(root).bind();
  }
  global.bind = bind;
  new MutationObserver(records => {
    for (const change of records) for (const node of change.removedNodes) {
      if (node.nodeType !== 1 || node.isConnected) continue;
      for (const el of [node, ...Element.prototype.querySelectorAll.call(node, '[data-scope],[data-live]')]) {
        scopes.get(el)?.dispose();
        streams.get(el)?.stream.close();
        streams.delete(el);
      }
    }
  }).observe(document, {childList:true, subtree:true});
  document.addEventListener('submit', async e => {
    const form = e.target;
    if (e.defaultPrevented || !(form instanceof HTMLFormElement)) return;
    // Named controls can shadow inherited DOM methods and properties.
    const native = key => Reflect.get(HTMLFormElement.prototype, key, form);
    if (!native('matches').call(form, 'form[data-live-form]')) return;
    const method = e.submitter?.hasAttribute('formmethod') ? e.submitter.formMethod : native('method');
    if (method !== 'post') return;
    e.preventDefault();
    const dataset = native('dataset');
    if (dataset.busy) return;
    dataset.busy = 'true';
    try {
      const data = new FormData(form, e.submitter);
      const action = e.submitter?.hasAttribute('formaction') ? e.submitter.formAction : native('action');
      const enctype = e.submitter?.hasAttribute('formenctype') ? e.submitter.formEnctype : native('enctype');
      const multipart = enctype === 'multipart/form-data' || Array.from(data.values()).some(value => typeof value !== 'string');
      const body = multipart ? data : new URLSearchParams(data);
      const response = await fetch(action, {method:'POST', body, headers:{Accept:'application/json'}, mode:'same-origin'});
      if (!response.ok) throw new Error(await response.text());
      native('dispatchEvent').call(form, new Event('alela:saved', {bubbles:true}));
    } catch (error) {
      const output = native('querySelector').call(form, '[role=alert]');
      if (output) output.textContent = error.message;
      native('dispatchEvent').call(form, new CustomEvent('alela:error', {detail:error, bubbles:true}));
    } finally {delete dataset.busy;}
  });
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', bind);
  else bind();
})();
