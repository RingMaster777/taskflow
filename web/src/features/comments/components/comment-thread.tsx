"use client";

import { FormEvent, useState } from "react";

import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/input";
import { Spinner } from "@/components/shared/states";
import { useSession } from "@/features/auth/session";
import { timeAgo } from "@/lib/utils";

import { useAddComment, useComments } from "../hooks";

export function CommentThread({ orgId, taskId }: { orgId: string; taskId: string }) {
  const comments = useComments(orgId, taskId);
  const add = useAddComment(orgId, taskId);
  const { user } = useSession();
  const [body, setBody] = useState("");

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!body.trim()) return;
    await add.mutateAsync(body.trim());
    setBody("");
  }

  return (
    <div className="flex flex-col gap-3">
      {comments.isLoading ? (
        <div className="flex justify-center py-4">
          <Spinner />
        </div>
      ) : !comments.data?.length ? (
        <p className="text-xs text-slate-500">No comments yet.</p>
      ) : (
        <ul className="space-y-3">
          {comments.data.map((c) => (
            <li key={c.id} className="flex gap-2.5">
              <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-slate-100 text-xs font-semibold text-slate-600">
                {c.user_name.slice(0, 1).toUpperCase()}
              </div>
              <div className="min-w-0 flex-1 rounded-lg bg-slate-50 px-3 py-2">
                <p className="flex items-baseline gap-2">
                  <span className="text-xs font-semibold text-slate-700">
                    {c.user_id === user?.id ? "You" : c.user_name}
                  </span>
                  <span className="text-[11px] text-slate-400">{timeAgo(c.created_at)}</span>
                </p>
                <p className="mt-0.5 whitespace-pre-wrap text-sm text-slate-700">{c.body}</p>
              </div>
            </li>
          ))}
        </ul>
      )}

      <form onSubmit={onSubmit} className="flex items-end gap-2">
        <Textarea
          rows={2}
          placeholder="Write a comment…"
          value={body}
          onChange={(e) => setBody(e.target.value)}
        />
        <Button type="submit" size="sm" disabled={add.isPending || !body.trim()}>
          Send
        </Button>
      </form>
    </div>
  );
}
