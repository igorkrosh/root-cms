import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { fileURLToPath } from 'node:url';
import { defineConfig, lazyPlugins } from 'vite-plus';

// The panel is served through Caddy over https; Vite dev tags and the HMR
// socket use that same origin, so the browser sees no mixed content.
const appURL = new URL(process.env.APP_URL ?? 'https://admin.root-cms.localhost');
const secure = appURL.protocol === 'https:';

export default defineConfig(({ command }) => ({
    base: command === 'build' ? '/vendor/root-cms/' : '/',
    resolve: {
        alias: { '@': fileURLToPath(new URL('./resources/js', import.meta.url)) },
    },
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'theme/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'theme/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    server: {
        host: '0.0.0.0',
        origin: appURL.origin,
        allowedHosts: [appURL.hostname],
        ws: {
            protocol: secure ? 'wss' : 'ws',
            host: appURL.hostname,
            clientPort: Number(appURL.port || (secure ? 443 : 80)),
            path: '/__vite_hmr',
        },
        watch: { ignored: ['**/storage/**'] },
    },
}));
