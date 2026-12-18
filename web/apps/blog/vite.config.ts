import { fileURLToPath, URL } from 'node:url'

import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'
import { normalizeApiBaseUrl, normalizeProxyTarget } from '../../config/env.mts'

const appRoot = fileURLToPath(new URL('.', import.meta.url))

export default defineConfig(({ command, mode, isPreview }) => {
  const env = loadEnv(mode, appRoot, ['VITE_', 'DEV_API_'])
  const apiBaseUrl = normalizeApiBaseUrl(env.VITE_API_BASE_URL)
  const proxyTarget = command === 'serve' && !isPreview && apiBaseUrl === '/api'
    ? normalizeProxyTarget(env.DEV_API_PROXY_TARGET)
    : undefined

  return {
    root: appRoot,
    envDir: appRoot,
    plugins: [vue(), vueDevTools()],
    define: {
      'import.meta.env.VITE_API_BASE_URL': JSON.stringify(apiBaseUrl),
    },
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
    server: {
      port: 5175,
      strictPort: true,
      proxy: proxyTarget ? {
        // Preserve /api and exclude unrelated paths such as /apiary.
        '^/api(?:/|\\?|$)': {
          target: proxyTarget,
          changeOrigin: true,
        },
      } : undefined,
    },
  }
})
