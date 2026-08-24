import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      // 将 /api 请求代理到 Go 后端
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      // 将 /uploads 静态文件请求代理到 Go 后端（后端用 gin.Static 提供服务）
      '/uploads': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
