import { api } from "@/lib/api-client";
import type { Project } from "@/types";

export async function listProjects(orgId: string, includeArchived = false): Promise<Project[]> {
  const res = await api<{ projects: Project[] }>(
    `/api/orgs/${orgId}/projects${includeArchived ? "?archived=true" : ""}`,
  );
  return res.projects;
}

export async function createProject(
  orgId: string,
  name: string,
  description?: string,
): Promise<Project> {
  const res = await api<{ project: Project }>(`/api/orgs/${orgId}/projects`, {
    method: "POST",
    body: JSON.stringify({ name, description: description || null }),
  });
  return res.project;
}

export async function updateProject(
  orgId: string,
  projectId: string,
  patch: { name?: string; description?: string | null; archived?: boolean },
): Promise<Project> {
  const res = await api<{ project: Project }>(`/api/orgs/${orgId}/projects/${projectId}`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
  return res.project;
}

export async function deleteProject(orgId: string, projectId: string): Promise<void> {
  await api(`/api/orgs/${orgId}/projects/${projectId}`, { method: "DELETE" });
}
