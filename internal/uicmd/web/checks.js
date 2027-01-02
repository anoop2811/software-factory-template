// A selection belongs to the recorded window, never to a moving list index.
// specs/008-verification-evidence.md:39
export function observation(task, index) {
  if (!task?.loop?.checks?.[index]) return null;
  const {started, harness, mode, checkPosition, checks} = task.loop;
  return {id: task.id, index, check: checks[index], window: JSON.stringify([started, harness, mode, checkPosition, checks])};
}

export function stillPresent(choice, tasks) {
  const task = tasks.find(t => t.id === choice.id);
  return observation(task, choice.index)?.window === choice.window;
}

export function comparison(a, b) {
  const compare = (field, label) => {
    if (!a[field] || !b[field]) return label + ' unknown';
    return (a[field] === b[field] ? 'same ' : 'different ') + label;
  };
  const summary = compare('head', 'commit') + ' · ' + compare('source', 'source');
  return summary[0].toUpperCase() + summary.slice(1);
}

const clues = {
  __proto__: null,
  test_failure:'Test failure reported. Compare the failing assertion with the requirement before editing code.',
  build_failure:'Build error reported. Check compiler output and dependency versions.',
  deadline:'Deadline reached. Check for blocked work before raising the timeout.',
  command_missing:'Command missing. Check that the tool is installed and on PATH.',
  permission_denied:'Access denied. Check the permissions on the required files and tools.',
  interrupted:'Check interrupted. Confirm the process stopped before retrying.',
  launch_error:'The check could not start. Inspect the configured command and its prerequisites.',
  output_limit:'Output limit reached. Inspect the local logs for unusually verbose steps.',
  completed:'The configured command passed. Confirm the assertions cover the requirement.',
  unknown:'Incomplete or conflicting record. Check local loop status before relying on this result.'
};
export function clue(check) {
  return clues[check.diagnostic] || clues[check.outcome] || 'No cause recorded. Inspect the configured check and its local output.';
}

// Either side can change independently during a background read.
export function refreshSelection(kept, inspected, tasks) {
  if ([kept, inspected].some(choice => choice && !stillPresent(choice, tasks))) {
    return {kept:null, inspected:null, notify:!!kept};
  }
  return {kept, inspected, notify:false};
}

export function checkGap(loop) {
  if (!loop) return '';
  const latest = loop.checks?.[0]?.outcome;
  if (latest === 'unknown') return 'Check unknown';
  const passed = ['manual_passed','approved'].includes(loop.outcome);
  if ((passed || loop.outcome === 'manual_failed') && !latest) return 'Check missing';
  if ((passed && latest !== 'completed') || (loop.outcome === 'manual_failed' && latest === 'completed')) {
    return 'Conflicting results';
  }
  return '';
}
