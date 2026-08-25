"use client";

import { Suspense } from "react";

import { LoginForm } from "@/features/auth/components/login-form";
import { FullPageSpinner } from "@/components/shared/states";

export default function LoginPage() {
  return (
    <Suspense fallback={<FullPageSpinner />}>
      <LoginForm />
    </Suspense>
  );
}
