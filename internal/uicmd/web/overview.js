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
let report, filter = 'all', lastRead;
const openRows = new Set();
function node(tag, text) {
  const item = document.createElement(tag);
  if (text !== undefined) item.textContent = text;
  return item;
}
function renderFindings() {
  const sections = new Map();
  for (const f of report.findings) {
    if (filter !== 'all' && f.status !== filter) continue;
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
    detail.append(node('code',f.evidence),node('p',notes[f.id] || clientNote));
    if (f.status === 'absent') detail.append(node('p','No match within the scan scope. Your project may use a different location.'));
    row.append(summary,detail);
    sections.get(name).append(row);
  }
  el('groups').replaceChildren(...sections.values());
  for (const button of el('filters').children) {
    button.setAttribute('aria-pressed',String(button.dataset.filter === filter));
  }
}
function render() {
  // A keyboard user may have moved into the report while the scan was pending.
  const {finding, filter: focusedFilter} = document.activeElement.dataset;
  const action = report.actions[0];
  el('action').textContent = titles[action.id] || 'Review this checkout';
  el('description').textContent = action.description;
  el('impact').textContent = action.impact;
  el('guide').textContent = action.guide;
  el('guide').hidden = true;
  el('feedback').textContent = '';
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
  if (finding || focusedFilter) {
    const controls = el('evidence').querySelectorAll('summary, button:enabled');
    const target = Array.from(controls).find(item => finding ?
      item.dataset.finding === finding : item.dataset.filter === focusedFilter);
    (target || el('filters').querySelector('[aria-pressed=true]')).focus();
  }
}
el('copy').onclick = async () => {
  const action = report.actions[0];
  try {
    await navigator.clipboard.writeText(action.guide);
    if (action === report.actions[0]) el('feedback').textContent = 'Copied';
  } catch {
    if (action !== report.actions[0]) return;
    el('guide').hidden = false;
    el('feedback').textContent = 'Select the address to copy it.';
  }
};
async function scan() {
  const button = el('rescan');
  if (button.getAttribute('aria-disabled') === 'true') return;
  button.setAttribute('aria-disabled','true');
  el('status').textContent = 'Inspecting project files…';
  try {
    const response = await fetch('./snapshot',{cache:'no-store',mode:'same-origin',redirect:'error',signal:AbortSignal.timeout(12000)});
    if (!response.ok) throw Error();
    const data = await response.json();
    if (data.schema_version !== 1 || !data.actions?.length || !Array.isArray(data.findings)) throw Error();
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
