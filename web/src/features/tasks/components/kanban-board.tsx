"use client";

// The Kanban board. Dropping a card on a column PATCHes its status — the
// mutation is optimistic (see useUpdateTask), so the card lands instantly and
// rolls back if the server refuses.
import {
  DndContext,
  DragOverlay,
  PointerSensor,
  closestCorners,
  useDroppable,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragStartEvent,
} from "@dnd-kit/core";
import { useState } from "react";

import { useOrg } from "@/features/orgs/org-context";
import { useUpdateTask } from "../hooks";
import { KANBAN_COLUMNS } from "../constants";
import { TaskCard } from "./task-card";
import type { Task } from "@/types";

export function KanbanBoard({
  tasks,
  projectId,
  onOpenTask,
}: {
  tasks: Task[];
  projectId: string;
  onOpenTask: (task: Task) => void;
}) {
  const { orgId } = useOrg();
  const [activeTask, setActiveTask] = useState<Task | null>(null);
  const update = useUpdateTask(orgId, projectId);

  // distance activation so clicks open the task without starting a drag
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 6 } }));

  function onDragStart(e: DragStartEvent) {
    setActiveTask(tasks.find((t) => t.id === e.active.id) ?? null);
  }

  function onDragEnd(e: DragEndEvent) {
    setActiveTask(null);
    const overStatus = e.over?.id;
    if (!overStatus || !activeTask) return;
    const status = overStatus as Task["status"];
    if (status !== activeTask.status) {
      update.mutate({ taskId: activeTask.id, patch: { status } });
    }
  }

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCorners}
      onDragStart={onDragStart}
      onDragEnd={onDragEnd}
      onDragCancel={() => setActiveTask(null)}
    >
      <div className="grid gap-4 md:grid-cols-3">
        {KANBAN_COLUMNS.map((col) => (
          <KanbanColumn
            key={col.status}
            status={col.status}
            label={col.label}
            tasks={tasks.filter((t) => t.status === col.status)}
            orgId={orgId}
            onOpenTask={onOpenTask}
          />
        ))}
      </div>
      <DragOverlay>
        {activeTask && (
          <div className="w-72">
            <TaskCard task={activeTask} orgId={orgId} overlay />
          </div>
        )}
      </DragOverlay>
    </DndContext>
  );
}

function KanbanColumn({
  status,
  label,
  tasks,
  orgId,
  onOpenTask,
}: {
  status: Task["status"];
  label: string;
  tasks: Task[];
  orgId: string;
  onOpenTask: (task: Task) => void;
}) {
  const { setNodeRef, isOver } = useDroppable({ id: status });

  return (
    <div
      ref={setNodeRef}
      className={`flex min-h-[24rem] flex-col gap-2.5 rounded-xl bg-slate-200/60 p-3 transition-colors ${
        isOver ? "bg-indigo-100/70 ring-2 ring-indigo-300" : ""
      }`}
    >
      <div className="flex items-center justify-between px-1">
        <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-500">{label}</h3>
        <span className="rounded-full bg-white px-2 py-0.5 text-xs font-medium text-slate-500">
          {tasks.length}
        </span>
      </div>
      {tasks.map((task) => (
        <TaskCard key={task.id} task={task} orgId={orgId} onOpenTask={onOpenTask} />
      ))}
    </div>
  );
}
