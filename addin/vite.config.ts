import basicSsl from '@vitejs/plugin-basic-ssl';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';

// `pnpm build` writes the task pane into the web app's static folder, so it is served at /addin/taskpane.html
// by the dev server, by CloudFront (same origin as the API) and by the sideloaded manifest.
export default defineConfig(({ command }) => ({
  base: '/addin/',
  plugins: [svelte(), ...(command === 'serve' ? [basicSsl()] : [])],
  build: { outDir: '../web/static/addin', emptyOutDir: true, rollupOptions: { input: 'taskpane.html' } },
  server: { proxy: { '/api': 'http://localhost:8080' } }
}));
