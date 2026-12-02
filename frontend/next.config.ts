import type { NextConfig } from "next";

const appDomain = process.env.APP_DOMAIN ?? "root-cms.localhost";

const nextConfig: NextConfig = {
  output: "standalone",
  // The dev tools badge sits on top of the sidebar footer.
  devIndicators: false,
  // In dev the browser reaches the server through Caddy on the admin host,
  // otherwise Next blocks cross-origin /_next/hmr and Fast Refresh breaks.
  allowedDevOrigins: [appDomain, `admin.${appDomain}`],
  // Next 16.4 HMR reload loop (#100251); revert with the Next upgrade.
  experimental: { turbopackFileSystemCacheForDev: false },
};

export default nextConfig;
