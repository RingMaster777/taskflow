import { useQuery } from "@tanstack/react-query";

import * as api from "./api";

export function useActivity(orgId: string, limit = 20) {
  return useQuery({
    queryKey: ["orgs", orgId, "activity", limit],
    queryFn: () => api.listActivity(orgId, limit),
    // the feed is a log — refresh on focus is cheap and keeps it current
    refetchOnWindowFocus: true,
  });
}
