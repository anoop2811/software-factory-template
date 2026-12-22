// Restore only an explicit choice before first paint. Decision 217, docs/DECISION_LOG.md:9995.
(function () {
  if (!window.CSS || !CSS.supports('color', 'light-dark(black, white)')) return;
  var root = document.documentElement;
  var key = 'saf-theme';
  try {
    var saved = localStorage.getItem(key);
    if (saved === 'light' || saved === 'dark') root.dataset.theme = saved;
  } catch (error) { /* Storage can be blocked. */ }

  document.addEventListener('DOMContentLoaded', function () {
    var picker = document.getElementById('theme');
    if (!picker) return;
    picker.value = root.dataset.theme || 'system';
    picker.parentElement.hidden = false;
    picker.addEventListener('change', function () {
      if (picker.value === 'system') delete root.dataset.theme;
      else root.dataset.theme = picker.value;
      try {
        if (picker.value === 'system') localStorage.removeItem(key);
        else localStorage.setItem(key, picker.value);
      } catch (error) { /* Keep the choice for this page. */ }
    });
  });
})();
