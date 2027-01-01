import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Aspect, Content, Me, NeighborhoodDetail, Page, Report, ReviewImage } from "@/lib/types";
import { samplePassword } from "./data";
import { handleSample } from "./handler";

vi.mock("next/headers", () => ({ cookies: async () => ({ get: () => undefined }) }));

let store = "";
beforeEach(() => {
  store = crypto.randomUUID();
});

const call = (method: string, path: string, options: { session?: string; body?: Record<string, unknown>; file?: Uint8Array<ArrayBuffer>; query?: string; store?: string } = {}) =>
  handleSample({ store, method, path, session: options.session, body: options.body, file: options.file, query: new URLSearchParams(options.query), ...(options.store && { store: options.store }) });
const login = (name: string) => call("POST", "/auth/login", { body: { email: `${name}@example.test`, password: samplePassword } }).session!.id;
const jpeg = (length = 10) => Uint8Array.from({ length }, (_, i) => [0xff, 0xd8, 0xff][i] ?? 0);
const bazaar = "/cities/tehran/neighborhoods/bazaar";
const write = (session: string, body: Record<string, unknown>, place = bazaar) => call("POST", `${place}/contents`, { session, body });
const scoreOf = (place = bazaar) => (call("GET", place).body as NeighborhoodDetail).score;
const reviews = (query: string, place = bazaar) => call("GET", `${place}/contents`, { query }).body as Page<Content>;
const firstPost = (slug = "tajrish", session?: string) => (call("GET", `/cities/tehran/neighborhoods/${slug}/contents`, { session }).body as Page<Content>).items[0]!;

describe("sample accounts", () => {
  it("logs in, answers me and logs out", () => {
    const session = login("neda");
    expect((call("GET", "/me", { session }).body as Me).display_name).toBe("Neda");
    expect(call("POST", "/auth/logout", { session }).status).toBe(204);
    expect(call("GET", "/me", { session }).status).toBe(401);
  });

  it("gives the same answer for an unknown email and a wrong password", () => {
    const unknown = call("POST", "/auth/login", { body: { email: "nobody@example.test", password: samplePassword } });
    const wrong = call("POST", "/auth/login", { body: { email: "neda@example.test", password: "not-this-one" } });
    expect(unknown).toEqual(wrong);
    expect(wrong.status).toBe(401);
  });

  it("keeps 30 days only when asked", () => {
    const body = { email: "neda@example.test", password: samplePassword };
    expect(call("POST", "/auth/login", { body }).session?.days).toBe(7);
    expect(call("POST", "/auth/login", { body: { ...body, stay_signed_in: true } }).session?.days).toBe(30);
  });

  it("refuses an email that is in use", () => {
    expect(call("POST", "/auth/register", { body: { display_name: "N", email: "NEDA@example.test", password: "long-enough" } }).status).toBe(409);
  });
});

describe("sample posts", () => {
  const words = (posts: Content[]) => posts.map((post) => post.title || post.body);

  it("are all different among the newest of every person", () => {
    for (const person of [2, 3, 4, 6]) {
      const posts = (call("GET", `/users/${person}/contents`).body as Page<Content>).items;
      expect(posts.length, `person ${person}`).toBeGreaterThan(9);
      expect(new Set(words(posts)).size, `person ${person}`).toBe(posts.length);
    }
  });

  it("are all different in one place, and between places", () => {
    const [tajrish, vanak] = ["tajrish", "vanak"].map((slug) => (call("GET", `/cities/tehran/neighborhoods/${slug}/contents`).body as Page<Content>).items);
    expect(new Set(words(tajrish!)).size).toBe(tajrish!.length);
    expect(tajrish!.map((post) => post.score)).not.toEqual(vanak!.map((post) => post.score));
    expect(tajrish!.length).toBeGreaterThan(1);
  });

  it("name the place they are about", () => {
    const posts = (call("GET", "/users/2/contents").body as Page<Content>).items;
    expect(words(posts).join()).not.toContain("{place}");
  });
});

