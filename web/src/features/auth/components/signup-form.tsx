"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ApiError } from "@/lib/api-client";

import * as authApi from "../api";
import { useSession } from "../session";

export function SignupForm() {
  const [form, setForm] = useState({ name: "", email: "", password: "", orgName: "" });
  const [submitting, setSubmitting] = useState(false);
  const { signIn } = useSession();
  const router = useRouter();

  const set = (key: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => ({ ...f, [key]: e.target.value }));

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (form.password.length < 8) {
      toast.error("Password must be at least 8 characters");
      return;
    }
    setSubmitting(true);
    try {
      const res = await authApi.signup(form.name, form.email, form.password, form.orgName);
      signIn(res.user);
      toast.success(`Welcome to TaskFlow, ${res.user.name}`);
      router.replace(`/orgs/${res.org.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Signup failed");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="space-y-4">
      <div className="space-y-1.5">
        <label htmlFor="name" className="text-sm font-medium text-slate-700">
          Your name
        </label>
        <Input id="name" required placeholder="Alice" value={form.name} onChange={set("name")} />
      </div>
      <div className="space-y-1.5">
        <label htmlFor="email" className="text-sm font-medium text-slate-700">
          Email
        </label>
        <Input
          id="email"
          type="email"
          required
          autoComplete="email"
          placeholder="you@company.com"
          value={form.email}
          onChange={set("email")}
        />
      </div>
      <div className="space-y-1.5">
        <label htmlFor="password" className="text-sm font-medium text-slate-700">
          Password (min 8 characters)
        </label>
        <Input
          id="password"
          type="password"
          required
          autoComplete="new-password"
          value={form.password}
          onChange={set("password")}
        />
      </div>
      <div className="space-y-1.5">
        <label htmlFor="org" className="text-sm font-medium text-slate-700">
          Organization name
        </label>
        <Input
          id="org"
          required
          placeholder="Acme Inc"
          value={form.orgName}
          onChange={set("orgName")}
        />
      </div>
      <Button type="submit" className="w-full" disabled={submitting}>
        {submitting ? "Creating account…" : "Create account"}
      </Button>
      <p className="text-center text-sm text-slate-500">
        Already have an account?{" "}
        <Link href="/login" className="font-medium text-indigo-600 hover:underline">
          Sign in
        </Link>
      </p>
    </form>
  );
}
