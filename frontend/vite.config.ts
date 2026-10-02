import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// Dev proxy forwards /api to the Query API so the dashboard works
// before CORS middleware lands on the backend.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  preview: {
    port: 3000,
  },
});
