import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	// The shared UI package (images included) lives outside the app folder.
	server: { fs: { allow: ['../..'] } },
	plugins: [
		sveltekit({
			adapter: adapter(),
			csp: {
				mode: 'auto',
				directives: {
					'default-src': ['self'],
					// Turnstile (waiting-room human check) loads from Cloudflare.
					'script-src': ['self', 'https://challenges.cloudflare.com'],
					'frame-src': ['https://challenges.cloudflare.com'],
					// Fontsource inlines small woff2 files as data: URIs, and Svelte sets style attributes.
					'font-src': ['self', 'data:'],
					'style-src': ['self', 'unsafe-inline'],
					// Event images come from imgproxy; uploads go straight to S3.
					'img-src': ['self', 'data:', 'blob:', 'https:', 'http://localhost:8088'],
					// wss: live queue progress (Centrifugo); localhost ports are dev only.
					'connect-src': ['self', 'https:', 'wss:', 'http://localhost:8333', 'ws://localhost:8000'],
					'frame-ancestors': ['none'],
					'base-uri': ['self'],
					'form-action': ['self', 'https:', 'http://localhost:3001']
				}
			}
		})
	]
});
