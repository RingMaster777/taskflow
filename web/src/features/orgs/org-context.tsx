"use client";

// Org context: resolved from the route param against the user's org list,
// so an orgId the user isn't a member of surfaces as an error, not a blank
// page. Provides org + role to every page under /orgs/[orgId].
import { createContext, useContext, useMemo } from "react";

import { useOrgs } from "./hooks";
import type { OrgWithRole, Role } from "@/types";

interface OrgValue {
  orgId: string;
  org: OrgWithRole | undefined;
  role: Role | undefined;
  isLoading: boolean;
  notFound: boolean;
}

const OrgContext = createContext<OrgValue | null>(null);

export function OrgProvider({ orgId, children }: { orgId: string; children: React.ReactNode }) {
  const { data: orgs, isLoading } = useOrgs();
  const org = orgs?.find((o) => o.id === orgId);

  const value = useMemo<OrgValue>(
    () => ({
      orgId,
      org,
      role: org?.role,
      isLoading,
      notFound: !isLoading && !org,
    }),
    [orgId, org, isLoading],
  );

  return <OrgContext.Provider value={value}>{children}</OrgContext.Provider>;
}

export function useOrg(): OrgValue {
  const ctx = useContext(OrgContext);
  if (!ctx) throw new Error("useOrg must be used within OrgProvider");
  return ctx;
}
