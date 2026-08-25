"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";

import { useCreateOrg, useOrgs } from "@/features/orgs/hooks";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Modal } from "@/components/ui/modal";

export function OrgSwitcher() {
  const { orgId } = useParams<{ orgId: string }>();
  const { data: orgs } = useOrgs();
  const [open, setOpen] = useState(false);
  const current = orgs?.find((o) => o.id === orgId);

  return (
    <>
      <button
        onClick={() => setOpen(true)}
        className="flex w-full items-center justify-between rounded-lg border border-slate-200 bg-white px-3 py-2 text-left text-sm font-medium text-slate-800 hover:border-slate-300 hover:bg-slate-50"
      >
        <span className="truncate">{current?.name ?? "Organizations"}</span>
        <span className="ml-2 shrink-0 text-xs text-slate-400">switch ▾</span>
      </button>
      <Modal open={open} onClose={() => setOpen(false)} title="Organizations">
        <OrgSwitcherBody onClose={() => setOpen(false)} />
      </Modal>
    </>
  );
}

function OrgSwitcherBody({ onClose }: { onClose: () => void }) {
  const { orgId } = useParams<{ orgId: string }>();
  const { data: orgs } = useOrgs();
  const [creating, setCreating] = useState(false);

  return (
    <div className="space-y-3">
      <ul className="space-y-1">
        {orgs?.map((org) => (
          <li key={org.id}>
            <Link
              href={`/orgs/${org.id}`}
              onClick={onClose}
              className={`flex items-center justify-between rounded-lg px-3 py-2 text-sm hover:bg-slate-50 ${
                org.id === orgId ? "bg-indigo-50 text-indigo-700" : "text-slate-700"
              }`}
            >
              <span className="font-medium">{org.name}</span>
              <span className="text-xs capitalize text-slate-400">{org.role}</span>
            </Link>
          </li>
        ))}
      </ul>
      {creating ? (
        <CreateOrgForm onDone={onClose} />
      ) : (
        <Button variant="secondary" size="sm" className="w-full" onClick={() => setCreating(true)}>
          + New organization
        </Button>
      )}
    </div>
  );
}

function CreateOrgForm({ onDone }: { onDone: () => void }) {
  const [name, setName] = useState("");
  const create = useCreateOrg();

  return (
    <form
      className="flex gap-2"
      onSubmit={async (e) => {
        e.preventDefault();
        if (!name.trim()) return;
        await create.mutateAsync(name.trim());
        onDone();
      }}
    >
      <Input
        autoFocus
        placeholder="Organization name"
        value={name}
        onChange={(e) => setName(e.target.value)}
      />
      <Button type="submit" size="sm" disabled={create.isPending}>
        Create
      </Button>
    </form>
  );
}
