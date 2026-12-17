/// <reference types="@sveltejs/kit" />
interface ImportMetaEnv {
	readonly VITE_API_URL: string;
	readonly VITE_WEB_ORIGIN: string;
	readonly VITE_LOGTO_ENDPOINT: string;
	readonly VITE_LOGTO_APP_ID: string;
	readonly VITE_LOGTO_API_RESOURCE: string;
	readonly VITE_SENTRY_DSN?: string;
}
