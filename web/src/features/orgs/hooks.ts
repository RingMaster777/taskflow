import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { ApiError } from "@/lib/api-client";
import type { Role } from "@/types";

import * as api from "./api";

export const orgKeys = {
  all: ["orgs"] as const,
  members: (orgId: string) => ["orgs", orgId, "members"] as const,
  invites: (orgId: string) => ["orgs", orgId, "invites"] as const,
};

export function useOrgs(enabled = true) {
  return useQuery({ queryKey: orgKeys.all, queryFn: api.listOrgs, enabled, staleTime: 60_000 });
}

export function useMembers(orgId: string, enabled = true) {
  return useQuery({
    queryKey: orgKeys.members(orgId),
    queryFn: () => api.listMembers(orgId),
    enabled,
  });
}

export function useInvites(orgId: string, enabled = true) {
  return useQuery({
    queryKey: orgKeys.invites(orgId),
    queryFn: () => api.listInvites(orgId),
    enabled,
  });
}

export function useCreateOrg() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (name: string) => api.createOrg(name),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: orgKeys.all });
      toast.success("Organization created");
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : "Failed to create org"),
  });
}

export function useCreateInvite(orgId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ email, role }: { email: string; role: "admin" | "member" }) =>
      api.createInvite(orgId, email, role),
    onSuccess: (invite) => {
      qc.invalidateQueries({ queryKey: orgKeys.invites(orgId) });
      toast.success(`Invite created for ${invite.email}`, {
        description: "Copy the link below and send it — email delivery lands in a later milestone.",
      });
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : "Failed to create invite"),
  });
}

export function useAcceptInvite(token: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => api.acceptInvite(token),
    onSuccess: (res) => {
      qc.invalidateQueries({ queryKey: orgKeys.all });
      toast.success(`You joined ${res.org.name}`);
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : "Failed to accept invite"),
  });
}

// roleAtLeast mirrors the backend's ranking for UI gating; the server always
// re-checks — this only hides controls the API would reject anyway.
export function roleAtLeast(role: Role | undefined, min: Role): boolean {
  const rank: Record<Role, number> = { member: 0, admin: 1, owner: 2 };
  return role !== undefined && rank[role] >= rank[min];
}
