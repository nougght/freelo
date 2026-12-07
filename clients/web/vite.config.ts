import path from 'node:path';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ mode }) => ({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { '@': path.resolve(import.meta.dirname, './src') },
  },
  css: {
    modules: { localsConvention: 'camelCaseOnly' },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: loadEnv(mode, import.meta.dirname, 'API_PROXY_TARGET').API_PROXY_TARGET
          || 'https://freelo.nought.ru',
        changeOrigin: true,
      },
    },
  },
}));
