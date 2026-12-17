import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		sveltekit({
			adapter: adapter(),
			csp: {
				mode: 'auto',
				directives: {
					'default-src': ['self'],
					'script-src': ['self'],
					// Event images come from imgproxy; uploads go straight to S3.
					'img-src': ['self', 'data:', 'https:', 'http://localhost:8088'],
					'connect-src': ['self', 'https:', 'http://localhost:8333'],
					'frame-ancestors': ['none'],
					'base-uri': ['self'],
					'form-action': ['self', 'https:', 'http://localhost:3001']
				}
			}
		})
	]
});
