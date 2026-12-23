// Enhance the static guide in place. Decision 219, docs/DECISION_LOG.md:10026.
const reading = document.getElementById('reading');
const journey = document.getElementById('journey');
const topics = document.getElementById('topics');
const browse = document.getElementById('browse');
const query = document.getElementById('query');
const results = document.getElementById('results');
// Keep short command names such as "ui" distinct from words such as "guide".
const tokens = text => text.toLowerCase().match(/[a-z0-9]+/g) || [];
const pages = Array.from(document.querySelectorAll('article'), article => ({
  article,
  title: article.querySelector('h1')?.textContent.trim() || article.id,
  summary: article.querySelector('p')?.textContent.trim() || '',
  terms: tokens(article.dataset.terms || ''),
  words: tokens(article.textContent),
}));

function closeTopics() {
  browse.setAttribute('aria-expanded', 'false');
}

function openGuide(moveFocus) {
  const selected = pages.find(page => '#' + page.article.id === location.hash) || pages[0];
  if (location.hash && !document.getElementById(location.hash.slice(1))) {
    history.replaceState(history.state, '', '#' + selected.article.id);
  }
  query.value = '';
  results.hidden = true;
  for (const {article} of pages) article.hidden = article !== selected.article;
  journey.hidden = !journey.querySelector('a[href="#' + selected.article.id + '"]');
  for (const link of document.querySelectorAll('#topics a, #journey a')) {
    if (link.hash === '#' + selected.article.id) link.setAttribute('aria-current', 'page');
    else link.removeAttribute('aria-current');
  }
  closeTopics();
  document.title = selected.title + ' · Software AI Factory Docs';
  if (moveFocus) {
    const heading = selected.article.querySelector('h1') || selected.article;
    heading.tabIndex = -1;
    heading.focus({preventScroll: true});
    window.scrollTo(0, 0);
  }
}

browse.hidden = false;
browse.addEventListener('click', () => {
  browse.setAttribute('aria-expanded', String(browse.getAttribute('aria-expanded') !== 'true'));
});
window.addEventListener('popstate', event => {
  openGuide(false);
  // Let the browser finish its own focus and scroll pass first.
  const destination = location.href;
  const entry = event.state;
  if (!Number.isFinite(entry?.guideY)) return;
  requestAnimationFrame(() => {
    if (location.href !== destination || history.state?.guideY !== entry.guideY) return;
    const focused = document.activeElement;
    if (!focused || focused === document.body || focused.closest('[hidden]')) {
      reading.focus({preventScroll: true});
    }
    window.scrollTo(0, entry.guideY);
  });
});
document.addEventListener('click', event => {
  if (!(event.target instanceof Element) || event.defaultPrevented || event.button !== 0 || event.ctrlKey ||
      event.metaKey || event.shiftKey || event.altKey) return;
  const link = event.target.closest('a[href^="#"]');
  // Skipping navigation moves focus within the topic. Keep its history entry.
  if (link?.hash === '#reading') {
    event.preventDefault();
    closeTopics();
    reading.focus({preventScroll: true});
    reading.scrollIntoView({block: 'start'});
    return;
  }
  if (!link || !pages.some(page => '#' + page.article.id === link.hash)) return;
  if (link.hash !== location.hash) {
    history.replaceState({guideY: window.scrollY}, '');
    // Native fragment entries survive Back followed by reload in WebKit.
    location.hash = link.hash;
    history.replaceState({guideY: 0}, '');
  }
  event.preventDefault();
  openGuide(true);
});
openGuide(false);

query.parentElement.hidden = false;
query.addEventListener('input', () => {
  const value = query.value.toLowerCase().trim();
  if (!value) return openGuide(false);
  closeTopics();
  journey.hidden = true;
  const words = tokens(value);
  const matches = [];
  for (const page of pages) {
    page.article.hidden = true;
    let score = 0;
    for (const word of words) {
      if (page.terms.includes(word)) score += 5;
      else if (page.words.includes(word)) score += 2;
      else if (word.length >= 3 && page.words.some(token => token.startsWith(word))) score++;
      else { score = 0; break; }
    }
    if (score) matches.push({page, score});
  }
  const rows = results.querySelector('.rows');
  rows.replaceChildren();
  matches.sort((a, b) => b.score - a.score);
  for (const {page: {article, title, summary}} of matches) {
    const link = document.createElement('a');
    link.href = '#' + article.id;
    const label = document.createElement('strong');
    label.textContent = title;
    const wrap = document.createElement('span');
    wrap.append(label, summary);
    link.append(wrap);
    rows.append(link);
  }
  const count = rows.childElementCount;
  results.hidden = false;
  results.querySelector('p').textContent = count
    ? count + (count === 1 ? ' matching guide' : ' matching guides')
    : 'No guides match. Try “doctor”, “budget” or “upgrade”.';
});
document.addEventListener('keydown', event => {
  if (!(event.target instanceof Element) || event.ctrlKey || event.metaKey ||
      event.altKey || event.isComposing) return;
  if (event.key === '/' && !event.target.isContentEditable &&
      !event.target.closest('input, textarea, select, button')) {
    event.preventDefault();
    query.focus();
    query.select();
  } else if (event.key === 'Escape' && !results.hidden) {
    event.preventDefault();
    openGuide(false);
    query.focus();
  } else if (event.target === query && !results.hidden &&
             (event.key === 'Enter' || event.key === 'ArrowDown')) {
    const first = results.querySelector('a');
    if (first) {
      event.preventDefault();
      if (event.key === 'Enter') first.click();
      else first.focus();
    }
  }
});

if (navigator.clipboard?.writeText) {
  for (const code of document.querySelectorAll('pre code')) {
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = 'Copy';
    button.setAttribute('aria-live', 'polite');
    let timer;
    button.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(code.textContent);
        button.textContent = 'Copied';
      } catch {
        const range = document.createRange();
        range.selectNodeContents(code);
        const selection = window.getSelection();
        selection.removeAllRanges();
        selection.addRange(range);
        button.textContent = 'Copy manually';
      }
      clearTimeout(timer);
      timer = setTimeout(() => { button.textContent = 'Copy'; }, 2400);
    });
    code.after(button);
  }
}
