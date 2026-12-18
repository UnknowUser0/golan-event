import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';

// Settings baked into the app at build time. All are public (a native app
// can't keep a secret), but each must be set: a build that silently talks
// to the wrong backend is worse than one that fails here.
const required = ['VITE_API_URL', 'VITE_WEB_ORIGIN', 'VITE_LOGTO_ENDPOINT', 'VITE_LOGTO_APP_ID', 'VITE_LOGTO_API_RESOURCE'];

export default defineConfig(({ mode }) => {
	return {
		plugins: [
			{
				// buildStart, not config time: svelte-kit sync and svelte-check
				// load this file too and need no backend.
				name: 'golan-env-check',
				apply: 'build',
				buildStart() {
					const env = loadEnv(mode, process.cwd(), 'VITE_');
					const missing = required.filter((k) => !env[k]);
					if (missing.length) throw new Error(`apps/mobile: set ${missing.join(', ')} (see apps/mobile/.env.example)`);
				}
			},
			sveltekit({
				// Tauri serves the build as files: one page, routed on the client.
				adapter: adapter({ fallback: 'index.html' })
			})
		],
		// Tauri's dev server conventions (fixed port, host for a phone on LAN).
		clearScreen: false,
		server: { port: 1420, strictPort: true, host: process.env.TAURI_DEV_HOST || false, fs: { allow: ['../..'] } }
	};
});
