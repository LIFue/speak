import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    // 产物输出到 Go 模块内的 web/dist，由 //go:embed 内嵌进二进制。
    outDir: '../web/dist',
    emptyOutDir: true, // outDir 在 frontend/ 之外，需显式允许清空
  },
  server: {
    port: 5173,
    // 开发时把 /api 代理到后端，避免跨域。
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
