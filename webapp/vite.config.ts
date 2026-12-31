import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [react()],
  // 既存の環境変数名(REACT_APP_*)をそのまま使う
  envPrefix: 'REACT_APP_',
  publicDir: false,
  // Go の Web サーバーが webapp/build を配信する
  build: { outDir: 'build' },
  server: { port: 3000, proxy: { '/api': 'http://localhost:8080' } },
});