describe("sample replies", () => {
  const of = (person: number, query?: string) => call("GET", `/users/${person}/contents`, { query });
  const ids = (person: number) => (of(person, "kind=replies&limit=100").body as Page<Content>).items.map((item) => item.id);

  it("returns only replies when asked", () => {
    const session = login("neda");
    const root = firstPost();
    const mine = call("POST", `/contents/${root.id}/replies`, { session, body: { body: "I saw it too." } }).body as Content;
    const replies = of(3, "kind=replies&limit=5").body as Page<Content>;
    expect(replies.items[0]).toMatchObject({ id: mine.id, root_id: root.id, reply_count: 0 });
    expect(replies.items.every((item) => item.kind === "comment")).toBe(true);
    expect(replies.total).toBe(ids(3).length);
    const dates = replies.items.map((item) => item.created_at);
    expect(dates).toEqual([...dates].sort().reverse());

    call("POST", `/contents/${mine.id}/replies`, { session: login("omid"), body: { body: "Me too." } });
    expect((of(3, "kind=replies").body as Page<Content>).items[0]).toMatchObject({ id: mine.id, reply_count: 1 });

    const posts = of(3).body as Page<Content>;
    expect(posts.items.some((item) => item.kind === "comment")).toBe(false);
    expect(of(3, "kind=posts").body).toEqual(posts);
    expect(of(3, "kind=abc")).toMatchObject({ status: 400, body: { error: { code: "invalid" } } });
  });

  it("leaves out replies that nobody can open", () => {
    const [neda, owner] = [login("neda"), login("owner")];
    const answer = (root: Content) => (call("POST", `/contents/${root.id}/replies`, { session: neda, body: { body: "Thank you." } }).body as Content).id;
    const remove = (id: number) => expect(call("PATCH", `/admin/contents/${id}`, { session: owner, body: { removed: true, reason: "Spam" } }).status).toBe(200);
    const roots = ["tajrish", "vanak", "bazaar", "evin"].map((slug) => firstPost(slug));
    const [removed, locked, orphan, kept] = roots.map(answer);
    expect(ids(3)).toEqual(expect.arrayContaining([removed, locked, orphan, kept]));

    remove(removed!);
    remove(roots[2]!.id);
    const vanak = (call("GET", "/cities/tehran/map").body as { id: number; slug: string }[]).find((area) => area.slug === "vanak")!;
    expect(call("PATCH", "/admin/cities/tehran/neighborhoods", { session: owner, body: { ids: [vanak.id], status: "locked" } }).status).toBe(204);
    const left = ids(3);
    expect(left).toContain(kept);
    for (const id of [removed, locked, orphan]) expect(left).not.toContain(id);
  });
});

describe("sample rules", () => {
  it("guest cannot vote", () => {
    expect(call("PUT", `/contents/${firstPost().id}/vote`, { body: { value: 1 } }).status).toBe(401);
  });

  it("banned user can read but not vote or write", () => {
    const session = login("kian");
    expect(call("GET", "/cities/tehran/neighborhoods/tajrish", { session }).status).toBe(200);
    expect(call("PUT", `/contents/${firstPost().id}/vote`, { session, body: { value: 1 } }).status).toBe(403);
    expect(write(session, { body: "Hello" }).status).toBe(403);
    expect(call("POST", "/images", { session, file: jpeg() }).status).toBe(403);
  });

  it("locked neighbourhood cannot be opened or written in", () => {
    const session = login("neda");
    expect(call("GET", "/cities/tehran/neighborhoods/punak").status).toBe(404);
    expect(call("POST", "/cities/tehran/neighborhoods/punak/contents", { session, body: { body: "a" } }).status).toBe(404);
  });

  it("changes and clears a vote", () => {
    const session = login("neda");
    const post = firstPost();
    const vote = (value: number) => call("PUT", `/contents/${post.id}/vote`, { session, body: { value } }).body;
    expect(vote(1)).toEqual({ score: post.score + 1, my_vote: 1 });
    expect(vote(-1)).toEqual({ score: post.score - 1, my_vote: -1 });
    expect(vote(0)).toEqual({ score: post.score, my_vote: 0 });
  });

  it("refuses a vote on your own post", () => {
    const session = login("neda");
    const own = call("POST", "/cities/tehran/neighborhoods/tajrish/contents", { session, body: { body: "Mine" } }).body as Content;
    expect(call("PUT", `/contents/${own.id}/vote`, { session, body: { value: 1 } }).status).toBe(403);
  });

  it("only the author can edit or delete", () => {
    const other = login("omid");
    const tip = call("POST", "/cities/tehran/neighborhoods/tajrish/contents", { session: login("neda"), body: { body: "Mine" } }).body as Content;
    expect(call("PATCH", `/contents/${tip.id}`, { session: other, body: { body: "x" } }).status).toBe(403);
    expect(call("DELETE", `/contents/${tip.id}`, { session: other }).status).toBe(403);
  });
});

