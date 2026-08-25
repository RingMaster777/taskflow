// Core API client. Every request goes same-origin to /api/* (Next rewrites
// proxy to the Go service), carries the in-memory access token, and on a 401
// attempts exactly one silent refresh via the httpOnly cookie before
// retrying.
//
// All refreshes funnel through refreshOnce(): the backend rotates the token
// on every use and treats reuse of a rotated token as theft (revoking every
// session), so two concurrent refresh calls MUST share one request.
import { clearAuthMarker, getToken, setAuthMarker, setToken } from "./token";
import type { TokenResponse } from "@/types";

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

interface CallOptions {
  // auth-free endpoints (login/signup/refresh) never trigger the 401 retry.
  authFree?: boolean;
}

export async function api<T>(path: string, init?: RequestInit, opts: CallOptions = {}): Promise<T> {
  let res = await doFetch(path, init);

  if (res.status === 401 && !opts.authFree) {
    const refreshed = await refreshOnce();
    if (refreshed) {
      res = await doFetch(path, init); // exactly one retry
    }
  }

  if (!res.ok) {
    throw await toApiError(res);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

async function doFetch(path: string, init?: RequestInit): Promise<Response> {
  const headers = new Headers(init?.headers);
  headers.set("Content-Type", "application/json");
  const token = getToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  return fetch(path, { ...init, headers, credentials: "same-origin" });
}

async function toApiError(res: Response): Promise<ApiError> {
  try {
    const body = (await res.json()) as { error?: { code?: string; message?: string } };
    return new ApiError(
      res.status,
      body.error?.code ?? "unknown",
      body.error?.message ?? res.statusText,
    );
  } catch {
    return new ApiError(res.status, "unknown", res.statusText);
  }
}

// --- refresh ---------------------------------------------------------------

let refreshInFlight: Promise<TokenResponse | null> | null = null;
let onSessionLost: (() => void) | null = null;

export function registerSessionLostHandler(fn: () => void): void {
  onSessionLost = fn;
}

export function refreshOnce(): Promise<TokenResponse | null> {
  refreshInFlight ??= (async () => {
    try {
      const res = await fetch("/api/auth/refresh", {
        method: "POST",
        credentials: "same-origin",
      });
      if (!res.ok) return null;
      const body = (await res.json()) as TokenResponse | null;
      if (!body?.access_token) return null;
      setToken(body.access_token);
      setAuthMarker();
      return body;
    } catch {
      return null;
    }
  })();
  // Clear the shared promise on a macrotask so every concurrent caller
  // observes the same result before a new refresh may begin.
  const result = refreshInFlight;
  void result.then(() => setTimeout(() => (refreshInFlight = null), 0));
  void result.catch(() => setTimeout(() => (refreshInFlight = null), 0));
  return result.then((body) => {
    if (!body) {
      setToken(null);
      clearAuthMarker();
      onSessionLost?.();
    }
    return body;
  });
}
