import { mount } from 'svelte';
import App from './App.svelte';
import './app.css';
import './theme-preview.css';
import './on-air.css';

const root = document.documentElement;
const picker = document.querySelector('#preview-theme');
const placement = document.querySelector('#accent-placement');
let preferredPlacement = placement.value;

function applyPreferences() {
  const comparingSelection = picker.value.startsWith('on-air-acid-');
  placement.value = comparingSelection ? 'sections' : preferredPlacement;
  placement.disabled = comparingSelection;
  root.dataset.previewTheme = picker.value;
  root.dataset.accentPlacement = placement.value;
  placement.parentElement.hidden = !picker.value.startsWith('on-air-');
  const rail = getComputedStyle(root).getPropertyValue('--rail').trim();
  document.querySelector('meta[name="theme-color"]').content = rail;
}

for (const [select, key] of [[picker, 'willem:preview-theme'], [placement, 'willem:accent-placement']]) {
  try { select.value = sessionStorage.getItem(key) ?? select.value; } catch { /* Storage is optional. */ }
  if (select.selectedIndex < 0) select.selectedIndex = 0;
  if (select === placement) preferredPlacement = select.value;

  select.addEventListener('change', () => {
    if (select === placement) preferredPlacement = placement.value;
    applyPreferences();
    try { sessionStorage.setItem(key, select.value); } catch { /* Keep the choice for this page. */ }
  });
}

applyPreferences();

mount(App, {
  target: document.getElementById('app'),
  props: { storageKind: 'sessionStorage', home: '/theme-preview.html' }
});
