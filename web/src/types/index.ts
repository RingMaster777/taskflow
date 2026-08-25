// API types mirroring the Go handlers' JSON DTOs (internal/*/handler|store
// structs). Update both sides together.

export interface User {
  id: string;
  email: string;
  name: string;
  created_at: string;
}

export interface TokenResponse {
  access_token: string;
  token_type: "Bearer";
  expires_in: number;
  user: User;
}

export interface Org {
  id: string;
  name: string;
  slug: string;
  plan_tier: string;
  created_at: string;
}

export interface OrgWithRole extends Org {
  role: "owner" | "admin" | "member";
}

export type Role = "owner" | "admin" | "member";

export interface Member {
  user_id: string;
  name: string;
  email: string;
  role: Role;
  joined_at: string;
}

export interface Invite {
  id: string;
  email: string;
  role: "admin" | "member";
  expires_at: string;
  created_at: string;
}

export interface CreateInviteResponse extends Invite {
  token: string;
  invite_url: string;
}

export interface Project {
  id: string;
  name: string;
  description: string | null;
  archived: boolean;
  created_by: string;
  created_at: string;
}

export type TaskStatus = "todo" | "in_progress" | "done";

export interface Task {
  id: string;
  project_id: string;
  title: string;
  description: string | null;
  status: TaskStatus;
  assignee_id: string | null;
  due_date: string | null; // DATE, but serialized as a timestamp
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface Comment {
  id: string;
  task_id: string;
  user_id: string;
  user_name: string;
  body: string;
  created_at: string;
}

export interface ActivityEntry {
  id: string;
  actor_id: string;
  actor_name: string;
  entity_type: "task" | "project" | "membership";
  entity_id: string;
  action: "created" | "updated" | "status_changed" | "deleted" | "archived" | "unarchived";
  metadata?: string | null; // raw JSONB string
  created_at: string;
}

export interface Paginated<T> {
  limit: number;
  offset: number;
  [key: string]: T[] | number; // "tasks" | "comments" | ... + paging fields
}
