import { readFileSync } from "node:fs";
import { join } from "node:path";

export const dynamic = "force-static";

/** The service worker. Every build changes its first line, so browsers notice that a new version is ready. */
export function GET() {
  const worker = readFileSync(join(process.cwd(), "src/features/pwa/sw.js"), "utf8");
  return new Response(`/* Version ${new Date().toISOString()} */\n${worker}`, {
    headers: { "Content-Type": "text/javascript; charset=utf-8", "Cache-Control": "no-cache" },
  });
}
