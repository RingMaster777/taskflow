// Access-token storage. The token lives ONLY in memory — never localStorage
// (XSS exfiltration) or a cookie the server can't control. On reload the
// httpOnly refresh cookie rebuilds the session (see api-client tryRefresh).
let accessToken: string | null = null;

export function getToken(): string | null {
  return accessToken;
}

export function setToken(token: string | null): void {
  accessToken = token;
}

// tf_auth is a non-sensitive marker cookie for middleware.ts: it lets the
// edge redirect unauthenticated visitors away from /orgs/* before React
// loads. It carries no credential value.
const MARKER = "tf_auth";

export function setAuthMarker(): void {
  document.cookie = `${MARKER}=1; path=/; max-age=2592000; samesite=lax`;
}

export function clearAuthMarker(): void {
  document.cookie = `${MARKER}=; path=/; max-age=0; samesite=lax`;
}
