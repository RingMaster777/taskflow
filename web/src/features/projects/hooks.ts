import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { ApiError } from "@/lib/api-client";

import * as api from "./api";

export const projectKeys = {
  all: (orgId: string) => ["orgs", orgId, "projects"] as const,
};

export function useProjects(orgId: string, includeArchived = false) {
  return useQuery({
    queryKey: [...projectKeys.all(orgId), { archived: includeArchived }],
    queryFn: () => api.listProjects(orgId, includeArchived),
  });
}

export function useCreateProject(orgId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ name, description }: { name: string; description?: string }) =>
      api.createProject(orgId, name, description),
    onSuccess: (p) => {
      qc.invalidateQueries({ queryKey: projectKeys.all(orgId) });
      toast.success(`Project "${p.name}" created`);
    },
    onError: (err) =>
      err instanceof ApiError && err.status === 403
        ? toast.error("Only admins and owners can create projects")
        : toast.error(err instanceof ApiError ? err.message : "Failed to create project"),
  });
}

export function useUpdateProject(orgId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      projectId,
      patch,
    }: {
      projectId: string;
      patch: Parameters<typeof api.updateProject>[2];
    }) => api.updateProject(orgId, projectId, patch),
    onSuccess: () => qc.invalidateQueries({ queryKey: projectKeys.all(orgId) }),
    onError: (err) => toast.error(err instanceof ApiError ? err.message : "Update failed"),
  });
}
