// npm run dev:mock: the web app on fixtures, no backend, no Logto. Open /dev.
import { spawn } from 'node:child_process';
const args = process.argv.slice(2);
spawn('npx', ['vite', 'dev', ...args], { stdio: 'inherit', shell: true, env: { ...process.env, DEV_MOCK: '1', APP_ENV: 'development' } })
	.on('exit', (c) => process.exit(c ?? 0));
