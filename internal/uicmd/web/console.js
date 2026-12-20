// A checkpoint and an agent invocation answer different questions.
// specs/004-factory-console.md:51
'use strict';

const byId = id => document.getElementById(id);
const labels = {codex: 'Codex', claude: 'Claude Code', opencode: 'OpenCode'};
const groups = ['Needs you', 'Recorded active', 'Finished locally'];
const pretty = value => value.replaceAll('_', ' ').replace(/^[a-z]/, c => c.toUpperCase());
const when = value => value ? new Date(value).toLocaleString(undefined, {dateStyle:'medium',timeStyle:'medium'}) : 'Time unavailable';
const elapsed = row => row.status === 'active' ? 'In progress at last write' : row.seconds.toLocaleString(undefined,{maximumFractionDigits:2})+' s';
const price = row => row.estimate == null ? 'Unknown cost' : '$'+row.estimate.toLocaleString('en-US',{maximumSignificantDigits:6})+' est.';
const key = row => row.session+'/'+row.task;
const active = row => row.status === 'active';
let lane = 'Session', expanded = false;
let snapshot, tasks, selected, query = '', tab = 'Overview', lastResponse, lastRead;

// All project values become text nodes, never executable markup or navigation targets.
function node(tag, cls, ...children) {
  const element = document.createElement(tag);
  element.className = cls;
  element.append(...children);
  return element;
}
const div = (cls,...items) => node('div',cls,...items);
const small = text => node('span','sub',text);
const code = text => node('code','',text);
function button(id, label, action, cls, pressed) {
  const b = node('button',cls,label);
  b.dataset.key = id;
  if (pressed !== undefined) b.setAttribute('aria-pressed', String(pressed));
  b.onclick = action;
  return b;
}

function group(t) {
  if (t.loop?.uncertain || t.runs.some(r => active(r) && r.outcome !== 'running')) return 0;
  if (active(t.loop || {}) || t.runs.some(active)) return 1;
  if (t.loop && !['approved','manual_passed'].includes(t.loop.outcome)) return 0;
  return t.runs[0] && t.runs[0].outcome !== 'completed' ? 0 : 2;
}
function classify(data) {
  const map = new Map();
  function task(row) {
    const id = key(row);
    if (!map.has(id)) map.set(id,{id,task:row.task,session:row.session,runs:[],started:''});
    const t = map.get(id);
    if (t.started < row.started) t.started = row.started;
    return t;
  }
  data.loops.forEach(row => {task(row).loop = row});
  data.runs.forEach(row => task(row).runs.push(row));
  const result = Array.from(map.values());
  for (const t of result) {
    t.runs.reverse();
    t.group = group(t);
  }
  return result.sort((a,b) => a.group-b.group || b.started.localeCompare(a.started));
}
function choose(t) {
  selected=t.id;
  tab='Overview';
  expanded=false;
  render();
  byId('decision').scrollIntoView({block:'nearest'});
}

function status(row) {
  const tone = active(row) && row.outcome==='running' ? 'blue' : row.outcome==='completed' ? 'green' : 'amber';
  return node('span','badge '+tone,active(row)&&row.outcome==='running'?'Recorded active':pretty(row.outcome));
}
function primary(t) {
  return t.runs.find(active) || (t.loop && active(t.loop) ? t.loop : t.runs[0] || t.loop);
}
function cardState(t) {
  if (t.loop?.uncertain || t.runs.some(r=>active(r) && r.outcome!=='running')) return 'Ownership uncertain';
  if (t.group===1) return 'Last seen active';
  if (t.loop && !['approved','manual_passed'].includes(t.loop.outcome)) return pretty(t.loop.outcome);
  return pretty(t.runs[0]?.outcome || t.loop.outcome);
}
function taskCard(t) {
  const r=primary(t);
  const name=r.mode==='manual'?'Manual':labels[r.harness];
  const role=r.role?pretty(r.role):pretty(r.phase);
  const result=cardState(t)+(snapshot.unavailable.length?' · Partial history':'');
  const icon=node('span','avatar '+r.harness,div('bot'));
  icon.setAttribute('aria-hidden','true');
  const body=div('stack',div('between',node('strong','',t.task),node('span','arrow',t.id===selected?'●':'→')),
    div('row',icon,div('grow',div('agentName',name+' · '+role),small(lane==='Session'?result:t.session+' · '+result))));
  return button('task-'+t.id,body,()=>choose(t),'task g'+t.group,t.id===selected);
}

