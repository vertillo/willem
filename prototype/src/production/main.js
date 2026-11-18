import { mount } from 'svelte';
import App from './App.svelte';
import '../app.css';
import '../theme-preview.css';
import '../on-air.css';

mount(App, { target: document.getElementById('app') });
