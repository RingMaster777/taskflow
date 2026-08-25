import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

// Fast path: bounce visitors without the tf_auth marker away from the app
// shell before any JS loads. The marker carries no credential — the real
// session check is the refresh flow in the client (api-client.ts).
// (Next.js 16 renamed middleware to proxy; this is that file.)
export function proxy(request: NextRequest) {
  const authed = request.cookies.has("tf_auth");
  const { pathname } = request.nextUrl;

  if (pathname.startsWith("/orgs") && !authed) {
    const url = request.nextUrl.clone();
    url.pathname = "/login";
    url.search = `?next=${encodeURIComponent(pathname)}`;
    return NextResponse.redirect(url);
  }

  return NextResponse.next();
}

export const config = {
  matcher: ["/orgs/:path*"],
};
