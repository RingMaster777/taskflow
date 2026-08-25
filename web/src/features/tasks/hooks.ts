import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { ApiError } from "@/lib/api-client";
import type { Task } from "@/types";

import * as api from "./api";
import type { TaskFilter } from "./api";

export const taskKeys = {
  forProject: (orgId: string, projectId: string, filter: TaskFilter = {}) =>
    ["orgs", orgId, "projects", projectId, "tasks", filter] as const,
};

export function useTasks(orgId: string, projectId: string, filter: TaskFilter = {}) {
  return useQuery({
    queryKey: taskKeys.forProject(orgId, projectId, filter),
    queryFn: () => api.listTasks(orgId, projectId, filter),
  });
}

export function useCreateTask(orgId: string, projectId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: Parameters<typeof api.createTask>[2]) =>
      api.createTask(orgId, projectId, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["orgs", orgId, "projects", projectId, "tasks"] });
      toast.success("Task created");
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : "Failed to create task"),
  });
}

// Status moves on the board are optimistic: the card jumps to the dropped
// column instantly and rolls back if the server rejects the move.
export function useUpdateTask(orgId: string, projectId: string) {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: ({ taskId, patch }: { taskId: string; patch: api.TaskPatch }) =>
      api.updateTask(orgId, taskId, patch),

    onMutate: async ({ taskId, patch }) => {
      const key = taskKeys.forProject(orgId, projectId);
      await qc.cancelQueries({ queryKey: key });
      const previous = qc.getQueryData<Task[]>(key);
      if (previous && patch.status) {
        qc.setQueryData<Task[]>(
          key,
          previous.map((t) => (t.id === taskId ? { ...t, status: patch.status! } : t)),
        );
      }
      return { previous, key };
    },

    onError: (err, _vars, ctx) => {
      if (ctx) qc.setQueryData(ctx.key, ctx.previous);
      toast.error(err instanceof ApiError ? err.message : "Update failed");
    },
    onSettled: () => {
      qc.invalidateQueries({ queryKey: ["orgs", orgId, "projects", projectId, "tasks"] });
    },
  });
}

export function useDeleteTask(orgId: string, projectId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (taskId: string) => api.deleteTask(orgId, taskId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["orgs", orgId, "projects", projectId, "tasks"] });
      qc.invalidateQueries({ queryKey: ["orgs", orgId, "activity"] });
      toast.success("Task deleted");
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : "Delete failed"),
  });
}
