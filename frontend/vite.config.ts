import {defineConfig} from 'vite';
import vue from '@vitejs/plugin-vue';
import {fileURLToPath, URL} from 'node:url';
export default defineConfig({
  plugins: [vue()],
  resolve: {alias: {'@': fileURLToPath(new URL('./src', import.meta.url))}, dedupe: ['vue', 'element-plus', 'codemirror']},
  server: {port: 5173, proxy: {'/api': {target: process.env.CRAWLABLITE_DEV_API || 'http://127.0.0.1:8000', changeOrigin: true, rewrite: path => path.replace(/^\/api/, '')}}},
  build: {sourcemap: process.env.CRAWLABLITE_BUILD_SOURCEMAP !== 'false', chunkSizeWarningLimit: 2000},
});
