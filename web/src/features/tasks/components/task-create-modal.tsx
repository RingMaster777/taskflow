"use client";

import { FormEvent, useState } from "react";

import { Button } from "@/components/ui/button";
import { Input, Select, Textarea } from "@/components/ui/input";
import { Modal } from "@/components/ui/modal";
import { useMembers } from "@/features/orgs/hooks";
import { useOrg } from "@/features/orgs/org-context";

import { useCreateTask } from "../hooks";
import { KANBAN_COLUMNS } from "../constants";

export function TaskCreateModal({
  projectId,
  open,
  onClose,
}: {
  projectId: string;
  open: boolean;
  onClose: () => void;
}) {
  const { orgId } = useOrg();
  const { data: members } = useMembers(orgId);
  const create = useCreateTask(orgId, projectId);

  const [form, setForm] = useState({
    title: "",
    description: "",
    status: "todo",
    assignee_id: "",
    due_date: "",
  });

  const set =
    (key: keyof typeof form) =>
    (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) =>
      setForm((f) => ({ ...f, [key]: e.target.value }));

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    await create.mutateAsync({
      title: form.title,
      description: form.description || undefined,
      status: form.status as (typeof KANBAN_COLUMNS)[number]["status"],
      assignee_id: form.assignee_id || null,
      due_date: form.due_date || null,
    });
    setForm({ title: "", description: "", status: "todo", assignee_id: "", due_date: "" });
    onClose();
  }

  return (
    <Modal open={open} onClose={onClose} title="New task" width="max-w-lg">
      <form onSubmit={onSubmit} className="space-y-4">
        <div className="space-y-1.5">
          <label className="text-sm font-medium text-slate-700" htmlFor="task-title">
            Title
          </label>
          <Input id="task-title" required autoFocus placeholder="Design new homepage" value={form.title} onChange={set("title")} />
        </div>

        <div className="space-y-1.5">
          <label className="text-sm font-medium text-slate-700" htmlFor="task-desc">
            Description <span className="font-normal text-slate-400">(optional)</span>
          </label>
          <Textarea id="task-desc" rows={3} value={form.description} onChange={set("description")} />
        </div>

        <div className="grid grid-cols-3 gap-3">
          <div className="space-y-1.5">
            <label className="text-sm font-medium text-slate-700" htmlFor="task-status">
              Status
            </label>
            <Select id="task-status" value={form.status} onChange={set("status")}>
              {KANBAN_COLUMNS.map((c) => (
                <option key={c.status} value={c.status}>
                  {c.label}
                </option>
              ))}
            </Select>
          </div>
          <div className="space-y-1.5">
            <label className="text-sm font-medium text-slate-700" htmlFor="task-assignee">
              Assignee
            </label>
            <Select id="task-assignee" value={form.assignee_id} onChange={set("assignee_id")}>
              <option value="">Unassigned</option>
              {members?.map((m) => (
                <option key={m.user_id} value={m.user_id}>
                  {m.name}
                </option>
              ))}
            </Select>
          </div>
          <div className="space-y-1.5">
            <label className="text-sm font-medium text-slate-700" htmlFor="task-due">
              Due date
            </label>
            <Input id="task-due" type="date" value={form.due_date} onChange={set("due_date")} />
          </div>
        </div>

        <Button type="submit" className="w-full" disabled={create.isPending}>
          {create.isPending ? "Creating…" : "Create task"}
        </Button>
      </form>
    </Modal>
  );
}