describe("sample reviews", () => {
  it("needs a rating, a text or an image, and lets people write again", () => {
    const session = login("neda");
    const before = reviews("").total;
    for (const body of [{}, { body: "  " }, { body: "", aspects: [], image_ids: [] }]) expect(write(session, body).status).toBe(400);
    expect(write(session, { body: "Only words" }).status).toBe(201);
    expect(write(session, { aspects: [{ aspect_id: 2, stars: 4 }] }).body).toMatchObject({ body: "", aspects: [{ key: "night", label: "Night safety", stars: 4 }], images: [] });
    expect(reviews("").total).toBe(before + 2);
  });

  it("refuses wrong ratings", () => {
    const session = login("neda");
    const rate = (...aspects: unknown[]) => write(session, { body: "Hello", aspects }).status;
    expect(rate({ aspect_id: 1, stars: 0 })).toBe(400);
    expect(rate({ aspect_id: 1, stars: 2.5 })).toBe(400);
    expect(rate({ aspect_id: 99, stars: 3 })).toBe(400);
    expect(rate({ aspect_id: 1, stars: 3 }, { aspect_id: 1, stars: 4 })).toBe(400);
  });

  it("scores what was rated, and says what is not enough yet", () => {
    const score = scoreOf()!;
    expect(score).toMatchObject({ enough: true, review_count: 11 });
    const of = (key: string) => score.aspects.find((aspect) => aspect.key === key);
    expect(of("phone")).toMatchObject({ enough: true, review_count: 3 });
    expect(of("solo")).toMatchObject({ enough: false, review_count: 2 });
    expect(of("harassment")).toBeUndefined();
    expect(scoreOf("/cities/tehran/neighborhoods/jahad")).toMatchObject({ enough: false, review_count: 1 });
  });

  it("gives a review more weight with every vote", () => {
    const place = "/cities/tehran/neighborhoods/jahad";
    const before = scoreOf(place)!.overall;
    const mine = write(login("neda"), { aspects: [{ aspect_id: 2, stars: 1 }] }, place).body as Content;
    const written = scoreOf(place)!.overall;
    expect(written).toBeLessThan(before);
    const vote = (name: string, value: number) => call("PUT", `/contents/${mine.id}/vote`, { session: login(name), body: { value } });
    vote("omid", 1);
    const up = scoreOf(place)!.overall;
    expect(up).toBeLessThan(written);
    vote("omid", -1);
    expect(scoreOf(place)!.overall).toBeGreaterThan(written);
    call("DELETE", `/contents/${mine.id}`, { session: login("neda") });
    expect(scoreOf(place)!.overall).toBeCloseTo(before);
  });

  it("filters by aspect, and by nothing that does not exist", () => {
    const phone = reviews("aspect=phone");
    expect(phone.total).toBe(3);
    expect(phone.items.every((item) => item.aspects.some(({ key }) => key === "phone"))).toBe(true);
    expect(reviews("aspect=abc")).toEqual({ items: [], total: 0 });
  });

  it("keeps the writer of an unnamed review to themselves", () => {
    const unnamed = (session?: string) => (call("GET", `${bazaar}/contents`, { session, query: "limit=50" }).body as Page<Content>).items.find((item) => item.anonymous)!;
    expect(unnamed().author).toBeNull();
    expect(unnamed(login("owner")).author).toBeNull();
    const neda = login("neda");
    expect(unnamed(neda).author?.display_name).toBe("Neda");
    expect(reviews("query=neda&limit=50").items.some((item) => item.anonymous)).toBe(false);
    const inProfile = (session?: string) => (call("GET", "/users/3/contents", { session, query: "limit=100" }).body as Page<Content>).items.some((item) => item.anonymous);
    expect([inProfile(), inProfile(neda)]).toEqual([false, true]);
    expect(call("POST", "/me/delete", { session: neda, body: { password: samplePassword } }).status).toBe(204);
    expect(unnamed()).toBeUndefined();
  });

  it("replaces everything when a review is edited, and keeps an old title", () => {
    const session = login("neda");
    const own = reviews("limit=50").items.find((item) => item.title.startsWith("Lovely after"))!;
    const edit = (body: Record<string, unknown>) => call("PATCH", `/contents/${own.id}`, { session, body });
    expect(edit({ body: "", aspects: [{ aspect_id: 3, stars: 2 }], image_ids: [] }).body).toMatchObject({ title: own.title, body: "", aspects: [{ key: "phone" }] });
    expect(edit({ body: "" }).status).toBe(200);
  });
});

