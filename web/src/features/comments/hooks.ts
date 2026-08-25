import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { ApiError } from "@/lib/api-client";

import * as api from "./api";

export function useComments(orgId: string, taskId: string) {
  return useQuery({
    queryKey: ["orgs", orgId, "tasks", taskId, "comments"],
    queryFn: () => api.listComments(orgId, taskId),
  });
}

export function useAddComment(orgId: string, taskId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: string) => api.addComment(orgId, taskId, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["orgs", orgId, "tasks", taskId, "comments"] }),
    onError: (err) => toast.error(err instanceof ApiError ? err.message : "Failed to comment"),
  });
}
