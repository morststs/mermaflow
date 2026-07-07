import {defineConfig} from 'vite'
import {svelte} from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [tailwindcss(), svelte()],
  build: {
    // Monaco / Mermaid を含むため単一チャンクが巨大になりがち。ベンダーを分割して
    // 1 チャンクあたりのメモリ負荷を下げ、圧縮は無効化する（デスクトップ埋め込み用途
    // なので配布サイズより低メモリでのビルド安定性を優先。メモリの少ない環境での OOM 回避）。
    minify: false,
    sourcemap: false,
    chunkSizeWarningLimit: 8000,
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes('monaco-editor')) return 'monaco'
          if (id.includes('node_modules')) return 'vendor'
        },
      },
    },
  },
})
