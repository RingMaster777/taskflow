import { api } from "@/lib/api-client";
import type { Comment } from "@/types";

export async function listComments(orgId: string, taskId: string): Promise<Comment[]> {
  const res = await api<{ comments: Comment[] }>(
    `/api/orgs/${orgId}/tasks/${taskId}/comments?limit=200`,
  );
  return res.comments;
}

export async function addComment(orgId: string, taskId: string, body: string): Promise<Comment> {
  const res = await api<{ comment: Comment }>(`/api/orgs/${orgId}/tasks/${taskId}/comments`, {
    method: "POST",
    body: JSON.stringify({ body }),
  });
  return res.comment;
}
