import path from "node:path";
import { fileURLToPath } from "node:url";

const backendApiOrigin = (process.env.BACKEND_API_ORIGIN ?? "http://localhost:8080").replace(/\/$/, "");
const frontendRoot = path.dirname(fileURLToPath(import.meta.url));

const nextConfig = {
  poweredByHeader: false,
  allowedDevOrigins: ["127.0.0.1"],
  // Keep Turbopack rooted in frontend/, not the monorepo package-lock at repo root.
  turbopack: {
    root: frontendRoot,
  },
  experimental: {
    cpus: 2,
  },
  async rewrites() {
    return [
      {
        source: "/backend/:path*",
        destination: `${backendApiOrigin}/api/v1/:path*`,
      },
    ];
  },
};

export default nextConfig;
