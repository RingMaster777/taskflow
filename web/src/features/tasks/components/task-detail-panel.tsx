"use client";

// Right-hand drawer: edit a task's fields, discuss it, or delete it.
// Field edits send only the changed keys; clearing assignee/due sends an
// explicit null (see TaskPatch) which the backend maps to SQL NULL.
import { useEffect, useState } from "react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Input, Select, Textarea } from "@/components/ui/input";
import { CommentThread } from "@/features/comments/components/comment-thread";
import { useMembers } from "@/features/orgs/hooks";
import { useOrg } from "@/features/orgs/org-context";
import { toDateInputValue } from "@/lib/utils";
import type { Task } from "@/types";

import { useDeleteTask, useUpdateTask } from "../hooks";
import { KANBAN_COLUMNS } from "../constants";

export function TaskDetailPanel({
  task,
  projectId,
  onClose,
}: {
  task: Task;
  projectId: string;
  onClose: () => void;
}) {
  const { orgId } = useOrg();
  const { data: members } = useMembers(orgId);
  const update = useUpdateTask(orgId, projectId);
  const del = useDeleteTask(orgId, projectId);

  const [title, setTitle] = useState(task.title);
  const [description, setDescription] = useState(task.description ?? "");
  const [status, setStatus] = useState(task.status);
  const [assignee, setAssignee] = useState(task.assignee_id ?? "");
  const [dueDate, setDueDate] = useState(toDateInputValue(task.due_date));

  useEffect(() => {
    setTitle(task.title);
    setDescription(task.description ?? "");
    setStatus(task.status);
    setAssignee(task.assignee_id ?? "");
    setDueDate(toDateInputValue(task.due_date));
  }, [task]);

  function save() {
    const patch: Record<string, string | null> = {};
    if (title.trim() && title !== task.title) patch.title = title.trim();
    if (description !== (task.description ?? "")) patch.description = description || null;
    if (status !== task.status) patch.status = status;
    if ((assignee || null) !== task.assignee_id) patch.assignee_id = assignee || null;
    const due = dueDate || null; // empty input means "clear"
    if (dueDate !== toDateInputValue(task.due_date)) patch.due_date = due;
    if (Object.keys(patch).length === 0) {
      toast.info("No changes to save");
      return;
    }
    update.mutate(
      { taskId: task.id, patch },
      {
        onSuccess: () => toast.success("Task updated"),
        // panel stays open; the board query invalidation re-renders it
      },
    );
  }

  return (
    <div className="fixed inset-0 z-30 flex justify-end">
      <div className="absolute inset-0 bg-slate-900/30" onClick={onClose} />
      <div className="scroll-thin relative flex h-full w-full max-w-md flex-col overflow-y-auto border-l border-slate-200 bg-white shadow-2xl">
        <header className="sticky top-0 flex items-center justify-between border-b border-slate-200 bg-white px-5 py-3.5">
          <h2 className="text-sm font-semibold text-slate-900">Task details</h2>
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              size="sm"
              className="text-red-600 hover:bg-red-50"
              disabled={del.isPending}
              onClick={() => {
                if (!window.confirm(`Delete “${task.title}”? This cannot be undone.`)) return;
                del.mutate(task.id, { onSuccess: onClose });
              }}
            >
              Delete
            </Button>
            <button
              onClick={onClose}
              aria-label="Close"
              className="rounded p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-600"
            >
              ✕
            </button>
          </div>
        </header>

        <div className="space-y-4 px-5 py-4">
          <div className="space-y-1.5">
            <label className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              Title
            </label>
            <Input value={title} onChange={(e) => setTitle(e.target.value)} />
          </div>

          <div className="space-y-1.5">
            <label className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              Description
            </label>
            <Textarea rows={4} value={description} onChange={(e) => setDescription(e.target.value)} />
          </div>

          <div className="grid grid-cols-3 gap-3">
            <div className="space-y-1.5">
              <label className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                Status
              </label>
              <Select value={status} onChange={(e) => setStatus(e.target.value as Task["status"])}>
                {KANBAN_COLUMNS.map((c) => (
                  <option key={c.status} value={c.status}>
                    {c.label}
                  </option>
                ))}
              </Select>
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                Assignee
              </label>
              <Select value={assignee} onChange={(e) => setAssignee(e.target.value)}>
                <option value="">Unassigned</option>
                {members?.map((m) => (
                  <option key={m.user_id} value={m.user_id}>
                    {m.name}
                  </option>
                ))}
              </Select>
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                Due
              </label>
              <Input type="date" value={dueDate} onChange={(e) => setDueDate(e.target.value)} />
            </div>
          </div>

          <Button onClick={save} disabled={update.isPending} className="w-full">
            {update.isPending ? "Saving…" : "Save changes"}
          </Button>

          <div className="border-t border-slate-200 pt-4">
            <h3 className="mb-3 text-xs font-semibold uppercase tracking-wide text-slate-500">
              Comments
            </h3>
            <CommentThread orgId={orgId} taskId={task.id} />
          </div>
        </div>
      </div>
    </div>
  );
}
