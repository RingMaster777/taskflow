"use client";

import { useSession } from "@/features/auth/session";
import { Button } from "@/components/ui/button";

export function Topbar() {
  const { user, signOut } = useSession();

  return (
    <header className="flex h-14 items-center justify-end border-b border-slate-200 bg-white px-6">
      <div className="flex items-center gap-3">
        <div className="text-right">
          <p className="text-sm font-medium leading-tight text-slate-800">{user?.name}</p>
          <p className="text-xs leading-tight text-slate-500">{user?.email}</p>
        </div>
        <div className="flex h-9 w-9 items-center justify-center rounded-full bg-indigo-100 text-sm font-semibold text-indigo-700">
          {user?.name?.slice(0, 1).toUpperCase()}
        </div>
        <Button variant="ghost" size="sm" onClick={() => void signOut()}>
          Sign out
        </Button>
      </div>
    </header>
  );
}
