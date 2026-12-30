'use strict';
// The report owns ordering and advice. All values enter the page as text.
// specs/006-project-readiness.md:46
const el = id => document.getElementById(id);
const theme = el('theme');
function useTheme(dark) {
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  const label = dark ? 'Light mode' : 'Dark mode';
  theme.querySelector('span').textContent = label;
  theme.title = label;
  theme.setAttribute('aria-label', 'Switch to '+label.toLowerCase());
}
useTheme(matchMedia('(prefers-color-scheme: dark)').matches);
theme.onclick = () => useTheme(document.documentElement.dataset.theme !== 'dark');

const groups = {Project:'Project files', Factory:'Agent setup', Clients:'Agent setup', Tests:'Tests', CI:'Continuous integration'};
const labels = {all:'All', present:'Found', unknown:'Unknown', absent:'Not found'};
const titles = {
  'inspect-gaps':'Resolve the unknowns',
  'inspect-setup':'Check the existing setup',
  'inspect-clone':'Check the local runtime',
  'inspect-installation':'Check your installation',
  'inspect-test':'Reuse a test',
  'inspect-workflow':'Look inside your workflow',
  'define-behavior':'Start with an example'
};
const notes = {
  go:'A Go manifest can help you locate a module. Check its test command before choosing a pack.',
  node:'A package manifest may contain test scripts. Review them before running anything.',
  typescript:'A TypeScript configuration describes a build boundary. The test runner may use a different one.',
  java:'A Maven project file can point to the project’s test setup. Other Java build tools are outside this scan.',
  tests:'Conventional test filenames suggest where to start. Look for the command that runs a test you recognize.',
  'github-actions':'Workflow files can tell you which checks the team expects. Review the trigger and test command separately.',
  'factory-launcher':'The project launcher can select a local runtime. Review the checkout before running it.',
  'factory-config':'Shared settings can define project checks. Inspect them before proposing changes.',
  'factory-version':'A version pin can identify the release the team expects. The scan does not read its value.',
  'factory-legacy':'An older configuration may need migration. Check with the team before initializing.',
  'factory-record':'A local installation record can help distinguish an initialized machine from a fresh clone. It cannot prove runtime health.'
};
const clientNote = 'This checks the project settings path only. Confirm in the client whether its hooks are active. Global settings are outside the scan.';
let report, filter = 'all', lastRead, related;
const openRows = new Set();
function node(tag, text) {
  const item = document.createElement(tag);
  if (text !== undefined) item.textContent = text;
  return item;
}
function renderFindings() {
  const action = report.actions.find(a => a.id === related);
  el('filters').hidden = !!action;
  el('related').hidden = !action;
  if (action) el('reason').textContent = titleFor(action);
  const sections = new Map();
  for (const f of report.findings) {
    if (action ? !action.finding_ids.includes(f.id) : filter !== 'all' && f.status !== filter) continue;
    const name = Object.hasOwn(groups,f.category) ? groups[f.category] : f.category || 'Other evidence';
    if (!sections.has(name)) {
      const section = node('section');
      section.append(node('h2',name));
      sections.set(name,section);
    }
    const row = node('details');
    row.open = openRows.has(f.id);
    row.ontoggle = () => {
      if (!row.isConnected) return;
      if (row.open) openRows.add(f.id);
      else openRows.delete(f.id);
    };
    const summary = node('summary');
    summary.dataset.finding = f.id;
    const state = node('span',labels[f.status]);
    state.className = 'state '+f.status;
    const label = node('span', f.label);
    if (f.status === 'unknown') label.append(node('small',f.reason));
    summary.append(label,state);
    const detail = node('div');
    detail.append(node('code',f.evidence),node('p',f.category === 'Clients' ? clientNote : notes[f.id] || 'Review this finding in the checkout.'));
    if (f.status === 'absent') detail.append(node('p','No match within the scan scope. Your project may use a different location.'));
    row.append(summary,detail);
    sections.get(name).append(row);
  }
  el('groups').replaceChildren(...sections.values());
  for (const button of el('filters').children) {
    button.setAttribute('aria-pressed',String(button.dataset.filter === filter));
  }
}
function titleFor(action) {
  return Object.hasOwn(titles,action.id) ? titles[action.id] : 'Review this checkout';
}
function stepFor(id) {
  return Array.from(el('actions').children).find(item => item.dataset.action === id);
}
function focusEvidence() {
  const first = el('groups').querySelector('summary');
  if (!first) {
    el('back').focus();
    return;
  }
  first.parentElement.open = true;
  first.focus();
  el('related').scrollIntoView({block:'start'});
}
function back() {
  const item = stepFor(related);
  related = undefined;
  renderFindings();
  item.querySelector('details').open = true;
  item.querySelector('.show').focus();
  item.scrollIntoView({block:'nearest'});
}
el('back').onclick = back;
el('evidence').onkeydown = event => {
  if (related && event.key === 'Escape') back();
};
function renderAction(action, index, selected) {
  const item = el('step').content.firstElementChild.cloneNode(true);
  item.dataset.action = action.id;
  item.querySelector('details').open = action.id === selected;
  item.querySelector('.number').textContent = index+1;
  item.querySelector('.title').textContent = titleFor(action);
  item.querySelector('.description').textContent = action.description;
  item.querySelector('.impact').textContent = action.impact;
  item.querySelector('.show').onclick = () => {
    related = action.id;
    renderFindings();
    focusEvidence();
  };
  item.querySelector('.copy').onclick = () => copyGuide(action);
  return item;
}
async function copyGuide(action) {
  let copied = false;
  try {
    await navigator.clipboard.writeText(action.guide);
    copied = true;
  } catch {
    // Clipboard permission is optional. Offer a keyboard-selectable link instead.
  }
  if (!report.actions.some(a => a.id === action.id && a.guide === action.guide)) return;
  const item = stepFor(action.id);
  const guide = item.querySelector('.guide');
  guide.hidden = copied;
  if (!copied) {
    guide.value = action.guide;
    if (document.activeElement === item.querySelector('.copy')) {
      guide.focus();
      guide.select();
    }
  }
  item.querySelector('[role=status]').textContent = copied ? 'Copied' : 'Copy the guide address above.';
}
function restoreStepFocus(active, id, selected) {
  const item = stepFor(id);
  if (!item || active.matches('summary')) {
    (item || stepFor(selected)).querySelector('summary').focus();
    return;
  }
  if (active.matches('.guide') && report.actions.some(a => a.id === id && a.guide === active.value)) {
    const guide = item.querySelector('.guide');
    guide.value = active.value;
    guide.hidden = false;
    guide.focus();
    guide.setSelectionRange(active.selectionStart, active.selectionEnd, active.selectionDirection);
    return;
  }
  item.querySelector(active.matches('.show') ? '.show' : '.copy').focus();
}
function render() {
  // A keyboard user may have moved into the report while the scan was pending.
  const active = document.activeElement;
  const {finding, filter: focusedFilter} = active?.dataset || {};
  const step = active?.closest('[data-action]')?.dataset.action;
  const opened = el('actions').querySelector('details[open]')?.parentElement.dataset.action;
  const exists = id => report.actions.some(a => a.id === id);
  const selected = exists(opened) ? opened : report.actions[0].id;
  if (!exists(related)) related = undefined;
  el('actions').replaceChildren(...report.actions.map((a, index) => renderAction(a, index, selected)));
  el('scope').textContent = report.scope+'.';
  el('filters').replaceChildren();
  for (const [key,title] of Object.entries(labels)) {
    const count = report.findings.filter(f => key === 'all' || f.status === key).length;
    if (!count && key === filter) filter = 'all';
    const button = node('button',title);
    button.append(node('span',count));
    button.disabled = !count;
    button.dataset.filter = key;
    button.onclick = () => { filter = key; renderFindings(); };
    el('filters').append(button);
  }
  renderFindings();
  el('report').hidden = false;
  if (step) {
    restoreStepFocus(active, step, selected);
  } else if (finding || focusedFilter || (active === el('back') && !related)) {
    const controls = el('evidence').querySelectorAll(finding ? '[data-finding]' : '[data-filter]:enabled');
    const target = [...controls].find(item => finding ?
      item.dataset.finding === finding : item.dataset.filter === focusedFilter);
    (target || (related ? el('back') : el('filters').querySelector('[aria-pressed=true]'))).focus();
  }
}
async function scan() {
  const button = el('rescan');
  if (button.getAttribute('aria-disabled') === 'true') return;
  button.setAttribute('aria-disabled','true');
  el('status').textContent = 'Inspecting project files…';
  try {
    const response = await fetch('./snapshot',{cache:'no-store',mode:'same-origin',redirect:'error',signal:AbortSignal.timeout(12000)});
    if (!response.ok) throw Error();
    const data = await response.json();
    if (data.schema_version !== 1 || !Array.isArray(data.findings) || !Array.isArray(data.actions) ||
        !data.actions.length || data.actions.length > 3 || data.actions.some(a =>
          !Array.isArray(a.finding_ids) || !a.finding_ids.length ||
          a.finding_ids.some(id => !data.findings.some(f => f.id === id)))) throw Error();
    report = data;
    render();
    lastRead = new Date().toLocaleTimeString();
    el('status').textContent = (report.coverage === 'partial' ? 'Partial scan' : 'Scan complete')+' · '+lastRead;
    el('warning').hidden = true;
  } catch {
    el('status').textContent = lastRead ? 'Previous scan · '+lastRead : 'Scan unavailable';
    el('warning').hidden = false;
    el('warning').textContent = 'Could not refresh. Check the Git root and the terminal serving this page, then rescan.';
  } finally {
    button.setAttribute('aria-disabled','false');
  }
}
el('rescan').onclick = scan;
scan();
