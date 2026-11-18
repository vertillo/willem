import { writeFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig(({ mode }) => {
  const productionApp = mode === 'willem-app';
  const appOutput = resolve(import.meta.dirname, '../internal/web/dist');
  return {
    plugins: [
      svelte(),
      ...(productionApp ? [{
        name: 'willem-embed-placeholder',
        writeBundle() {
          writeFileSync(resolve(appOutput, '.gitkeep'), '');
        },
      }] : []),
    ],
    build: {
      ...(productionApp ? { outDir: appOutput, emptyOutDir: true } : {}),
      rolldownOptions: {
        input: (productionApp ? ['app.html'] : ['index.html', 'theme-preview.html'])
          .map(file => resolve(import.meta.dirname, file)),
      },
    },
    server: { host: '127.0.0.1', port: 1846, strictPort: true },
    preview: { host: '127.0.0.1', port: 1846, strictPort: true },
  };
});
