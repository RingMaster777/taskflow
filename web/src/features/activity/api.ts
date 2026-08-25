import { api } from "@/lib/api-client";
import type { ActivityEntry } from "@/types";

export async function listActivity(orgId: string, limit = 20, offset = 0): Promise<ActivityEntry[]> {
  const res = await api<{ activity: ActivityEntry[] }>(
    `/api/orgs/${orgId}/activity?limit=${limit}&offset=${offset}`,
  );
  return res.activity;
}
