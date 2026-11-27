import { readFileSync } from 'node:fs';
import { fileURLToPath, URL } from 'node:url';

import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

const pkg = JSON.parse(readFileSync(new URL('./package.json', import.meta.url), 'utf-8')) as {
  version: string;
};

// Backend Go chạy ở cổng 8080 khi phát triển local.
// Mọi request tới /api sẽ được Vite dev server proxy sang backend,
// nhờ đó FE luôn gọi cùng origin (VITE_API_BASE_URL=/api/v1) giống production (nginx).
const BACKEND_URL = 'http://localhost:8080';

const apiProxy = {
  '/api': {
    target: BACKEND_URL,
    changeOrigin: true,
  },
};

export default defineConfig({
  plugins: [react()],
  define: {
    // Phiên bản FE lấy từ package.json, dùng để hiển thị trên giao diện.
    __APP_VERSION__: JSON.stringify(pkg.version),
  },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    strictPort: true,
    proxy: apiProxy,
  },
  preview: {
    port: 4173,
    strictPort: true,
    proxy: apiProxy,
  },
  build: {
    outDir: 'dist',
    sourcemap: false,
    rollupOptions: {
      output: {
        manualChunks: {
          'react-vendor': ['react', 'react-dom', 'react-router-dom'],
        },
      },
    },
  },
});
