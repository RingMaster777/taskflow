"use client";

// Org dashboard: task counts, overdue, per-project progress, activity feed.
import { useQueries } from "@tanstack/react-query";
import Link from "next/link";

import { ActivityFeed } from "@/features/activity/components/activity-feed";
import { useOrg } from "@/features/orgs/org-context";
import { useProjects } from "@/features/projects/hooks";
import { listTasks } from "@/features/tasks/api";
import { useTasks } from "@/features/tasks/hooks";
import type { Task } from "@/types";

export default function OrgDashboardPage() {
  const { orgId, org } = useOrg();
  const projects = useProjects(orgId);
  const active = projects.data?.filter((p) => !p.archived) ?? [];

  const taskQueries = useQueries({
    queries: active.map((p) => ({
      queryKey: ["orgs", orgId, "projects", p.id, "tasks", {}],
      queryFn: () => listTasks(orgId, p.id),
    })),
  });
  const allTasks: Task[] = taskQueries.flatMap((q) => q.data ?? []);
  const loading = projects.isLoading || taskQueries.some((q) => q.isLoading);

  const stats = {
    total: allTasks.length,
    inProgress: allTasks.filter((t) => t.status === "in_progress").length,
    done: allTasks.filter((t) => t.status === "done").length,
    overdue: allTasks.filter(
      (t) => t.due_date && t.status !== "done" && new Date(t.due_date) < new Date(),
    ).length,
  };

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <header>
        <h1 className="text-lg font-semibold text-slate-900">{org?.name ?? "Dashboard"}</h1>
        <p className="text-sm text-slate-500">Here&apos;s what&apos;s happening across your projects.</p>
      </header>

      <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
        <StatTile label="Total tasks" value={stats.total} loading={loading} />
        <StatTile label="In progress" value={stats.inProgress} loading={loading} tone="amber" />
        <StatTile label="Done" value={stats.done} loading={loading} tone="green" />
        <StatTile
          label="Overdue"
          value={stats.overdue}
          loading={loading}
          tone={stats.overdue > 0 ? "red" : undefined}
        />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <section className="rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="mb-1 text-sm font-semibold text-slate-900">Project progress</h2>
          {!active.length ? (
            <p className="py-4 text-xs text-slate-500">
              No active projects —{" "}
              <Link href={`/orgs/${orgId}/projects`} className="text-indigo-600 hover:underline">
                create one
              </Link>{" "}
              to get started.
            </p>
          ) : (
            <ul className="mt-2 divide-y divide-slate-100">
              {active.map((p) => (
                <ProjectProgress key={p.id} orgId={orgId} projectId={p.id} name={p.name} />
              ))}
            </ul>
          )}
        </section>

        <section className="rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="mb-1 text-sm font-semibold text-slate-900">Recent activity</h2>
          <ActivityFeed orgId={orgId} limit={15} />
        </section>
      </div>
    </div>
  );
}

function StatTile({
  label,
  value,
  loading,
  tone,
}: {
  label: string;
  value: number;
  loading: boolean;
  tone?: "amber" | "green" | "red";
}) {
  const toneClass =
    tone === "red"
      ? "text-red-600"
      : tone === "amber"
        ? "text-amber-600"
        : tone === "green"
          ? "text-emerald-600"
          : "text-slate-900";
  return (
    <div className="rounded-xl border border-slate-200 bg-white px-5 py-4">
      <p className="text-xs font-medium uppercase tracking-wide text-slate-500">{label}</p>
      <p className={`mt-1 text-2xl font-semibold ${toneClass}`}>
        {loading ? "…" : value}
      </p>
    </div>
  );
}

function ProjectProgress({ orgId, projectId, name }: { orgId: string; projectId: string; name: string }) {
  const { data: tasks } = useTasks(orgId, projectId);
  const done = tasks?.filter((t) => t.status === "done").length ?? 0;
  const total = tasks?.length ?? 0;
  const pct = total ? Math.round((done / total) * 100) : 0;

  return (
    <li>
      <Link href={`/orgs/${orgId}/projects/${projectId}`} className="block py-3 hover:bg-slate-50">
        <div className="flex items-center justify-between text-sm">
          <span className="font-medium text-slate-800">{name}</span>
          <span className="text-xs text-slate-500">
            {done}/{total} done
          </span>
        </div>
        <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-slate-100">
          <div
            className="h-full rounded-full bg-indigo-500 transition-all"
            style={{ width: `${pct}%` }}
          />
        </div>
      </Link>
    </li>
  );
}
