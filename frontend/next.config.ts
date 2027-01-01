import type { NextConfig } from "next";
import { API_URL } from "./src/lib/user";

const nextConfig: NextConfig = {
  // Same origin for the browser, so the session cookie just works.
  rewrites: async () => [{ source: "/api/:path*", destination: `${API_URL}/api/:path*` }],
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
