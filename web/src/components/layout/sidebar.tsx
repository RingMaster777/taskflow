"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { useOrg } from "@/features/orgs/org-context";
import { cn } from "@/lib/utils";

import { OrgSwitcher } from "./org-switcher";

export function Sidebar() {
  const { orgId, org, notFound } = useOrg();
  const pathname = usePathname();
  const base = `/orgs/${orgId}`;

  const nav = [
    { href: base, label: "Dashboard", exact: true },
    { href: `${base}/projects`, label: "Projects" },
    { href: `${base}/members`, label: "Members" },
  ];

  return (
    <aside className="flex w-60 shrink-0 flex-col gap-4 border-r border-slate-200 bg-white p-4">
      <div className="flex items-center gap-2 px-1">
        <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-indigo-600 text-sm font-bold text-white">
          T
        </span>
        <span className="text-sm font-semibold text-slate-900">TaskFlow</span>
      </div>

      <OrgSwitcher />

      <nav className="flex flex-col gap-0.5">
        {nav.map((item) => {
          const active = item.exact ? pathname === item.href : pathname.startsWith(item.href);
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "rounded-lg px-3 py-2 text-sm font-medium",
                active
                  ? "bg-indigo-50 text-indigo-700"
                  : "text-slate-600 hover:bg-slate-50 hover:text-slate-900",
              )}
            >
              {item.label}
            </Link>
          );
        })}
      </nav>

      <div className="mt-auto rounded-lg bg-slate-50 px-3 py-2.5 text-xs text-slate-500">
        {notFound ? "Unknown organization" : org ? `Plan: ${org.plan_tier}` : "…"}
      </div>
    </aside>
  );
}
