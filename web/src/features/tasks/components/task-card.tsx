"use client";

import { useDraggable } from "@dnd-kit/core";
import { cn } from "@/lib/utils";
import { formatDate } from "@/lib/utils";
import type { Task } from "@/types";

import { useMembers } from "@/features/orgs/hooks";

export function TaskCard({
  task,
  orgId,
  overlay = false,
  onOpenTask,
}: {
  task: Task;
  orgId: string;
  overlay?: boolean;
  onOpenTask?: (task: Task) => void;
}) {
  const { attributes, listeners, setNodeRef, isDragging } = useDraggable({ id: task.id });
  const { data: members } = useMembers(orgId);
  const assignee = members?.find((m) => m.user_id === task.assignee_id);
  const overdue =
    !!task.due_date && new Date(task.due_date) < new Date() && task.status !== "done";

  return (
    <div
      ref={setNodeRef}
      {...attributes}
      {...listeners}
      onClick={() => onOpenTask?.(task)}
      className={cn(
        "cursor-grab rounded-lg border border-slate-200 bg-white p-3 shadow-sm transition-shadow",
        "hover:border-slate-300 hover:shadow active:cursor-grabbing",
        isDragging && !overlay && "opacity-40",
        overlay && "shadow-xl ring-2 ring-indigo-300",
      )}
    >
      <p className="text-sm font-medium leading-snug text-slate-800">{task.title}</p>
      <div className="mt-2 flex items-center justify-between">
        <span className="flex h-6 w-6 items-center justify-center rounded-full bg-slate-100 text-[11px] font-semibold text-slate-600">
          {assignee ? assignee.name.slice(0, 1).toUpperCase() : "–"}
        </span>
        {task.due_date && (
          <span
            className={cn(
              "text-[11px] font-medium",
              overdue ? "text-red-600" : "text-slate-400",
            )}
          >
            {formatDate(task.due_date)}
          </span>
        )}
      </div>
    </div>
  );
}
