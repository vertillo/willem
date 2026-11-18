import { mount } from 'svelte';
import App from './App.svelte';
import './app.css';
import './theme-preview.css';

const root = document.documentElement;
const picker = document.querySelector('#preview-theme');
const preferenceKey = 'willem:preview-theme';

function applyTheme() {
  root.dataset.previewTheme = picker.value;
  const rail = getComputedStyle(root).getPropertyValue('--rail').trim();
  document.querySelector('meta[name="theme-color"]').content = rail;
}

try {
  picker.value = sessionStorage.getItem(preferenceKey) ?? '';
} catch { /* The selector works with storage disabled. */ }
if (picker.selectedIndex < 0) picker.selectedIndex = 0;
applyTheme();

picker.addEventListener('change', () => {
  applyTheme();
  try { sessionStorage.setItem(preferenceKey, picker.value); } catch { /* Keep the theme for this page. */ }
});

mount(App, {
  target: document.getElementById('app'),
  props: { storageKind: 'sessionStorage', home: '/theme-preview.html' }
});
