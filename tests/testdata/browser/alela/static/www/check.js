window.addEventListener("alela:error", e => report(String(e.detail)));
window.addEventListener("unhandledrejection", e => report(String(e.reason)));
window.addEventListener("error", e => report(String(e.message)));
const report = message => fetch('/result', {method:'POST', body:new URLSearchParams({message})});
const wait = ms => new Promise(resolve => setTimeout(resolve, ms));
async function until(test, label) {
  for (let i=0; i<200; i++) {
    if (await test()) return;
    await wait(50);
  }
  throw Error(label);
}
async function check() {
  const section = document.querySelector('section');
  const scope = alela.scope(section);
  let cleaned = 0;
  scope.onCleanup(() => cleaned++);
  const total = scope.signal('total', 0);
  scope.action('count', () => total.value++);
  alela.bind();
  alela.bind();
  section.querySelector('button').click();
  if (section.querySelector('output').textContent !== '1') throw Error('duplicate or missing action');
  await until(() => section.querySelector('span').textContent === 'connected', 'SSE snapshot');
  await until(() => document.body.dataset.boots === '!', 'WASM initialization');
  const form = document.querySelector('form');
  let saved = 0;
  form.addEventListener('alela:saved', () => saved++);
  form.querySelector('button').click();
  await until(() => saved === 1, 'form submission');
  section.remove();
  await wait(0);
  if (cleaned !== 1 || document.body.dataset.boots !== '!') throw Error('lifecycle mismatch');
  const page = Number(location.search.slice(1));
  if (page < 2) location.assign('/?' + (page + 1));
  else await until(async () => (await report('ok')).ok, 'stream cleanup or duplicate save');
}
window.addEventListener('load', () => check().catch(error => report(String(error))));
