"use client";

import { FormEvent, useState } from "react";

import { Button } from "@/components/ui/button";
import { Input, Textarea } from "@/components/ui/input";
import { Modal } from "@/components/ui/modal";
import { useCreateProject } from "@/features/projects/hooks";

export function ProjectCreateModal({
  orgId,
  open,
  onClose,
}: {
  orgId: string;
  open: boolean;
  onClose: () => void;
}) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const create = useCreateProject(orgId);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    await create.mutateAsync({ name, description: description || undefined });
    setName("");
    setDescription("");
    onClose();
  }

  return (
    <Modal open={open} onClose={onClose} title="New project">
      <form onSubmit={onSubmit} className="space-y-4">
        <div className="space-y-1.5">
          <label className="text-sm font-medium text-slate-700" htmlFor="project-name">
            Name
          </label>
          <Input
            id="project-name"
            required
            autoFocus
            placeholder="Website Redesign"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </div>
        <div className="space-y-1.5">
          <label className="text-sm font-medium text-slate-700" htmlFor="project-desc">
            Description <span className="font-normal text-slate-400">(optional)</span>
          </label>
          <Textarea
            id="project-desc"
            rows={3}
            placeholder="What is this project about?"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </div>
        <Button type="submit" className="w-full" disabled={create.isPending}>
          {create.isPending ? "Creating…" : "Create project"}
        </Button>
      </form>
    </Modal>
  );
}