function board(panel){
  const list=div('lanes');
  const notice=div('hint','The selected task is hidden by your search. Select a result or clear the search to see its next step.');
  notice.setAttribute('role','status');
  function fill(){
    const lanes=new Map();
    const counts=[0,0,0];
    let selectionVisible=false;
    for(const t of tasks) {
      const r=primary(t);
      const harness=r.mode==='manual'?'Manual':labels[r.harness];
      if(!(t.id+' '+harness+' '+(r.role||'')).toLowerCase().includes(query.toLowerCase())) continue;
      if(t.id===selected) selectionVisible=true;
      const name=lane==='Session'?t.session:harness;
      if(!lanes.has(name)) lanes.set(name,[[],[],[]]);
      lanes.get(name)[t.group].push(t);
      counts[t.group]++;
    }
    panel.hidden=Boolean(query) && !selectionVisible;
    notice.hidden=!panel.hidden;
    const columns=groups.map((label,i)=>div('column',div('dot g'+i),label,code(String(counts[i]))));
    list.replaceChildren(div('lane headings',small(lane),...columns));
    for(const [name,cells] of lanes) {
      const line=div('lane',node('h3','laneName',name));
      for(const [index,entries] of cells.entries()){
        const cell=div('cell');
        if(entries.length) cell.append(small(groups[index]),...entries.map(taskCard));
        else cell.append(node('span','dash','—'));
        line.append(cell);
      }
      list.append(line);
    }
    if(!lanes.size) list.append(div('pad','No tasks match your search.'));
  }
  const input = node('input','search');
  input.type='search';
  input.placeholder='Find a task, session or agent';
  input.setAttribute('aria-label',input.placeholder);
  input.value=query;
  input.oninput=()=>{query=input.value;fill()};
  input.dataset.key='search';
  const modes=div('switch',...['Session','Harness'].map(name=>button(name,name,()=>{lane=name;render()},'mode',lane===name)));
  fill();
  return node('section','board',div('between',node('h2','','Work board'),div('row',input,modes)),notice,list);
}

function guidance(t){
  const l=t.loop, r=primary(t);
  if(l?.uncertain || t.runs.some(a=>active(a)&&a.outcome!=='running'))
    return ['Confirm the previous process stopped','The factory could not confirm shutdown. Check the owning terminal and any child processes before recovery.'];
  if(t.group===1) return ['Let the current run finish','The last record was active. Check the owning terminal if progress has stopped. Starting a second run risks overlapping work.'];
  if(t.group===0) {
    const cause=l && !['approved','manual_passed'].includes(l.outcome)?l.outcome:r.outcome;
    const steps={
      interrupted:['Check the interrupted run','The run stopped before finishing. Inspect the last recorded step and confirm the process has exited before deciding whether to retry.'],
      timeout:['Investigate the timeout','Check which attempt ran out of time. Confirm the process stopped before changing limits.'],
      manual_failed:['Inspect the failed local check','The configured command failed. Review its output in the terminal before editing code or running it again.'],
      attempt_limit:['Review the last failed attempt','The loop reached its attempt limit. Inspect the remaining failure before authorizing more work.'],
      no_progress:['Revisit the repair plan','The repair made no source progress. Review the check and the task scope before spending another attempt.'],
      repeated_failure:['Investigate the repeated failure','The same check failed against the same source. Inspect the failure before asking an agent to try again.'],
      failed:['Review the failed invocation','Check the attempt history and terminal output to find the failed step before retrying.'],
      launch_error:['Check the harness setup','The agent could not start successfully. Inspect the local CLI and its configuration.'],
      output_limit:['Investigate the output limit','The invocation exceeded its output allowance. Inspect the last attempt before retrying.']
    };
    return steps[cause]||['Inspect the handoff','Read the checkpoint’s stop reason and next action before allowing another run.'];
  }
  if(l?.outcome==='manual_passed') return ['Review what the check covered','The manual check passed. It did not implement or review the task. Inspect the evidence and confirm the intended behavior.'];
  if(l?.outcome==='approved') return ['Review the change and independent CI','The loop recorded reviewer approval for its snapshot. Confirm the revision is still current and obtain any required human approvals.'];
  return ['Check the result against the task','The agent invocation finished. Inspect its changes and check the acceptance criteria before requesting review.'];
}

