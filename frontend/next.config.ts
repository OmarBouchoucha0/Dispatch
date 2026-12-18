import type { NextConfig } from "next";
import { networkInterfaces } from "node:os";

const API_PROXY_TARGET = process.env.API_PROXY_TARGET ?? "http://localhost:8080";

// Hosts allowed to load Next dev resources (HMR) over the LAN.
function isPrivateIPv4(address: string) {
  const [first, second] = address.split(".").map(Number)
  return first === 10 ||
    (first === 172 && second >= 16 && second <= 31) ||
    (first === 192 && second === 168)
}

const lanDevOrigins = Object.values(networkInterfaces())
  .flatMap((interfaces) => interfaces ?? [])
  .filter((entry) => entry.family === "IPv4" && !entry.internal && isPrivateIPv4(entry.address))
  .map((entry) => entry.address)

const configuredDevOrigins = (process.env.ALLOWED_DEV_ORIGINS ?? "")
  .split(",")
  .map((host) => host.trim())
  .filter(Boolean);
const allowedDevOrigins = [...new Set([...lanDevOrigins, ...configuredDevOrigins])];

const nextConfig: NextConfig = {
  allowedDevOrigins,
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${API_PROXY_TARGET}/:path*`,
      },
    ];
  },
};

export default nextConfig;
