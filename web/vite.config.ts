import { sveltekit } from '@sveltejs/kit/vite';
import { svelteTesting } from '@testing-library/svelte/vite';
import { defineConfig } from 'vitest/config';

const api = process.env.API_ORIGIN ?? 'http://localhost:8080';

export default defineConfig({
  plugins: [sveltekit(), svelteTesting()],
  server: {
    // '^/t/' (not '/t') so routes such as /templates stay with the SPA
    proxy: { '/api': api, '^/t/': api, '/healthz': api },
    watch: { ignored: ['**/playwright-report/**', '**/test-results/**', '**/storybook-static/**'] }
  },
  preview: { proxy: { '/api': api, '^/t/': api } },
  build: { chunkSizeWarningLimit: 250 },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.ts'],
    setupFiles: ['./vitest.setup.ts']
  }
});