function copyButton(command) {
  return button('copy','Copy command',async e=>{
    const b=e.currentTarget;
    try{await navigator.clipboard.writeText(command);b.textContent='Copied'}
    catch{b.textContent='Select the command to copy'}
    setTimeout(()=>{b.textContent='Copy command'},2600);
  },'copy');
}
function decision(t) {
  const [title,why]=guidance(t);
  const inspect=t.loop
    ? './factory loop status --session '+t.session+' --task '+t.task
    : './factory budget report --session '+t.session;
  const action=button('inspect',expanded?'Hide details':'Inspect activity →',()=>{expanded=!expanded;render()},'inspect');
  action.setAttribute('aria-expanded',String(expanded));
  const head=div('between',div('row',node('span','badge g'+t.group,groups[t.group]),code(t.id)),action);
  const panel=div('decision g'+t.group,head,node('h2','title',title),node('p','',why),
    div('command',code(inspect),copyButton(inspect)));
  panel.id='decision';
  if(expanded) panel.append(detail(t));
  return panel;
}
function row(label,value) {
  return div('fact',small(label),node('strong','',value));
}
function overview(t) {
  const pane = div('pane');
  const l=t.loop;
  if (l) {
    const state = l.uncertain?'Ownership uncertain':active(l)?'Recorded active':pretty(l.outcome);
    pane.append(div('between',node('h3','','Loop checkpoint'),node('span','badge g'+t.group,state)),
      div('facts',row('Mode',pretty(l.mode)+' · '+labels[l.harness]),row('Recorded phase',pretty(l.phase)),row('Elapsed',elapsed(l)),
        row('Started',when(l.started)),row('Loop attempts',l.attempts),row('Status',pretty(l.status))));
    if (l.mode==='manual') pane.append(div('hint','Manual checks run without an agent. A passing check only covers the configured command.'));
  }
  if (t.runs.length) {
    const recent=t.runs[0];
    pane.append(div('between',node('h3','','Latest invocation'),status(recent)),
      div('facts',row('Harness',labels[recent.harness]),row('Role',pretty(recent.role)),row('Attempt',recent.attempt),
        row('Started',when(recent.started)),row('Elapsed',elapsed(recent)),row('Client estimate',price(recent))));
  } else if(!snapshot.unavailable.includes('budget')) {
    pane.append(div('hint','No budgeted agent invocations recorded for this task.'));
  }
  return pane;
}
function history(t, receipts) {
  const pane = div('pane');
  if(snapshot.unavailable.includes('budget')) return div('hint','Budget history unavailable.');
  const rows=receipts?t.runs.filter(r=>r.digest):t.runs;
  if(!rows.length) return div('hint',receipts?'No context receipts recorded. This does not establish what other tools supplied.':'No managed invocations recorded.');
  if(receipts) pane.append(div('hint','Written means the input was written to the harness. It cannot show whether the model used it.'));
  for(const r of rows){
    const entry = div('entry',div('between',node('strong','',labels[r.harness]+' · '+pretty(r.role)),
      receipts?node('span','badge '+(r.delivery==='written'?'green':'amber'),pretty(r.delivery)):status(r)),
      small('Attempt '+r.attempt+' · '+when(r.started)));
    if(receipts) entry.append(row('Payload',r.bytes.toLocaleString()+' bytes'),small('SHA-256'),code(r.digest));
    else entry.append(div('row',code(r.id),small(elapsed(r)),small(price(r))));
    pane.append(entry);
  }
  return pane;
}
function detail(t) {
  const nav=div('tabs');
  for (const name of ['Overview','Attempts','Context']) {
    nav.append(button('tab-'+name,name,()=>{tab=name;render()},'tab',tab===name));
  }
  return node('section','detail',nav,tab==='Overview'?overview(t):history(t,tab==='Context'));
}
function render() {
  const focus=document.activeElement;
  const key=focus?.dataset.key;
  const app=byId('app');
  app.replaceChildren();
  if(!tasks.length){
    const plan='./factory loop plan --harness codex --session local --task first-check';
    if(snapshot.unavailable.length) app.append(div('empty',node('h2','','History unavailable'),small('Check the source listed above and refresh.')));
    else app.append(div('empty',div('avatar codex',div('bot')),node('h2','','No managed tasks yet'),
      node('p','','In another terminal in this checkout, preview the configured check. This step runs no checks and starts no agent.'),
      div('command',code(plan),copyButton(plan)),
      small('If you trust the configured command, run it once in manual mode. The task will appear here automatically.'),
      code('./factory loop run --mode manual --harness codex --session local --task first-check')));
    return;
  }
  if(!selected) selected=tasks[0].id;
  const t=tasks.find(x=>x.id===selected);
  const panel=t?decision(t):div('decision',node('h2','','Selected task unavailable'),
    small(selected+' is absent from this snapshot. Choose a task or wait for the next update.'));
  app.append(panel,board(panel));
  if(key){
    const target=Array.from(app.querySelectorAll('[data-key]')).find(n=>n.dataset.key===key);
    target?.focus({preventScroll:true});
    if(key==='search' && target) target.setSelectionRange(focus.selectionStart,focus.selectionEnd);
  }
}
async function refresh(){
  const control=byId('refresh');
  if(control.disabled) return;
  control.disabled=true;
  const warning=byId('warning');
  try{
    const response=await fetch('./snapshot',{cache:'no-store',mode:'same-origin',redirect:'error',signal:AbortSignal.timeout(12000)});
    if(!response.ok) throw Error();
    const text=await response.text();
    if(text!==lastResponse){
      snapshot=JSON.parse(text);
      tasks=classify(snapshot);
      render();
      lastResponse=text;
    }
    warning.hidden=!snapshot.unavailable.length;
    warning.textContent='Incomplete history · Unavailable: '+snapshot.unavailable.join(', ')+'. Only readable records are shown. Check permissions and file integrity before retrying work.';
    lastRead=new Date().toLocaleTimeString();
    byId('sync').textContent='Updated '+lastRead;
  }catch{
    byId('sync').textContent='Disconnected';
    warning.hidden=false;
    warning.textContent=lastRead?'Stale view · Last read at '+lastRead+'. Check the terminal and refresh.':'Cannot read local history. Check the terminal and refresh.';
  }finally{
    control.disabled=false;
  }
}
byId('refresh').onclick=refresh;
document.addEventListener('visibilitychange',()=>{if(!document.hidden) refresh()});
setInterval(()=>{if(!document.hidden) refresh()},5000);
refresh();

const themeButton=byId('theme');
const system=matchMedia('(prefers-color-scheme: dark)');
function theme(dark){
  document.documentElement.dataset.theme=dark?'dark':'light';
  const name=dark?'Light mode':'Dark mode';
  themeButton.textContent=dark?'☼  '+name:'☾  '+name;
  themeButton.setAttribute('aria-label','Switch to '+name.toLowerCase());
}
theme(system.matches);
themeButton.onclick=()=>theme(document.documentElement.dataset.theme!=='dark');
