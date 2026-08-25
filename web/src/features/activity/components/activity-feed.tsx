"use client";

import { Spinner } from "@/components/shared/states";
import { STATUS_LABEL } from "@/features/tasks/constants";
import { timeAgo } from "@/lib/utils";
import type { ActivityEntry } from "@/types";

import { useActivity } from "../hooks";

// metadata is stored as a JSONB string on the wire — parse defensively.
function meta(e: ActivityEntry): Record<string, unknown> {
  if (!e.metadata) return {};
  try {
    return JSON.parse(e.metadata) as Record<string, unknown>;
  } catch {
    return {};
  }
}

function sentence(e: ActivityEntry): string {
  const m = meta(e);
  const title = typeof m.title === "string" ? `“${m.title}”` : "a task";
  const name = typeof m.name === "string" ? `“${m.name}”` : "a project";
  const what = e.entity_type === "project" ? name : title;

  switch (e.action) {
    case "created":
      return `created ${e.entity_type} ${what}`;
    case "updated": {
      const fields = Array.isArray(m.fields) ? (m.fields as string[]) : [];
      return fields.length
        ? `updated ${e.entity_type} ${what} (${fields.join(", ").replaceAll("_", " ")})`
        : `updated ${e.entity_type} ${what}`;
    }
    case "status_changed": {
      const from = typeof m.from === "string" ? STATUS_LABEL[m.from as keyof typeof STATUS_LABEL] : "?";
      const to = typeof m.to === "string" ? STATUS_LABEL[m.to as keyof typeof STATUS_LABEL] : "?";
      return `moved task ${title} ${from} → ${to}`;
    }
    case "deleted":
      return `deleted ${e.entity_type} ${what}`;
    case "archived":
      return `archived project ${name}`;
    case "unarchived":
      return `unarchived project ${name}`;
    default:
      return `${e.action} ${e.entity_type}`;
  }
}

export function ActivityFeed({ orgId, limit = 20 }: { orgId: string; limit?: number }) {
  const { data, isLoading, isError } = useActivity(orgId, limit);

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <Spinner />
      </div>
    );
  }
  if (isError) {
    return <p className="py-4 text-sm text-red-600">Failed to load activity.</p>;
  }
  if (!data?.length) {
    return (
      <p className="py-4 text-xs text-slate-500">
        No activity yet — create a project to get started.
      </p>
    );
  }

  return (
    <ul className="divide-y divide-slate-100">
      {data.map((e) => (
        <li key={e.id} className="flex items-start gap-3 py-3">
          <div className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-indigo-100 text-xs font-semibold text-indigo-700">
            {e.actor_name.slice(0, 1).toUpperCase()}
          </div>
          <p className="text-sm leading-snug text-slate-700">
            <span className="font-medium text-slate-900">{e.actor_name}</span> {sentence(e)}
            <span className="ml-2 text-xs text-slate-400">{timeAgo(e.created_at)}</span>
          </p>
        </li>
      ))}
    </ul>
  );
}
