"use client";

import { Badge } from "@/components/ui/badge";
import { useMembers } from "@/features/orgs/hooks";
import { useOrg } from "@/features/orgs/org-context";
import { formatDate } from "@/lib/utils";
import type { Task, TaskStatus } from "@/types";

import { STATUS_LABEL } from "../constants";

const statusTone: Record<TaskStatus, "slate" | "amber" | "green"> = {
  todo: "slate",
  in_progress: "amber",
  done: "green",
};

export function TaskListView({ tasks, onOpenTask }: { tasks: Task[]; onOpenTask: (t: Task) => void }) {
  const { orgId } = useOrg();
  const { data: members } = useMembers(orgId);

  return (
    <div className="overflow-x-auto rounded-xl border border-slate-200 bg-white">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-slate-200 bg-slate-50 text-left text-xs uppercase tracking-wide text-slate-500">
            <th className="px-4 py-3 font-semibold">Task</th>
            <th className="px-4 py-3 font-semibold">Status</th>
            <th className="px-4 py-3 font-semibold">Assignee</th>
            <th className="px-4 py-3 font-semibold">Due date</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {tasks.map((task) => {
            const assignee = members?.find((m) => m.user_id === task.assignee_id);
            const overdue =
              task.due_date && new Date(task.due_date) < new Date() && task.status !== "done";
            return (
              <tr
                key={task.id}
                onClick={() => onOpenTask(task)}
                className="cursor-pointer hover:bg-slate-50"
              >
                <td className="px-4 py-3 font-medium text-slate-800">{task.title}</td>
                <td className="px-4 py-3">
                  <Badge tone={statusTone[task.status]}>{STATUS_LABEL[task.status]}</Badge>
                </td>
                <td className="px-4 py-3 text-slate-600">{assignee?.name ?? "Unassigned"}</td>
                <td className={`px-4 py-3 ${overdue ? "font-medium text-red-600" : "text-slate-600"}`}>
                  {formatDate(task.due_date)}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