describe("sample images", () => {
  const upload = (session: string | undefined, file = jpeg()) => call("POST", "/images", { session, file });

  it("takes pictures only, from people with an account", () => {
    const session = login("neda");
    expect(upload(undefined).status).toBe(401);
    expect(upload(session, Uint8Array.from([1, 2, 3])).status).toBe(400);
    expect(upload(session, jpeg(5 * 1024 * 1024 + 1)).status).toBe(400);
    expect(upload(session).status).toBe(201);
  });

  it("keeps a waiting picture for its owner, and shows it with the review", () => {
    const [neda, omid] = [login("neda"), login("omid")];
    const image = upload(neda).body as ReviewImage;
    const see = (session?: string) => call("GET", `/images/${image.id}`, { session }).status;
    expect([see(neda), see(omid), see()]).toEqual([200, 404, 404]);
    expect(write(omid, { image_ids: [image.id] }).status).toBe(400);
    const review = write(neda, { image_ids: [image.id] }).body as Content;
    expect(review.images).toEqual([image]);
    expect(see()).toBe(200);
    expect(write(neda, { image_ids: [image.id] }).status).toBe(400);

    call("PATCH", `/admin/contents/${review.id}`, { session: login("owner"), body: { removed: true, reason: "Spam" } });
    expect([see(), see(login("admin"))]).toEqual([404, 200]);
  });

  it("limits the pictures of one review, and those that wait", () => {
    const session = login("neda");
    const ids = Array.from({ length: 20 }, () => (upload(session).body as ReviewImage).id);
    expect(upload(session).status).toBe(409);
    expect(write(session, { image_ids: ids.slice(0, 6) }).status).toBe(400);
    expect(write(session, { image_ids: ids.slice(0, 5) }).status).toBe(201);
  });
});

