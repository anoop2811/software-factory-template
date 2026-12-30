'use strict';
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
