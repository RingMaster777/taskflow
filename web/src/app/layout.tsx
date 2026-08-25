import type { Metadata } from "next";
import { Toaster } from "sonner";

import { Providers } from "./providers";

import "./globals.css";

export const metadata: Metadata = {
  title: "TaskFlow",
  description: "Multi-tenant project management",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="min-h-screen font-sans">
        <Providers>{children}</Providers>
        <Toaster richColors position="top-center" />
      </body>
    </html>
  );
}
