import { api, refreshOnce } from "@/lib/api-client";
import { setAuthMarker, setToken } from "@/lib/token";
import type { TokenResponse } from "@/types";

export async function login(email: string, password: string): Promise<TokenResponse> {
  const res = await api<TokenResponse>(
    "/api/auth/login",
    { method: "POST", body: JSON.stringify({ email, password }) },
    { authFree: true },
  );
  adopt(res);
  return res;
}

export async function signup(
  name: string,
  email: string,
  password: string,
  orgName: string,
): Promise<TokenResponse & { org: { id: string } }> {
  const res = await api<TokenResponse & { org: { id: string } }>(
    "/api/auth/signup",
    { method: "POST", body: JSON.stringify({ name, email, password, org_name: orgName }) },
    { authFree: true },
  );
  adopt(res);
  return res;
}

// Session boot: rides the same deduped refresh path the 401-retry uses, so a
// booting tab and an in-flight retry can never double-rotate the token
// (which the backend would correctly treat as theft).
export function refreshSession(): Promise<TokenResponse | null> {
  return refreshOnce();
}

export async function logout(): Promise<void> {
  await api<{ ok: boolean }>("/api/auth/logout", { method: "POST" }, { authFree: true }).catch(
    () => undefined, // clearing local state even if the call fails
  );
}

function adopt(res: TokenResponse): void {
  setToken(res.access_token);
  setAuthMarker();
}
