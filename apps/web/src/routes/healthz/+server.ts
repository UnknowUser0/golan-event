// Liveness for the container healthcheck. No upstream calls: a slow API must
// not get the web pod restarted.
export const GET = () => new Response('ok');
