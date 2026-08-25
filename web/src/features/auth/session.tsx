"use client";

// Session context: boots by silently refreshing against the httpOnly cookie,
// exposes the user, and reacts when the API layer declares the session dead
// (refresh failed / token-reuse revocation) by flipping to unauthenticated.
import { useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";

import { registerSessionLostHandler } from "@/lib/api-client";
import { clearAuthMarker, setToken } from "@/lib/token";
import type { User } from "@/types";

import * as authApi from "./api";

export type SessionStatus = "loading" | "authenticated" | "unauthenticated";

interface SessionValue {
  status: SessionStatus;
  user: User | null;
  signIn: (user: User) => void; // after login/signup, no refresh needed
  signOut: () => Promise<void>;
}

const SessionContext = createContext<SessionValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  // Start optimistic: middleware already redirected marker-less visitors, so
  // most boots will succeed — "loading" only until the refresh resolves.
  const [status, setStatus] = useState<SessionStatus>("loading");
  const [user, setUser] = useState<User | null>(null);
  const router = useRouter();

  useEffect(() => {
    let alive = true;
    authApi.refreshSession().then((res) => {
      if (!alive) return;
      if (res) {
        setUser(res.user);
        setStatus("authenticated");
      } else {
        setStatus("unauthenticated");
      }
    });
    return () => {
      alive = false;
    };
  }, []);

  const sessionLost = useCallback(() => {
    setUser(null);
    setStatus("unauthenticated");
  }, []);

  useEffect(() => {
    registerSessionLostHandler(sessionLost);
    return () => registerSessionLostHandler(() => undefined);
  }, [sessionLost]);

  const signIn = useCallback((u: User) => {
    setUser(u);
    setStatus("authenticated");
  }, []);

  const signOut = useCallback(async () => {
    await authApi.logout();
    setToken(null);
    clearAuthMarker();
    setUser(null);
    setStatus("unauthenticated");
    router.replace("/login");
  }, [router]);

  const value = useMemo(
    () => ({ status, user, signIn, signOut }),
    [status, user, signIn, signOut],
  );

  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

export function useSession(): SessionValue {
  const ctx = useContext(SessionContext);
  if (!ctx) throw new Error("useSession must be used within AuthProvider");
  return ctx;
}
