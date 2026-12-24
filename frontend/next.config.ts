import type { NextConfig } from "next";

const apiUrl = process.env.API_URL || "http://127.0.0.1:8080";

const config: NextConfig = {
  poweredByHeader: false,
  turbopack: { root: __dirname },
  // The browser talks only to this site, so the session cookie needs no CORS setup.
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${apiUrl}/api/:path*` }];
  },
};

export default config;
