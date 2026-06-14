import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// The local Go server from cmd/devserver. On Vercel, /api is served directly.
const apiPort = process.env.API_PORT ?? '8080';

export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: { '/api': `http://127.0.0.1:${apiPort}` },
  },
});