describe("sample admin", () => {
  it("refuses guests and ordinary users", () => {
    const session = login("neda");
    for (const path of ["/admin/me", "/admin/stats", "/admin/reports", "/admin/users", "/admin/settings", "/admin/team"]) {
      expect(call("GET", path).status).toBe(401);
      expect(call("GET", path, { session }).status).toBe(403);
    }
  });

  it("checks each permission", () => {
    const session = login("admin");
    expect(call("GET", "/admin/reports", { session }).status).toBe(200);
    expect(call("GET", "/admin/settings", { session }).status).toBe(403);
    expect(call("GET", "/admin/applications", { session }).status).toBe(403);
  });

  it("opens a neighbourhood for everyone", () => {
    const session = login("admin");
    const areas = call("GET", "/admin/cities/tehran/neighborhoods", { session }).body as { id: number; slug: string }[];
    const punak = areas.find((a) => a.slug === "punak")!;
    expect(call("PATCH", "/admin/cities/tehran/neighborhoods", { session, body: { ids: [punak.id], status: "open" } }).status).toBe(204);
    expect((call("GET", "/cities/tehran/neighborhoods/punak").body as NeighborhoodDetail).score).toBeNull();
  });

  it("stops a banned admin and protects the owner", () => {
    const admin = login("admin");
    expect(call("POST", "/admin/users/1/ban", { session: admin, body: { reason: "no" } }).status).toBe(403);
    expect(call("POST", "/admin/users/2/ban", { session: login("owner"), body: { reason: "Testing" } }).status).toBe(201);
    expect(call("GET", "/admin/reports", { session: admin }).status).toBe(403);
  });

  it("adds, renames and switches off what people can rate", () => {
    const session = login("owner");
    const add = (label: string) => call("POST", "/admin/aspects", { session, body: { label } });
    expect((add("Clean streets").body as Aspect[]).at(-1)).toEqual({ id: 9, key: "aspect_9", label: "Clean streets", is_active: true, sort_order: 9 });
    expect(add("clean streets").status).toBe(409);
    expect(call("PATCH", "/admin/aspects/3", { session, body: { is_active: false } }).status).toBe(200);
    expect((call("GET", "/aspects").body as Aspect[]).map(({ key }) => key)).not.toContain("phone");
    expect(scoreOf()!.aspects.map(({ key }) => key)).not.toContain("phone");
    expect(write(session, { aspects: [{ aspect_id: 3, stars: 4 }] }).status).toBe(400);
    expect(reviews("aspect=phone").items[0]!.aspects.some(({ label }) => label === "Phone safety")).toBe(true);
  });

  it("pages the reports, and counts those about the same review", () => {
    const list = (query: string) => call("GET", "/admin/reports", { session: login("admin"), query }).body as Page<Report>;
    const [first, second] = [list("limit=20"), list("limit=20&offset=20")];
    expect(first.total).toBe(first.items.length + second.items.length);
    expect([...first.items, ...second.items].filter((report) => report.open_reports === 2)).toHaveLength(2);
  });

  it("finds reviews by what they rate", () => {
    const { items } = call("GET", "/admin/contents", { session: login("admin"), query: "aspect=phone&query=bazaar" }).body as Page<Content>;
    expect(items).toHaveLength(3);
  });

  it("removes a reported post", () => {
    const session = login("admin");
    const [report] = (call("GET", "/admin/reports", { session }).body as { items: { id: number; content: Content }[] }).items;
    call("POST", `/admin/reports/${report!.id}/resolve`, { session, body: { upheld: true } });
    expect(call("PUT", `/contents/${report!.content.id}/vote`, { session, body: { value: 1 } }).status).toBe(404);
  });
});

it("keeps stores separate", () => {
  const session = login("neda");
  expect(call("GET", "/me", { session, store: "another" }).status).toBe(401);
});

describe("route", () => {
  afterEach(() => vi.unstubAllEnvs());
  const ask = async () => {
    const { GET } = await import("@/app/api/[...path]/route");
    return GET(new Request("http://localhost/api/health"), { params: Promise.resolve({ path: ["health"] }) });
  };

  it("is off unless it is enabled", async () => {
    vi.stubEnv("SAMPLE_API", "");
    expect((await ask()).status).toBe(404);
  });

  it("takes and sends pictures", async () => {
    vi.stubEnv("SAMPLE_API", "1");
    const { GET, POST } = await import("@/app/api/[...path]/route");
    const list = (await (await GET(new Request("http://localhost/api"), { params: Promise.resolve({ path: ["cities", "tehran", "neighborhoods", "bazaar", "contents"] }) })).json()) as Page<Content>;
    const { url } = list.items.flatMap((item) => item.images)[0]!;
    const picture = await GET(new Request(`http://localhost${url}`), { params: Promise.resolve({ path: url.split("/").slice(2) }) });
    expect(picture.headers.get("Content-Type")).toBe("image/jpeg");
    expect((await picture.arrayBuffer()).byteLength).toBeGreaterThan(1000);
    const sent = await POST(new Request("http://localhost/api/images", { method: "POST", headers: { "Content-Type": "image/jpeg" }, body: jpeg() }), { params: Promise.resolve({ path: ["images"] }) });
    expect(sent.status).toBe(401);
  });

  it("answers when enabled", async () => {
    vi.stubEnv("SAMPLE_API", "1");
    const response = await ask();
    expect(await response.json()).toEqual({ status: "ok" });
  });
});
