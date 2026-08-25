import { api } from "@/lib/api-client";
import type { Task, TaskStatus } from "@/types";

export interface TaskFilter {
  status?: TaskStatus;
  assignee?: string;
}

export async function listTasks(
  orgId: string,
  projectId: string,
  filter: TaskFilter = {},
): Promise<Task[]> {
  const params = new URLSearchParams();
  if (filter.status) params.set("status", filter.status);
  if (filter.assignee) params.set("assignee", filter.assignee);
  const qs = params.toString();
  const res = await api<{ tasks: Task[] }>(
    `/api/orgs/${orgId}/projects/${projectId}/tasks${qs ? `?${qs}` : ""}`,
  );
  return res.tasks;
}

export async function createTask(
  orgId: string,
  projectId: string,
  input: {
    title: string;
    description?: string;
    status?: TaskStatus;
    assignee_id?: string | null;
    due_date?: string | null;
  },
): Promise<Task> {
  const res = await api<{ task: Task }>(`/api/orgs/${orgId}/projects/${projectId}/tasks`, {
    method: "POST",
    body: JSON.stringify(input),
  });
  return res.task;
}

export type TaskPatch = Partial<{
  title: string;
  description: string | null;
  status: TaskStatus;
  // null clears (unassign / remove due date); omit leaves unchanged.
  assignee_id: string | null;
  due_date: string | null;
}>;

export async function updateTask(orgId: string, taskId: string, patch: TaskPatch): Promise<Task> {
  const res = await api<{ task: Task }>(`/api/orgs/${orgId}/tasks/${taskId}`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
  return res.task;
}

export async function deleteTask(orgId: string, taskId: string): Promise<void> {
  await api(`/api/orgs/${orgId}/tasks/${taskId}`, { method: "DELETE" });
}
