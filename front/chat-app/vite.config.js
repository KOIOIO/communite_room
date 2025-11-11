import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Allow natapp tunnel domain to access the dev server
export default defineConfig({
  plugins: [vue()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    // Allow specific host and the whole natappfree.cc subdomains
    allowedHosts: ['mca2645d.natappfree.cc', '.natappfree.cc'],
    // Proxy websocket and API to backend server
    proxy: {
      '/ws': {
        target: 'http://127.0.0.1:8080',
        ws: true,
        changeOrigin: true,
      },
    },
  },
})
