// Runs against the built website, which passes /api on to the real Go API and PostgreSQL.
import assert from "node:assert/strict";
import { request } from "node:http";
import { before, test } from "node:test";

const site = process.env.SITE_URL ?? "http://127.0.0.1:3000";
const password = "correct-password";

/** Sends what a browser on the site would send. */
function send(method, path, { body, cookie, headers } = {}) {
  return new Promise((resolve, reject) => {
    const req = request(
      `${site}${path}`,
      {
        method,
        headers: {
          "Sec-Fetch-Site": "same-origin",
          Origin: site,
          ...(body && { "Content-Type": Buffer.isBuffer(body) ? "image/png" : "application/json" }),
          ...(cookie && { Cookie: `session=${cookie}` }),
          ...headers,
        },
      },
      (res) => {
        let text = "";
        res.setEncoding("utf8");
        res.on("data", (part) => (text += part));
        res.on("end", () => {
          const setCookie = (res.headers["set-cookie"] ?? []).find((line) => line.startsWith("session=")) ?? "";
          let json;
          try {
            json = JSON.parse(text);
          } catch {
            // Some answers have no body.
          }
          resolve({ status: res.statusCode, type: res.headers["content-type"], json, text, setCookie, session: /^session=([^;]*)/.exec(setCookie)?.[1] });
        });
        res.on("error", reject);
      },
    );
    req.on("error", reject);
    req.end(Buffer.isBuffer(body) ? body : body && JSON.stringify(body));
  });
}

let people = 0;
async function register() {
  const email = `person-${Date.now()}-${++people}@example.test`;
  const answer = await send("POST", "/api/auth/register", { body: { email, password, display_name: "Sara" } });
  assert.equal(answer.status, 201, answer.text);
  return { email, ...answer };
}

const me = (cookie) => send("GET", "/api/me", { cookie });

before(async () => {
  let last;
  for (let i = 0; i < 120; i++) {
    try {
      last = await send("GET", "/api/health");
      if (last.status === 200) return;
    } catch (error) {
      last = error;
    }
    await new Promise((done) => setTimeout(done, 500));
  }
  assert.fail(`The site did not reach the API: ${last?.text ?? last}`);
});

test("the site passes requests on to the API", async () => {
  assert.deepEqual((await send("GET", "/api/health")).json, { status: "ok" });
  const missing = await send("GET", "/api/nothing-here");
  assert.equal(missing.status, 404);
  assert.equal(missing.json.error.code, "not_found");
});

test("the site itself opens with the real API", async () => {
  for (const path of ["/login", "/register", "/help"]) assert.equal((await send("GET", path)).status, 200, path);
});

test("registering logs the person in", async () => {
  const { email, session, setCookie, text } = await register();
  assert.match(setCookie, /HttpOnly/i);
  assert.match(setCookie, /SameSite=Lax/i);
  assert.match(setCookie, /Path=\//i);
  // .env.example turns Secure off for local work.
  assert.doesNotMatch(setCookie, /Secure/i);
  assert.doesNotMatch(text, /password/i);

  const { status, json } = await me(session);
  assert.equal(status, 200);
  assert.equal(json.email, email);
  assert.equal(json.is_verified, false);
  assert.equal(json.role, "user");
  assert.deepEqual(json.permissions, []);
});

test("a new login replaces the old session, and logging out ends it", async () => {
  const { email, session: first } = await register();
  const login = await send("POST", "/api/auth/login", { cookie: first, body: { email, password, stay_signed_in: true } });
  assert.equal(login.status, 200, login.text);
  assert.notEqual(login.session, first);
  assert.equal((await me(first)).status, 401);
  assert.equal((await me(login.session)).status, 200);

  const logout = await send("POST", "/api/auth/logout", { cookie: login.session });
  assert.equal(logout.status, 204);
  assert.equal(logout.session, "");
  assert.equal((await me(login.session)).status, 401);
});

test("a wrong password and an unknown email get the same answer", async () => {
  const { email } = await register();
  const wrong = await send("POST", "/api/auth/login", { body: { email, password: "wrong-password" } });
  const unknown = await send("POST", "/api/auth/login", { body: { email: "nobody@example.test", password } });
  assert.equal(wrong.status, 401);
  assert.equal(unknown.status, 401);
  assert.equal(wrong.text, unknown.text);
  assert.equal(wrong.session, undefined);
});

test("an email can be used once", async () => {
  const { email } = await register();
  const again = await send("POST", "/api/auth/register", { body: { email, password, display_name: "Sara" } });
  assert.equal(again.status, 409);
});

test("another site cannot send requests for a person", async () => {
  const { session } = await register();
  const answer = await send("POST", "/api/auth/logout", { cookie: session, headers: { "Sec-Fetch-Site": "cross-site", Origin: "https://evil.example.test" } });
  assert.equal(answer.status, 403);
  assert.equal((await me(session)).status, 200);
});

test("a picture passes the site whole, and belongs to a review", async () => {
  const { session } = await register();
  const picture = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAFElEQVR4nGPkzy1mwAaYsIoOWgkAv34A/7z06CYAAAAASUVORK5CYII=", "base64");
  const sent = await send("POST", "/api/images", { cookie: session, body: picture });
  assert.equal(sent.status, 201, sent.text);
  assert.equal((await send("GET", sent.json.url)).status, 404);

  const area = (await send("GET", "/api/cities/tehran/map")).json.find(({ status }) => status === "open");
  const [aspect] = (await send("GET", "/api/aspects")).json;
  const place = `/api/cities/tehran/neighborhoods/${area.slug}`;
  const review = await send("POST", `${place}/contents`, { cookie: session, body: { body: "", aspects: [{ aspect_id: aspect.id, stars: 4 }], image_ids: [sent.json.id] } });
  assert.equal(review.status, 201, review.text);
  assert.deepEqual(review.json.images, [sent.json]);
  const shown = await send("GET", sent.json.url);
  assert.equal(shown.status, 200);
  assert.equal(shown.type, "image/jpeg");
  const { score } = (await send("GET", place)).json;
  assert.ok(score.aspects.some(({ key }) => key === aspect.key));
});

test("only the seeded owner reaches the admin area", async () => {
  const owner = await send("POST", "/api/auth/login", { body: { email: process.env.OWNER_EMAIL, password: process.env.OWNER_PASSWORD } });
  assert.equal(owner.status, 200, owner.text);
  const admin = await send("GET", "/api/admin/me", { cookie: owner.session });
  assert.equal(admin.status, 200);
  assert.equal(admin.json.role, "owner");
  assert.equal(admin.json.permissions.length, 10);

  assert.equal((await send("GET", "/api/admin/me", { cookie: (await register()).session })).status, 403);
  assert.equal((await send("GET", "/api/admin/me")).status, 401);
});
