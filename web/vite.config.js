import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: { proxy: { '/api': process.env.API_URL ?? 'http://localhost:8000' } }, // API_URL=http://localhost:8080 proxies through the compose web container
  test: { environment: 'jsdom' },
})
