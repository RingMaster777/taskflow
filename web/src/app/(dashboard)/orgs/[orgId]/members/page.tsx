"use client";

import { MembersPanel } from "@/features/orgs/components/members-panel";
import { useOrg } from "@/features/orgs/org-context";

export default function MembersPage() {
  const { org } = useOrg();

  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <header>
        <h1 className="text-lg font-semibold text-slate-900">Members</h1>
        <p className="text-sm text-slate-500">People in {org?.name ?? "this organization"}.</p>
      </header>
      <MembersPanel />
    </div>
  );
}
