import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// The build goes to docs/, which GitHub Pages serves. quiz.json also lives there and comes from
// the exporter, so the folder is never emptied. Fixed file names keep old builds from piling up.
export default defineConfig({
    plugins: [svelte()],
    base: './',
    build: {
        outDir: '../docs',
        emptyOutDir: false,
        rollupOptions: {
            output: { entryFileNames: 'app.js', assetFileNames: 'app[extname]' }
        }
    }
});
