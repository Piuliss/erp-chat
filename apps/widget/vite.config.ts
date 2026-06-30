import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  build: {
    outDir: 'dist',
    rollupOptions: {
      input: { main: 'index.html', loader: '../../packages/widget-loader/src/loader.ts' },
    },
  },
  server: { port: 3002 },
})
