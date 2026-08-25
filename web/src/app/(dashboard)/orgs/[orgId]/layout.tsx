"use client";

import { useParams } from "next/navigation";

import { EmptyState, Spinner } from "@/components/shared/states";
import { OrgProvider, useOrg } from "@/features/orgs/org-context";

export default function OrgLayout({ children }: { children: React.ReactNode }) {
  const { orgId } = useParams<{ orgId: string }>();
  return (
    <OrgProvider orgId={orgId}>
      <OrgLayoutBody>{children}</OrgLayoutBody>
    </OrgProvider>
  );
}

function OrgLayoutBody({ children }: { children: React.ReactNode }) {
  const { isLoading, notFound } = useOrg();

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <Spinner />
      </div>
    );
  }
  if (notFound) {
    return (
      <EmptyState
        title="Organization not found"
        hint="Either this organization doesn't exist, or your account isn't a member of it."
      />
    );
  }
  return <>{children}</>;
}
