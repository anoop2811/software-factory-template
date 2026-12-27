// This local example illustrates a human-directed workflow. It never runs a task.
// Decision 226, docs/DECISION_LOG.md:10217.
(() => {
  const note = document.querySelector('.walk-note');
  if (!note) return;

  const diagram = note.closest('figure');
  const boxes = diagram.querySelectorAll('li');
  const steps = [
    ['rule', 0, 'The promise', 'A $49 order pays for shipping. A $50 order ships free. Keep both examples as tests.'],
    ['edit', 1, 'First attempt', 'The code uses “greater than $50”. That leaves out an order of exactly $50.'],
    ['failed', 2, 'Check failed', 'The $49 test passes, but the $50 customer still pays. Send the code back for a fix.'],
    ['retry', 1, 'Try again', 'Change “greater than” to “greater than or equal to”. Leave both tests alone.'],
    ['passed', 2, 'Checks passed', 'Run both tests again. Shipping costs money at $49 and is free at $50.'],
    ['review', 3, 'Ready for review', 'A person compares the one-line fix with the original rule and both results before deciding whether to merge.'],
  ];
  const reduced = matchMedia('(prefers-reduced-motion: reduce)');
  const controls = document.createElement('div');
  controls.className = 'walk-controls';
  const play = document.createElement('button');
  const next = document.createElement('button');
  play.type = next.type = 'button';
  controls.append(play, next);
  diagram.querySelector('figcaption').after(controls);
  let index = 0;
  let timer;
  let started = false;

  function updateControls() {
    const end = index === steps.length - 1;
    play.textContent = end ? 'Replay' : timer ? 'Pause' : 'Play';
    next.textContent = end ? 'Start over' : 'Next step';
  }

  function showStep() {
    const [stage, box, title, detail] = steps[index];
    diagram.dataset.stage = stage;
    boxes.forEach((node, i) => {
      if (i === box) node.setAttribute('aria-current', 'step');
      else node.removeAttribute('aria-current');
    });
    const heading = document.createElement('strong');
    heading.textContent = (index + 1) + ' of ' + steps.length + ' · ' + title;
    note.replaceChildren(heading, document.createTextNode(detail));
    updateControls();
  }

  function pause() {
    clearInterval(timer);
    timer = undefined;
    updateControls();
  }

  function advance() {
    index = (index + 1) % steps.length;
    if (index === steps.length - 1) pause();
    showStep();
  }

  function start() {
    started = true;
    if (index === steps.length - 1) index = 0;
    note.setAttribute('aria-live', 'off');
    timer = setInterval(advance, 5200);
    showStep();
  }

  play.addEventListener('click', () => timer ? pause() : start());
  next.addEventListener('click', () => {
    started = true;
    pause();
    note.setAttribute('aria-live', 'polite');
    advance();
  });
  reduced.addEventListener('change', pause);
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) pause();
  });
  showStep();
  if ('IntersectionObserver' in window) {
    new IntersectionObserver(([entry]) => {
      if (!entry.isIntersecting) pause();
      else if (!started && entry.intersectionRatio >= .55 && !reduced.matches && !document.hidden) start();
    }, {threshold: [0, .55]}).observe(diagram);
  }
})();
