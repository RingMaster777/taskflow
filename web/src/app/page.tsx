"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

import { useSession } from "@/features/auth/session";
import { useOrgs } from "@/features/orgs/hooks";

export default function Home() {
  const { status } = useSession();
  const isAuthed = status === "authenticated";
  const { data: orgs, isLoading } = useOrgs(isAuthed);
  const router = useRouter();

  useEffect(() => {
    if (status === "unauthenticated") router.replace("/login");
  }, [status, router]);

  useEffect(() => {
    if (isAuthed && !isLoading && orgs) {
      router.replace(orgs.length ? `/orgs/${orgs[0].id}` : "/login");
    }
  }, [isAuthed, isLoading, orgs, router]);

  return (
    <div className="flex h-screen items-center justify-center">
      <div className="h-8 w-8 animate-spin rounded-full border-2 border-slate-300 border-t-slate-800" />
    </div>
  );
}
