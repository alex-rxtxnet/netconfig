import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import path from 'node:path'

export default defineConfig({
  plugins: [react()],
  test: { environment: 'jsdom', setupFiles: './src/test-setup.ts' },
  resolve: { alias: { '@': path.resolve(__dirname, './src') } },
  server: {
    host: '0.0.0.0',
    proxy: {
      '/api': { target: process.env.VITE_API_TARGET || 'http://127.0.0.1:8080', changeOrigin: true },
      '/healthz': { target: process.env.VITE_API_TARGET || 'http://127.0.0.1:8080', changeOrigin: true },
    },
  },
})
