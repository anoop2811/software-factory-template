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
let lane = 'Session', view = 'work', order = 'seconds';
let showDaily = false;
let snapshot, tasks=[], selected, query = '', tab = 'Overview', lastResponse, lastRead;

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
function choose(t,section='Overview') {
  selected=t.id;
  tab=section;
  view='work';
  render();
  const panel=byId('decision');
  panel.focus({preventScroll:true});
  if(matchMedia('(max-width:1050px)').matches) panel.scrollIntoView({block:'start'});
  else if(section==='Attempts') window.scrollTo(0,0);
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
const paths = {
  work:'M3 4h18v16H3z M9 4v16 M15 4v16',
  usage:'M4 20V10h3v10z M11 20V4h3v16z M18 20v-7h3v7z',
  refresh:'M20 10a8 8 0 1 0-2 8 M20 4v6h-6',
  sun:'M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5M17.5 17.5 19 19M5 19l1.5-1.5M17.5 6.5 19 5 M16.5 12a4.5 4.5 0 1 1-9 0 4.5 4.5 0 1 1 9 0',
  moon:'M21 14a9 9 0 0 1-11-11 9 9 0 1 0 11 11Z',
  search:'M17 10a7 7 0 1 0-14 0 7 7 0 1 0 14 0 M15 15l6 6',
  back:'M20 12H4m7-7-7 7 7 7',
  arrow:'M4 12h16m-7-7 7 7-7 7',
  terminal:'M4 6l6 6-6 6 M13 18h7',
  g0:'M12 3 2 20h20L12 3Z M12 9v4m0 3v.4',
  g1:'M12 3a9 9 0 1 0 9 9 M12 3v9h9 M16 4l.2.1M20 8l.1.2',
  g2:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0 M8 12l3 3 5-6',
};
function icon(name) {
  const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');
  const path=document.createElementNS(svg.namespaceURI,'path');
  svg.setAttribute('viewBox','0 0 24 24');
  svg.setAttribute('aria-hidden','true');
  path.setAttribute('d',paths[name]);
  svg.append(path);
  return svg;
}
function plural(n,word) {return n.toLocaleString()+' '+word+(n===1?'':'s')}
function stateBadge(t) {return node('span','badge g'+t.group,icon('g'+t.group),groups[t.group])}
function duration(seconds) {
  if(!Number.isFinite(seconds)) return 'Unavailable';
  if(seconds<60) return seconds.toLocaleString(undefined,{maximumSignificantDigits:3})+' s';
  const minutes=Math.floor(seconds/60);
  return minutes<60?minutes+'m '+Math.floor(seconds%60)+'s':Math.floor(minutes/60)+'h '+minutes%60+'m';
}
function harnessName(r) {return r.mode==='manual'?'Manual check':labels[r.harness]}
function taskCard(t) {
  const r=primary(t);
  const role=r.role?pretty(r.role):r.phase==='finished'||r.mode==='manual'?'':pretty(r.phase);
  const meta=lane==='Session'?harnessName(r):t.session;
  const state=cardState(t).replace(/^Manual /,'Check ');
  const body=div('stack',div('between',node('strong','',t.task),icon('arrow')),
    div('agentName',meta+(role?' · '+role:'')),
    div('between',small(state),small(t.runs.length?plural(t.runs.length,'run'):active(r)?'':duration(r.seconds))));
  if(snapshot.unavailable.length) body.append(small('Partial history'));
  const b=button('task-'+t.id,body,()=>choose(t),'task g'+t.group,t.id===selected);
  b.setAttribute('aria-label',[t.session,t.task,harnessName(r),role,groups[t.group],state].filter(Boolean).join(', '));
  return b;
}
function board(panel) {
  const list=div('lanes'), summary=small('');
  const notice=div('placeholder',icon('search'),node('h3','','Choose a visible task'),small('Select a result or clear your search to return to the previous task.'));
  notice.setAttribute('role','status');
  function fill(){
    const lanes=new Map(),counts=[0,0,0];
    let selectionVisible=false;
    for(const t of tasks) {
      const r=primary(t), harness=harnessName(r);
      if(!(t.id+' '+harness+' '+(r.role||'')).toLowerCase().includes(query.trim().toLowerCase())) continue;
      if(t.id===selected) selectionVisible=true;
      const name=lane==='Session'?t.session:harness;
      if(!lanes.has(name)) lanes.set(name,[[],[],[]]);
      lanes.get(name)[t.group].push(t);
      counts[t.group]++;
    }
    panel.hidden=Boolean(query.trim()) && !selectionVisible;
    notice.hidden=!panel.hidden;
    const total=counts.reduce((a,b)=>a+b,0);
    summary.textContent=plural(total,'task')+' · '+counts[0]+' need'+(counts[0]===1?'s':'')+' attention';
    const columns=groups.map((label,i)=>div('column g'+i,icon('g'+i),label,node('span','count',String(counts[i]))));
    list.replaceChildren(div('lane headings',small(lane),...columns));
    for(const [name,cells] of lanes) {
      const line=div('lane',node('h3','laneName',name,small(plural(cells.flat().length,'task'))));
      for(const [index,entries] of cells.entries()){
        const cell=div('cell');
        if(entries.length) cell.append(div('mobileState g'+index,icon('g'+index),groups[index]),...entries.map(taskCard));
        else cell.classList.add('vacant');
        line.append(cell);
      }
      list.append(line);
    }
    if(!lanes.size) list.append(div('pad','No matching tasks. Try a different task, session or agent.'));
  }
  const input=node('input','search');
  input.type='search';
  input.placeholder='Find task, session or agent';
  input.setAttribute('aria-label',input.placeholder);
  input.value=query;
  input.oninput=()=>{query=input.value;fill()};
  input.dataset.key='search';
  const modes=div('switch',...['Session','Harness'].map(name=>button(name,name,()=>{lane=name;render()},'mode',lane===name)));
  modes.setAttribute('role','group');
  modes.setAttribute('aria-label','Group rows by');
  fill();
  const heading=div('between',node('h2','','Task board'),summary);
  const tools=div('between tools',node('label','find',icon('search'),input),div('row',small('Group by'),modes));
  return div('workspace',node('section','board',heading,tools,list),node('aside','inspector',panel,notice));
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
      manual_failed:['Local check failed',l.checks?.length?'The project check exited unsuccessfully. No agent ran.':'No check details were recorded. Inspect the configured check before deciding whether to run it again.'],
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
  return button('copy-'+command,'Copy command',async e=>{
    const b=e.currentTarget;
    try{await navigator.clipboard.writeText(command);b.textContent='Copied'}
    catch{b.textContent='Select the command to copy'}
    setTimeout(()=>{b.textContent='Copy command'},2600);
  },'copy');
}
function checkEvidence(checks) {
  const signals={
    test_failure:'The output reported a test failure. Check the failing assertions against the expected behavior.',
    build_failure:'The output reported a build error. Check compiler and dependency compatibility.',
    deadline:'A deadline expired. Check for blocked work before increasing a timeout.',
    command_missing:'A command was missing. Check the tools available on PATH.',
    permission_denied:'The output reported a permission error. Check access to the required files and tools.'
  };
  const list=div('checks');
  for(const [i,c] of checks.entries()){
    const label=c.exitCode==null?'Exit unavailable':'Exit '+c.exitCode;
    const line=div('checkLine',node('strong','',i===0?'Last check':'Earlier check'),
      node('span','',pretty(c.outcome)),node('span','',label),node('span','',elapsed(c)));
    list.append(line);
    if(i===0 && c.outcome==='failed') {
      const hint=signals[c.diagnostic]||'No specific cause was recorded. Review the project check and its prerequisites. Raw output is not stored.';
      list.append(div('checkNote',hint));
    }
  }
  return list;
}
function decision(t) {

  const [title,why]=guidance(t);
  const inspect=t.loop
    ? './factory loop status --session '+t.session+' --task '+t.task
    : './factory budget report --session '+t.session;
  const back=button('back',div('row',icon('back'),'Back to board'),()=>{
    const target=Array.from(document.querySelectorAll('.task')).find(b=>b.getAttribute('aria-pressed')==='true');
    target?.focus({preventScroll:true});
    target?.scrollIntoView({block:'center'});
  },'back');
  const head=div('panelHead',div('between',small(t.session),stateBadge(t)),node('h2','',t.task));
  const next=div('next',node('h3','',title),node('p','',why));
  const terminal=div('terminal',code(inspect),copyButton(inspect));
  if(t.loop?.checks?.length) {
    next.append(checkEvidence(t.loop.checks),
      node('details','inspect',node('summary','','View status command'),terminal));
  } else {
    next.append(terminal);
  }

  const panel=div('decision',back,head,next,detail(t));
  panel.id='decision';
  panel.tabIndex=-1;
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
        row('Started',when(recent.started)),row('Elapsed',elapsed(recent)),row('Client estimate',price(recent)),
        row('Input tokens',tokens(recent,'inputTokens')),row('Output tokens',tokens(recent,'outputTokens'))));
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
    else entry.append(div('row',code(r.id),small(elapsed(r)),small(price(r))),
      small('Tokens · Input '+tokens(r,'inputTokens')+' · Output '+tokens(r,'outputTokens')));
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
function tokens(r,key) {
  return r[key]==null?'Unknown':BigInt(r[key]).toLocaleString();
}
function headers(cls,...names) {
  return div(cls+' headerRow',...names.map(name=>node('span','',name)));
}
function telemetry(rows) {
  const ended=rows.filter(r=>!active(r));
  const estimates=ended.filter(r=>r.estimate!=null);
  const seconds=ended.reduce((sum,r)=>sum+r.seconds,0);
  const amount=estimates.reduce((sum,r)=>sum+r.estimate,0);
  return {
    rows,ended,seconds,
    issues:ended.filter(r=>r.outcome!=='completed').length,
    repeats:rows.length-new Set(rows.map(r=>key(r)+'/'+r.role)).size,
    cost:estimates.length&&Number.isFinite(amount)?price({estimate:amount}):'Unknown',
    coverage:ended.length?estimates.length+' of '+plural(ended.length,'ended run'):'No ended runs'
  };
}
function tokenTotal(rows,field) {
  if(!rows.length) return div('quantity','Pending');
  const reported=rows.filter(r=>r[field]!=null);
  const value=reported.reduce((total,r)=>total+BigInt(r[field]),0n);
  return div('quantity',reported.length?value.toLocaleString():'Unknown',small(reported.length+' of '+rows.length+' reported'));
}
// The daily rollup survives ledger rotation, so never add it to live totals.
// specs/004-factory-console.md:70
function dailyHistory({days,skipped,unavailable,retention}) {
  const panel=div('ranking daily');
  if(unavailable) {
    panel.append(node('h3','','Daily history unavailable'),
      small('Check permissions and file integrity in .factory/. The recorder retries every 30 seconds. You can still inspect the current ledger.'));
    return panel;
  }
  panel.append(node('h3','',retention===1?'Today (UTC)':'Last '+retention+' days'),
    small('Ended runs by UTC start date. Only recorded days appear. History updates every 30 seconds.'));
  if(skipped) panel.append(small('Skipped '+plural(skipped,'run')+' with missing, invalid or future dates.'));
  if(!days.length) {
    panel.append(node('p','intro','No eligible runs yet. Active runs appear once they end.'));
    return panel;
  }
  const peak=Math.max(...days.map(d=>d.seconds));
  panel.append(headers('dayLine','Date (UTC)','Runs','Unsuccessful','Agent time','Input tokens','Output tokens','Known cost'));
  for(const d of days) {
    const bar=node('progress','');
    bar.max=peak||1;
    bar.value=d.seconds;
    bar.setAttribute('aria-hidden','true');
    const field=(label,...values)=>div('metric',small(label),...values);
    const coverage=n=>div('coverage',(n??0)+' of '+d.runs+' reported');
    panel.append(div('dayLine',node('strong','identity',d.day),

      field('Runs',d.runs),field('Unsuccessful',d.unsuccessful),
      field('Agent time',duration(d.seconds),bar),
      field('Input tokens',tokens(d,'inputTokens'),coverage(d.inputKnown)),
      field('Output tokens',tokens(d,'outputTokens'),coverage(d.outputKnown)),
      field('Known cost',d.estimate==null?'Unknown':price(d),coverage(d.known))));

  }
  panel.append(small('Bars compare elapsed agent time with the busiest recorded day. Parallel runs overlap. Tokens and cost include only reported values.'));
  return panel;
}
function usage() {
  const rows=snapshot.runs;
  const view=node('section','usage',node('h2','','Agent usage'));
  if(snapshot.history) {
    view.append(div('tabs periods',
      button('current','Current ledger',()=>{showDaily=false;render()},'tab',!showDaily),
      button('daily','Daily history',()=>{showDaily=true;render()},'tab',showDaily)));
    if(showDaily){
      view.append(dailyHistory(snapshot.history));
      return view;
    }
  } else {
    view.append(node('p','intro','Daily history is off for this session. Showing the current ledger only.'));
  }
  if(!rows.length) {
    view.append(div('empty',node('h3','',snapshot.unavailable.includes('budget')?'Budget history unavailable':'No agent runs recorded'),
      small('Usage comes from managed agent invocations. Manual checks appear on the board and do not add agent time.')));
    return view;
  }
  const all=telemetry(rows);
  const totalTime=all.ended.length?duration(all.seconds):'No ended runs';
  view.append(node('p','intro','All runs in the current ledger. Board filters do not apply.'),
    div('totals',row('Agent runs',rows.length+' · '+(rows.length-all.ended.length)+' active at last write'),
      row('Unsuccessful runs',all.issues+' of '+all.ended.length+' ended'),
      row('Same-role repeats',String(all.repeats)),
      row('Known cost',all.cost),small(all.ended.length?'Estimates available for '+all.coverage+'. Actual billing can differ.':'No runs have ended. Usage is unavailable.')));
  const split=div('split');
  const time=div('analysis',node('h3','','Where agent time went'),small(all.ended.length?totalTime+' across ended runs':totalTime));
  const counts=div('analysis',node('h3','','Reported tokens'),small('Input and output counts from ended runs'));
  counts.append(headers('tokenLine','Harness','Input','Output'));
  for(const [id,label] of Object.entries(labels)){
    const s=telemetry(rows.filter(r=>r.harness===id));
    if(!s.rows.length) continue;
    const bar=node('progress','');
    bar.max=1;
    bar.value=all.seconds>0 && Number.isFinite(all.seconds)?s.seconds/all.seconds:0;
    bar.setAttribute('aria-label',label+' share of recorded agent time');
    time.append(div('timeBar',div('between',node('strong','',label),s.ended.length?duration(s.seconds):'No ended runs'),bar,
      small(plural(s.rows.length,'run')+(s.ended.length?' · '+s.issues+' unsuccessful · '+s.cost+' ('+s.coverage+')':' · Awaiting results'))));
    counts.append(div('tokenLine',node('strong','',label),tokenTotal(s.ended,'inputTokens'),tokenTotal(s.ended,'outputTokens')));
  }
  time.append(small('Parallel runs overlap. This sum excludes manual checks and loop time.'));
  counts.append(small('Harnesses account for cached and reasoning tokens differently. Missing counts are unknown.'));
  split.append(time,counts);
  view.append(split);
  const ranking=div('ranking');
  const list=div('rankRows');
  const select=node('select','');
  select.setAttribute('aria-label','Sort tasks by');
  select.dataset.key='order';
  for(const [field,label] of Object.entries({seconds:'Most agent time',issues:'Most unsuccessful runs',repeats:'Most same-role repeats'})) select.add(new Option(label,field));
  select.value=order;
  function draw(){
    const ordered=tasks.filter(t=>t.runs.length).map(t=>({t,...telemetry(t.runs)}));
    ordered.sort((a,b)=>b[order]-a[order] || b.seconds-a.seconds);
    list.replaceChildren(headers('rankLine','Task / session','Runs','Unsuccessful','Repeats','Agent time','Known cost',''));
    for(const s of ordered) {
      const t=s.t;
      const metric=(name,value)=>div('metric',small(name),value);
      const line=div('rankLine',div('identity',node('strong','',t.task),small(t.session)),
        metric('Runs',s.rows.length),metric('Unsuccessful',s.issues),metric('Repeats',s.repeats),
        metric('Agent time',s.ended.length?duration(s.seconds):'Unknown'),
        metric('Known cost',div('quantity',s.cost,small(s.coverage))),icon('arrow'));
      list.append(button('rank-'+t.id,line,()=>{query='';choose(t,'Attempts')},'rank'));
    }
  }
  select.onchange=()=>{order=select.value;draw()};
  draw();
  ranking.append(div('between',node('h3','','Tasks to inspect'),select),
    small('Select a task to see its attempts. Repeats count additional runs of the same role within one task and session. A repeat can be intentional.'),list);
  view.append(ranking);
  return view;
}

