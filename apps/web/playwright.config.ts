import { defineConfig, devices } from '@playwright/test';

// Browser end-to-end tests against a running stack (spec §12). Run with
// `make web-e2e`, which uses the official Playwright image so no browser has
// to be installed on the host. *.e2e.ts keeps them out of vitest's glob.
const baseURL = process.env.E2E_WEB_URL;
if (!baseURL) throw new Error('E2E_WEB_URL is required, e.g. http://localhost:3000');

export default defineConfig({
	testDir: 'e2e',
	testMatch: '*.e2e.ts',
	fullyParallel: true,
	retries: 0,
	reporter: [['list']],
	use: { baseURL, trace: 'retain-on-failure' },
	projects: [
		{ name: 'desktop', use: { ...devices['Desktop Chrome'] } },
		// Most buyers arrive on a phone during a war; the flow must fit one.
		{ name: 'mobile', use: { ...devices['Pixel 7'] } }
	]
});
