"use client";

// Invite acceptance. Requires an authenticated session whose email matches
// the invitation; visitors without one land on /login and come back here.
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { Button } from "@/components/ui/button";
import { FullPageSpinner } from "@/components/shared/states";
import { useSession } from "@/features/auth/session";
import { useAcceptInvite } from "@/features/orgs/hooks";
import { ApiError } from "@/lib/api-client";
import type { Org } from "@/types";

export default function InvitePage() {
  const { token } = useParams<{ token: string }>();
  const { status } = useSession();
  const router = useRouter();
  const accept = useAcceptInvite(token);
  const [joined, setJoined] = useState<Org | null>(null);

  // Not signed in? Remember the invite and go log in first.
  useEffect(() => {
    if (status === "unauthenticated") {
      router.replace(`/login?next=${encodeURIComponent(`/invite/${token}`)}`);
    }
  }, [status, token, router]);

  if (status !== "authenticated") return <FullPageSpinner />;

  if (joined) {
    return (
      <ResultCard title="You're in!">
        <p className="text-sm text-slate-600">
          You have joined <span className="font-semibold text-slate-900">{joined.name}</span>.
        </p>
        <Link href={`/orgs/${joined.id}`}>
          <Button className="w-full">Open {joined.name}</Button>
        </Link>
      </ResultCard>
    );
  }

  return (
    <ResultCard title="You've been invited to join a team">
      {accept.isError && accept.error instanceof ApiError ? (
        <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
          {accept.error.code === "invite_email_mismatch"
            ? `This invite was issued to a different email address. You're signed in as a user it wasn't sent to.`
            : accept.error.message}
        </p>
      ) : (
        <p className="text-sm text-slate-600">
          Accepting will add you to the organization so you can start working tasks.
        </p>
      )}
      <Button
        className="w-full"
        disabled={accept.isPending || accept.isError !== null}
        onClick={() =>
          accept.mutate(undefined, {
            onSuccess: (res) => setJoined(res.org),
          })
        }
      >
        {accept.isPending ? "Accepting…" : "Accept invitation"}
      </Button>
    </ResultCard>
  );
}

function ResultCard({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-slate-100 px-4">
      <div className="w-full max-w-sm space-y-4 rounded-2xl border border-slate-200 bg-white p-6 text-center shadow-sm">
        <span className="inline-flex h-11 w-11 items-center justify-center rounded-xl bg-indigo-600 text-lg font-bold text-white">
          T
        </span>
        <h1 className="text-lg font-semibold text-slate-900">{title}</h1>
        {children}
      </div>
    </div>
  );
}
