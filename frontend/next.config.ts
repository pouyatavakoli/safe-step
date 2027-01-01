import type { NextConfig } from "next";

const apiUrl = process.env.API_URL || "http://127.0.0.1:8080";

const config: NextConfig = {
  // The Docker image gets a small server with only the packages it needs. `npm start` does not use it.
  output: process.env.NEXT_OUTPUT === "standalone" ? "standalone" : undefined,
  // Sends the title with the page for everyone, not only for search engines. Streamed titles vanish for a moment on refresh.
  htmlLimitedBots: /.*/,
  poweredByHeader: false,
  devIndicators: false,
  turbopack: { root: __dirname },
  // These pages open from emailed links that hold a secret token, so no other site may see their address.
  async headers() {
    return ["/reset-password", "/verify-email"].map((source) => ({
      source,
      headers: [{ key: "Referrer-Policy", value: "no-referrer" }],
    }));
  },
  // The browser talks only to this site, so the session cookie needs no CORS setup.
  // With SAMPLE_API=1 the site answers /api itself, from src/sample.
  async rewrites() {
    if (process.env.SAMPLE_API === "1") return [];
    return { beforeFiles: [{ source: "/api/:path*", destination: `${apiUrl}/api/:path*` }] };
  },
};

export default config;
