// Build-time settings (vite.config.ts refuses to build without them).
export const API_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '');
export const WEB_ORIGIN = (import.meta.env.VITE_WEB_ORIGIN ?? '').replace(/\/$/, '');
export const LOGTO_ENDPOINT = import.meta.env.VITE_LOGTO_ENDPOINT;
export const LOGTO_APP_ID = import.meta.env.VITE_LOGTO_APP_ID;
export const LOGTO_API_RESOURCE = import.meta.env.VITE_LOGTO_API_RESOURCE;
// Must match the Logto native app's redirect URI (user-svc bootstrap) and
// the deep-link scheme in src-tauri/tauri.conf.json.
export const REDIRECT_URI = 'id.golan.app://callback';
