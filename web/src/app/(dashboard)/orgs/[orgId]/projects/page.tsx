"use client";

import Link from "next/link";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { EmptyState, Spinner } from "@/components/shared/states";
import { useOrg } from "@/features/orgs/org-context";
import { roleAtLeast } from "@/features/orgs/hooks";
import { ProjectCreateModal } from "@/features/projects/components/project-create-modal";
import { useProjects, useUpdateProject } from "@/features/projects/hooks";

export default function ProjectsPage() {
  const { orgId, role } = useOrg();
  const projects = useProjects(orgId);
  const [showArchived, setShowArchived] = useState(false);
  const [creating, setCreating] = useState(false);

  // A second query is simpler than client-side merging for the archived flag.
  const archived = useProjects(orgId, true);
  const update = useUpdateProject(orgId);
  const isAdmin = roleAtLeast(role, "admin");

  const list = (showArchived ? archived.data : projects.data) ?? [];

  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-lg font-semibold text-slate-900">Projects</h1>
          <p className="text-sm text-slate-500">Boards your team is working in.</p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="secondary" size="sm" onClick={() => setShowArchived((s) => !s)}>
            {showArchived ? "Hide archived" : "Show archived"}
          </Button>
          {isAdmin && (
            <Button size="sm" onClick={() => setCreating(true)}>
              + New project
            </Button>
          )}
        </div>
      </header>

      {projects.isLoading ? (
        <div className="flex justify-center py-16">
          <Spinner />
        </div>
      ) : !list.length ? (
        <EmptyState
          title={showArchived ? "No archived projects" : "No projects yet"}
          hint={
            showArchived
              ? undefined
              : "Projects hold your Kanban boards. Create one to start planning work."
          }
          action={
            !showArchived && isAdmin ? (
              <Button size="sm" onClick={() => setCreating(true)}>
                Create your first project
              </Button>
            ) : undefined
          }
        />
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {list.map((p) => (
            <div
              key={p.id}
              className={`group rounded-xl border bg-white p-5 transition-colors hover:border-indigo-300 ${
                p.archived ? "border-slate-200 opacity-70" : "border-slate-200"
              }`}
            >
              <div className="flex items-start justify-between gap-2">
                <Link
                  href={`/orgs/${orgId}/projects/${p.id}`}
                  className="text-sm font-semibold text-slate-900 hover:text-indigo-600"
                >
                  {p.name}
                </Link>
                {p.archived && (
                  <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-medium text-slate-500">
                    archived
                  </span>
                )}
              </div>
              {p.description && (
                <p className="mt-1.5 line-clamp-2 text-xs leading-relaxed text-slate-500">
                  {p.description}
                </p>
              )}
              {isAdmin && (
                <div className="mt-4 flex gap-2 opacity-0 transition-opacity group-hover:opacity-100">
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={update.isPending}
                    onClick={() =>
                      update.mutate({
                        projectId: p.id,
                        patch: { archived: !p.archived },
                      })
                    }
                  >
                    {p.archived ? "Unarchive" : "Archive"}
                  </Button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      <ProjectCreateModal orgId={orgId} open={creating} onClose={() => setCreating(false)} />
    </div>
  );
}
