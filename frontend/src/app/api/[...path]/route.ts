import { cookies } from "next/headers";
import { handleSample } from "@/sample/handler";

const sessionCookie = "session";

/** Sample data for local work and tests. With SAMPLE_API off, a rewrite sends /api to the Go server instead. */
async function handle(request: Request, { params }: { params: Promise<{ path: string[] }> }) {
  if (process.env.SAMPLE_API !== "1") return new Response(null, { status: 404 });

  const jar = await cookies();
  let body: Record<string, unknown> | undefined;
  let file: Uint8Array<ArrayBuffer> | undefined;
  if (request.headers.get("Content-Type")?.startsWith("image/")) file = new Uint8Array(await request.arrayBuffer());
  else
    try {
      const raw = await request.text();
      body = raw ? JSON.parse(raw) : undefined;
    } catch {
      return Response.json({ error: { code: "invalid", message: "invalid" } }, { status: 400 });
    }

  const answer = handleSample({
    method: request.method,
    path: `/${(await params).path.join("/")}`,
    query: new URL(request.url).searchParams,
    body,
    file,
    session: jar.get(sessionCookie)?.value,
    store: jar.get("sample_store")?.value,
  });
  if (answer.session) {
    jar.set(sessionCookie, answer.session.id, { httpOnly: true, sameSite: "lax", path: "/", maxAge: answer.session.days * 86_400 });
  } else if (answer.session === null) jar.delete(sessionCookie);

  if (answer.file) return new Response(answer.file, { headers: { "Content-Type": "image/jpeg", "X-Content-Type-Options": "nosniff", "Cache-Control": "private, max-age=300" } });
  return answer.body === undefined ? new Response(null, { status: answer.status }) : Response.json(answer.body, { status: answer.status });
}

export { handle as DELETE, handle as GET, handle as PATCH, handle as POST, handle as PUT };
