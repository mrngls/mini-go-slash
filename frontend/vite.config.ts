import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

const backend = 'http://127.0.0.1:8080';

export default defineConfig({
    plugins: [react()],
    server: {
        host: '127.0.0.1',
        proxy: {
            '/api/links': backend,
            '^/[A-Za-z0-9_-]+(?:\\?.*)?$': backend,
        },
    },
    build: {
        outDir: '../internal/handler/web/dist',
        emptyOutDir: true,
    },
});
