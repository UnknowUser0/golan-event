import { isPermissionGranted, registerForPushNotifications, requestPermission } from '@choochmeque/tauri-plugin-notifications-api';
import { platform } from '@tauri-apps/plugin-os';
import { api } from './api.ts';
import { load, save } from './store.ts';

type Registered = { platform: 'PUSH_PLATFORM_ANDROID' | 'PUSH_PLATFORM_IOS'; token: string };
const KEY = 'push:device';

/** Notification permission, asking once if it hasn't been answered. */
export async function allowed(): Promise<boolean> {
	return (await isPermissionGranted()) || (await requestPermission()) === 'granted';
}

/**
 * Tells notification-svc where to push for the signed-in user. Runs after
 * every sign-in and app start: tokens rotate, and re-registering is
 * idempotent. Push is a nicety, so failures are logged, not shown.
 */
export async function register() {
	const os = platform();
	if (os !== 'android' && os !== 'ios') return;
	try {
		if (!(await allowed())) return;
		const token = await registerForPushNotifications();
		const r: Registered = { platform: os === 'ios' ? 'PUSH_PLATFORM_IOS' : 'PUSH_PLATFORM_ANDROID', token };
		await api('/api/v1/me/push-devices', { method: 'POST', body: r });
		save(KEY, r);
	} catch (e) {
		console.warn('push registration failed', e);
	}
}

/** Before sign-out, so the next person on this phone gets none of the previous owner's pushes. */
export async function unregister() {
	const r = load<Registered | null>(KEY, null);
	if (!r) return;
	try {
		await api('/api/v1/me/push-devices/remove', { method: 'POST', body: r });
	} catch (e) {
		console.warn('push unregister failed', e);
	}
	localStorage.removeItem(KEY);
}