function render() {
  const focus=document.activeElement;
  const key=focus?.dataset.key;
  const app=byId('app');
  app.replaceChildren();
  for(const name of ['work','usage']) byId(name).setAttribute('aria-pressed',String(view===name));
  if(view==='usage') app.append(usage());
  else if(!tasks.length){
    const plan='./factory loop plan --harness codex --session local --task first-check';
    if(snapshot.unavailable.length) app.append(div('empty',node('h2','','History unavailable'),small('Check the source listed above and refresh.')));
    else app.append(div('empty',icon('terminal'),node('h2','','No managed tasks yet'),
      node('p','','In another terminal in this checkout, preview the configured check. This step runs no checks and starts no agent.'),
      div('command',code(plan),copyButton(plan)),
      small('If you trust the configured command, run it once in manual mode. The task will appear here automatically.'),
      code('./factory loop run --mode manual --harness codex --session local --task first-check')));
  } else {
    if(!selected) selected=tasks[0].id;
    const t=tasks.find(x=>x.id===selected);
    const panel=t?decision(t):div('decision',node('h2','','Selected task unavailable'),
    small(selected+' is absent from this snapshot. Choose a task or wait for the next update.'));
    app.append(board(panel));
  }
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
    if(response.status===503){
      byId('sync').textContent='Busy · retrying';
      warning.hidden=false;
      warning.textContent='Snapshot busy or timed out. Retrying automatically.'+(lastRead?' Showing data from '+lastRead+'.':'');
      return;
    }
    if(!response.ok) throw Error();
    const text=await response.text();
    if(text!==lastResponse){
      snapshot=JSON.parse(text);
      tasks=classify(snapshot);
      render();
      lastResponse=text;
    }
    const alerts=[];
    if(snapshot.unavailable.length) alerts.push('Incomplete history · Unavailable: '+snapshot.unavailable.join(', ')+'. Only readable records are shown. Check permissions and file integrity before retrying work.');
    if(snapshot.history?.unavailable) alerts.push('Daily history unavailable. Retrying in the background.');
    warning.hidden=!alerts.length;
    warning.textContent=alerts.join(' ');
    byId('mode').textContent=snapshot.history?'Local history enabled':'Read only';
    lastRead=new Date().toLocaleTimeString();
    byId('sync').textContent='Read at '+lastRead;
  }catch{
    byId('sync').textContent='Disconnected';
    warning.hidden=false;
    warning.textContent=lastRead?'Stale view · Last read at '+lastRead+'. Check the terminal and refresh.':'Cannot read local history. Check the terminal and refresh.';
  }finally{
    control.disabled=false;
  }
}
for (const name of ['work','usage']) {
  byId(name).prepend(icon(name));
  byId(name).onclick=()=>{if(!snapshot) return;view=name;render();window.scrollTo(0,0)};
}
byId('refresh').append(icon('refresh'));
byId('refresh').onclick=refresh;
document.addEventListener('visibilitychange',()=>{if(!document.hidden) refresh()});
setInterval(()=>{if(!document.hidden) refresh()},5000);
refresh();

const themeButton=byId('theme');
const system=matchMedia('(prefers-color-scheme: dark)');
function theme(dark){
  document.documentElement.dataset.theme=dark?'dark':'light';
  const name=dark?'Light mode':'Dark mode';
  themeButton.replaceChildren(icon(dark?'sun':'moon'),node('span','',name));
  themeButton.title=name;
  themeButton.setAttribute('aria-label','Switch to '+name.toLowerCase());
}
theme(system.matches);
themeButton.onclick=()=>theme(document.documentElement.dataset.theme!=='dark');

/*! Third-party notices for the embedded SQLite backend

github.com/ncruces/go-sqlite3@v0.39.0
MIT License

Copyright (c) 2023 Nuno Cruces

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.


github.com/ncruces/julianday@v1.0.0
MIT License

Copyright (c) 2022 Nuno Cruces

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.


github.com/ncruces/go-sqlite3-wasm/v6@v6.8.35500
MIT No Attribution License

Copyright (c) 2026 Nuno Cruces

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.


golang.org/x/sys, golang.org/x/mod and golang.org/x/tools
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

*/
