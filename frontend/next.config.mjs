const backendApiOrigin = (process.env.BACKEND_API_ORIGIN ?? "http://localhost:8080").replace(/\/$/, "");

const nextConfig = {
  poweredByHeader: false,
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
