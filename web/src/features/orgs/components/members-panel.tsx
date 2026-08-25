"use client";

import { FormEvent, useState } from "react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/input";
import { EmptyState, Spinner } from "@/components/shared/states";
import { roleAtLeast, useCreateInvite, useInvites, useMembers } from "@/features/orgs/hooks";
import { useOrg } from "@/features/orgs/org-context";
import { timeAgo } from "@/lib/utils";
import type { Role } from "@/types";

const roleTone: Record<Role, "indigo" | "amber" | "slate"> = {
  owner: "indigo",
  admin: "amber",
  member: "slate",
};

export function MembersPanel() {
  const { orgId, role } = useOrg();
  const members = useMembers(orgId);
  const isAdmin = roleAtLeast(role, "admin");

  return (
    <div className="grid gap-6 lg:grid-cols-[1fr_360px]">
      <section className="rounded-xl border border-slate-200 bg-white">
        <header className="border-b border-slate-200 px-5 py-3.5">
          <h2 className="text-sm font-semibold text-slate-900">Members</h2>
        </header>
        {members.isLoading ? (
          <div className="flex justify-center p-10">
            <Spinner />
          </div>
        ) : members.isError ? (
          <div className="p-6 text-sm text-red-600">Failed to load members.</div>
        ) : (
          <ul className="divide-y divide-slate-100">
            {members.data?.map((m) => (
              <li key={m.user_id} className="flex items-center justify-between px-5 py-3">
                <div className="flex items-center gap-3">
                  <div className="flex h-9 w-9 items-center justify-center rounded-full bg-indigo-100 text-sm font-semibold text-indigo-700">
                    {m.name.slice(0, 1).toUpperCase()}
                  </div>
                  <div>
                    <p className="text-sm font-medium text-slate-800">{m.name}</p>
                    <p className="text-xs text-slate-500">{m.email}</p>
                  </div>
                </div>
                <Badge tone={roleTone[m.role]}>{m.role}</Badge>
              </li>
            ))}
          </ul>
        )}
      </section>

      {isAdmin && (
        <aside className="space-y-6">
          <InviteForm orgId={orgId} />
          <PendingInvites orgId={orgId} />
        </aside>
      )}
    </div>
  );
}

function InviteForm({ orgId }: { orgId: string }) {
  const [email, setEmail] = useState("");
  const [inviteRole, setInviteRole] = useState<"member" | "admin">("member");
  const create = useCreateInvite(orgId);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const res = await create.mutateAsync({ email, role: inviteRole });
    toast.success("Invite created — copy this link and send it:", {
      description: res.invite_url,
      duration: 10_000,
    });
    setEmail("");
  }

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5">
      <h2 className="text-sm font-semibold text-slate-900">Invite a teammate</h2>
      <p className="mt-1 text-xs text-slate-500">
        Email delivery arrives in a later milestone — the invite link is shown
        here for now.
      </p>
      <form onSubmit={onSubmit} className="mt-3 space-y-3">
        <Input
          type="email"
          required
          placeholder="teammate@company.com"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <Select
          value={inviteRole}
          onChange={(e) => setInviteRole(e.target.value as "member" | "admin")}
        >
          <option value="member">Member — works tasks</option>
          <option value="admin">Admin — manages projects & invites</option>
        </Select>
        <Button type="submit" className="w-full" disabled={create.isPending}>
          {create.isPending ? "Creating…" : "Create invite"}
        </Button>
      </form>
    </section>
  );
}

function PendingInvites({ orgId }: { orgId: string }) {
  const invites = useInvites(orgId);

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5">
      <h2 className="text-sm font-semibold text-slate-900">Pending invites</h2>
      {invites.isLoading ? (
        <div className="flex justify-center py-6">
          <Spinner />
        </div>
      ) : !invites.data?.length ? (
        <p className="mt-2 text-xs text-slate-500">No pending invites.</p>
      ) : (
        <ul className="mt-3 space-y-3">
          {invites.data.map((inv) => (
            <li key={inv.id} className="rounded-lg bg-slate-50 px-3 py-2.5">
              <div className="flex items-center justify-between gap-2">
                <p className="truncate text-sm font-medium text-slate-700">{inv.email}</p>
                <Badge tone="amber">{inv.role}</Badge>
              </div>
              <div className="mt-1 flex items-center justify-between text-xs text-slate-500">
                <span>expires {timeAgo(inv.expires_at).replace(" ago", "")} from now</span>
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
