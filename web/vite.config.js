import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

const proxy = {
  '/auth': {
    target: 'http://localhost:8080',
    changeOrigin: true,
  },
  '/documents': {
    target: 'http://localhost:8080',
    changeOrigin: true,
  },
};

export default defineConfig({
  plugins: [react()],
  server: {
    host: true,
    port: 5173,
    proxy,
  },
  preview: {
    proxy,
  },
});
