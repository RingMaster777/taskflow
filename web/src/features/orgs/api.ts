import { api } from "@/lib/api-client";
import type { CreateInviteResponse, Invite, Member, Org, OrgWithRole } from "@/types";

export async function listOrgs(): Promise<OrgWithRole[]> {
  const res = await api<{ orgs: OrgWithRole[] }>("/api/orgs");
  return res.orgs;
}

export async function createOrg(name: string): Promise<Org> {
  const res = await api<{ org: Org }>("/api/orgs", {
    method: "POST",
    body: JSON.stringify({ name }),
  });
  return res.org;
}

export async function listMembers(orgId: string): Promise<Member[]> {
  const res = await api<{ members: Member[] }>(`/api/orgs/${orgId}/members`);
  return res.members;
}

export async function listInvites(orgId: string): Promise<Invite[]> {
  const res = await api<{ invites: Invite[] }>(`/api/orgs/${orgId}/invites`);
  return res.invites;
}

export async function createInvite(
  orgId: string,
  email: string,
  role: "admin" | "member",
): Promise<CreateInviteResponse> {
  return api<CreateInviteResponse>(`/api/orgs/${orgId}/invites`, {
    method: "POST",
    body: JSON.stringify({ email, role }),
  });
}

export async function acceptInvite(
  token: string,
): Promise<{ org: Org; role: string }> {
  return api<{ org: Org; role: string }>(`/api/invites/${token}/accept`, { method: "POST" });
}
