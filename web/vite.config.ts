import { fileURLToPath, URL } from 'node:url'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const coreUrl = env.POLYGON_CORE_URL || 'http://localhost:8080'
  return {
    plugins: [react()],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
    server: {
      port: 5173,
      proxy: {
        '/api': {
          target: coreUrl,
          changeOrigin: true,
        },
        '/ws': {
          target: coreUrl.replace(/^http/, 'ws'),
          ws: true,
        },
      },
    },
  }
})
