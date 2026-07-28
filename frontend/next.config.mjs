const backendApiOrigin = (process.env.BACKEND_API_ORIGIN ?? "http://localhost:8080").replace(/\/$/, "");

const nextConfig = {
  poweredByHeader: false,
  allowedDevOrigins: ["127.0.0.1"],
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
