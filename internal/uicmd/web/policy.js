'use strict';
// Keep the two results local to this page. specs/007-policy-explorer.md:33
const form = document.querySelector('form');
const fields = ['harness', 'role', 'action', 'path'];
const titles = {
  would_deny: 'Would block this edit',
  no_denial: 'No block from this rule',
  not_covered: 'Outside this rule',
  unknown: 'Can’t predict this edit'
};
const scenario = () => fields.map(id => el(id).value);
let revision = 0;
let pending;
let displayed;

function invalidate() {
  revision++;
  pending?.abort();
  displayed = null;
  el('keep').hidden = true;
  el('latest').replaceChildren();
  el('message').textContent = 'Choose Preview edit to check these inputs.';
  el('path').removeAttribute('aria-invalid');
}

function show(report, inputs) {
  const item = el('result').content.firstElementChild.cloneNode(true);
  item.dataset.prediction = report.prediction;
  item.querySelector('h3').textContent = titles[report.prediction];
  // Backslashes are invalid in a scenario, so escapes cannot be mistaken for literal input.
  item.querySelector('code').textContent = inputs[3].replace(/\p{Cf}|^ | $|[^\S ]/gu,
    c => '\\u{' + c.codePointAt(0).toString(16) + '}');
  item.querySelector('.selection').textContent = fields.slice(0,3).map(id => el(id).selectedOptions[0].text).join(' · ');
  item.querySelector('.reason').textContent = report.reason;
  item.querySelector('.advice').textContent = report.next_step;
  el('latest').replaceChildren(item);
  el('message').textContent = '';
  el('keep').hidden = false;
  displayed = inputs;
}

async function preview() {
  invalidate();
  const token = revision;
  const inputs = scenario();
  pending = new AbortController();
  el('message').textContent = 'Checking the rule…';
  try {
    const response = await fetch('preview', {
      method:'POST', mode:'same-origin', credentials:'omit', redirect:'error',
      referrerPolicy:'origin', referrer:location.origin+'/',
      body:new URLSearchParams(fields.map((id,i) => [id, inputs[i]])),
      signal:pending.signal
    });
    if (token !== revision) return;
    if (response.status === 400 || response.status === 413) {
      el('path').setAttribute('aria-invalid','true');
      el('message').textContent = 'Use a relative path of up to 4096 bytes. Leave out leading dashes, backslashes, control characters and . or .. segments.';
      return;
    }
    if (!response.ok) throw Error();
    const report = await response.json();
    if (token !== revision) return;
    if (scenario().some((value,i) => value !== inputs[i])) return invalidate();
    if (report.observed !== false || !Object.hasOwn(titles, report.prediction)) throw Error();
    show(report, inputs);
  } catch {
    if (token === revision) el('message').textContent = 'Preview unavailable. Check the Console is running at the Git root, then try again.';
  }
}

form.oninput = invalidate;
form.onsubmit = event => { event.preventDefault(); preview(); };
el('keep').onclick = () => {
  if (!displayed || scenario().some((value,i) => value !== displayed[i])) return invalidate();
  el('baseline').replaceChildren(el('latest').firstElementChild.cloneNode(true));
  el('announcement').textContent = el('clear').hidden ? 'Prediction kept for comparison.' : 'Comparison replaced.';
  el('clear').hidden = false;
  el('keep').textContent = 'Replace comparison';
  el('path').focus();
  el('path').select();
};
const hint = el('baseline').cloneNode(true);
el('clear').onclick = () => {
  el('baseline').replaceWith(hint.cloneNode(true));
  el('announcement').textContent = 'Comparison removed.';
  el('clear').hidden = true;
  el('keep').textContent = 'Keep for comparison';
  el('path').focus();
};
form.hidden = false;
window.addEventListener('pagehide', () => {
  invalidate();
  el('clear').click();
  form.reset();
});
preview();
