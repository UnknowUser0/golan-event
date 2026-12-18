import type { LayoutServerLoad } from './$types';

// Access is decided in (workspace)/+layout.server.ts from lib/workspaces.ts; the API
// still enforces super admin on every call.
export const load: LayoutServerLoad = async () => ({});
