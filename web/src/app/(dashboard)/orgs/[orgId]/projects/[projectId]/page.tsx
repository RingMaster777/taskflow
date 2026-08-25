"use client";

// Project workspace: Kanban board (drag-and-drop) with a list-view toggle,
// task creation, and a detail drawer with comments.
import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { EmptyState, Spinner } from "@/components/shared/states";
import { useOrg } from "@/features/orgs/org-context";
import { useProjects } from "@/features/projects/hooks";
import { KanbanBoard } from "@/features/tasks/components/kanban-board";
import { TaskCreateModal } from "@/features/tasks/components/task-create-modal";
import { TaskDetailPanel } from "@/features/tasks/components/task-detail-panel";
import { TaskListView } from "@/features/tasks/components/task-list-view";
import { useTasks } from "@/features/tasks/hooks";
import type { Task } from "@/types";

export default function BoardPage() {
  const { projectId } = useParams<{ projectId: string }>();
  const { orgId } = useOrg();
  const projects = useProjects(orgId);
  const tasks = useTasks(orgId, projectId);

  const [view, setView] = useState<"board" | "list">("board");
  const [creating, setCreating] = useState(false);
  const [selected, setSelected] = useState<Task | null>(null);

  const project = projects.data?.find((p) => p.id === projectId);
  // Keep the open panel fresh: prefer the live query row over the snapshot.
  const selectedTask = selected ? (tasks.data?.find((t) => t.id === selected.id) ?? selected) : null;

  if (projects.isLoading || tasks.isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <Spinner />
      </div>
    );
  }

  if (!project) {
    return (
      <EmptyState
        title="Project not found"
        hint="It may have been deleted, or it belongs to a different organization."
        action={
          <Link href={`/orgs/${orgId}/projects`}>
            <Button variant="secondary" size="sm">
              Back to projects
            </Button>
          </Link>
        }
      />
    );
  }

  return (
    <div className="mx-auto max-w-7xl space-y-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <div className="flex items-center gap-2 text-xs text-slate-400">
            <Link href={`/orgs/${orgId}/projects`} className="hover:text-slate-600">
              Projects
            </Link>
            <span>/</span>
          </div>
          <h1 className="text-lg font-semibold text-slate-900">{project.name}</h1>
          {project.description && (
            <p className="text-sm text-slate-500">{project.description}</p>
          )}
        </div>
        <div className="flex items-center gap-2">
          <div className="flex rounded-lg border border-slate-300 bg-white p-0.5">
            {(["board", "list"] as const).map((v) => (
              <button
                key={v}
                onClick={() => setView(v)}
                className={`rounded-md px-3 py-1.5 text-xs font-medium capitalize transition-colors ${
                  view === v ? "bg-indigo-600 text-white" : "text-slate-600 hover:bg-slate-50"
                }`}
              >
                {v}
              </button>
            ))}
          </div>
          <Button size="sm" onClick={() => setCreating(true)}>
            + New task
          </Button>
        </div>
      </header>

      {view === "board" ? (
        <KanbanBoard tasks={tasks.data ?? []} projectId={projectId} onOpenTask={setSelected} />
      ) : (
        <TaskListView tasks={tasks.data ?? []} onOpenTask={setSelected} />
      )}

      <TaskCreateModal projectId={projectId} open={creating} onClose={() => setCreating(false)} />
      {selectedTask && (
        <TaskDetailPanel
          key={selectedTask.id}
          task={selectedTask}
          projectId={projectId}
          onClose={() => setSelected(null)}
        />
      )}
    </div>
  );
}
