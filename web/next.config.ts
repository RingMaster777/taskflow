import type { NextConfig } from "next";

// All /api/* requests are proxied to the Go service so the browser talks
// same-origin: no CORS in dev, and the refresh cookie's Path=/api/auth
// works untouched. Point API_URL at the deployed API in production.
const nextConfig: NextConfig = {
  async rewrites() {
    const api = process.env.API_URL ?? "http://localhost:8080";
    return [{ source: "/api/:path*", destination: `${api}/api/:path*` }];
  },
};

export default nextConfig;
