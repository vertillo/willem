import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { resolve } from 'node:path';

export default defineConfig({
  plugins: [svelte()],
  build: {
    rolldownOptions: {
      input: ['index.html', 'theme-preview.html'].map(file => resolve(import.meta.dirname, file))
    }
  },
  server: { host: '127.0.0.1', port: 1846, strictPort: true },
  preview: { host: '127.0.0.1', port: 1846, strictPort: true }
});
