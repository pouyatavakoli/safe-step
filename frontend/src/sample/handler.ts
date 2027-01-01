import { cityName, placeName, samePlace } from "@/features/cities/cities";
import type { DonationEvent, ReportKind, Activity, CatActivity, City, PlaceRef, CatBreed, CatShop, PermissionKey, PlaceStatus, PostKind, PostNeighbors, Rating, Relationship } from "@/lib/types";
import { matches } from "@/lib/text";
import { settingAllows, settingRules } from "@/lib/settings";
import { catNamePattern, maxCatName } from "@/features/cats/rules";
import { catStays, sampleToken } from "./data";
import { getStore, type Store, type StoredArea, type StoredCat, type StoredContent, type StoredDonation, type StoredNotification, type StoredReport, type StoredUser } from "./store";
import * as view from "./views";

export type SampleRequest = { method: string; path: string; query?: URLSearchParams; body?: Record<string, unknown>; session?: string; store?: string };
export type SampleResponse = { status: number; body?: unknown; /** A new session, or null to end it. */ session?: { id: string; days: number } | null };

class Refusal extends Error {
  constructor(readonly status: number, readonly code: string) {
    super(code);
  }
}
const invalid = () => new Refusal(400, "invalid");
const unauthenticated = () => new Refusal(401, "unauthenticated");
const notAllowed = () => new Refusal(403, "not_allowed");
const notFound = () => new Refusal(404, "not_found");
const conflict = () => new Refusal(409, "conflict");

type Context = { store: Store; user?: StoredUser; body: Record<string, unknown>; query: URLSearchParams; session?: string; params: string[] };
type Handler = (c: Context) => SampleResponse;
const ok = (body: unknown, status = 200): SampleResponse => ({ status, body });
const done: SampleResponse = { status: 204 };

/* Checks */
const text = (value: unknown, max: number, min = 1): string => {
  const trimmed = typeof value === "string" ? value.trim() : "";
  if ([...trimmed].length < min || [...trimmed].length > max) throw invalid();
  return trimmed;
};
const whole = (value: unknown, min: number, max: number): number => {
  if (typeof value !== "number" || !Number.isInteger(value) || value < min || value > max) throw invalid();
  return value;
};
const oneOf = <T extends string>(value: unknown, allowed: readonly T[]): T => {
  if (!allowed.includes(value as T)) throw invalid();
  return value as T;
};
const found = <T>(value: T | undefined): T => {
  if (value === undefined) throw notFound();
  return value;
};
const signedIn = (c: Context): StoredUser => {
  if (!c.user) throw unauthenticated();
  return c.user;
};
const writer = (c: Context): StoredUser => {
  const user = signedIn(c);
  if (view.activeBan(user)) throw notAllowed();
  return user;
};
/** Without a city, somebody who may do this in any city passes. */
const admin = (c: Context, key?: PermissionKey, city?: string): StoredUser => {
  const user = signedIn(c);
  if (!view.isAdmin(user)) throw notAllowed();
  if (key) {
    const cities = view.citiesFor(c.store, user, key);
    if (city === undefined ? cities.size === 0 : !cities.has(city)) throw notAllowed();
  }
  return user;
};
/** The person who is logged in, after they give their password again. */
const owns = (c: Context, password: unknown): StoredUser => {
  const user = signedIn(c);
  if (user.password !== password) throw notAllowed();
  return user;
};
const endOthers = (c: Context, user: StoredUser) => {
  for (const [id, session] of c.store.sessions) if (session.userId === user.id && id !== c.session) c.store.sessions.delete(id);
};
const slugOf = (value: unknown): string => {
  const slug = text(value, 100);
  if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(slug)) throw invalid();
  return slug;
};
/** The neighbourhood with this number, when it is in the city of the address. */
const ownArea = (c: Context) => found(c.store.areas.find((a) => a.city_slug === c.params[0] && a.id === Number(c.params[1])));
const openArea = (c: Context, place: PlaceRef) => found(c.store.areas.find((a) => samePlace(view.refOf(a), place) && view.isOpen(c.store, a)));
const person = (store: Store, id: number) => {
  const user = store.users.find((x) => x.id === id);
  return user && { id: user.id, display_name: user.display_name };
};
/** The names of a neighbourhood and its city in every language, for searches. */
const placeNames = (place: PlaceRef) => (["en", "fa"] as const).flatMap((locale) => [placeName(place, locale), cityName(place.city_slug, locale)]);
const wanted = (c: Context) => c.query.get("query") ?? "";
/** The neighbourhood in an address such as /cities/tehran/neighborhoods/bazaar. */
const areaInPath = (c: Context) => openArea(c, { city_slug: c.params[0]!, neighborhood_slug: c.params[1]! });
const placeInBody = (c: Context): PlaceRef => ({ city_slug: text(c.body.city_slug, 100), neighborhood_slug: text(c.body.neighborhood_slug, 100) });
const openCity = (c: Context) => found(c.store.cities.find((x) => x.slug === c.params[0] && x.status === "open" && c.store.areas.some((a) => a.city_slug === x.slug)));
const placeOf = ({ city_slug, neighborhood_slug }: PlaceRef): PlaceRef => ({ city_slug, neighborhood_slug });
const visible = (c: Context, id: string) => {
  const row = found(c.store.contents.find((x) => x.id === Number(id) && x.status === "visible"));
  openArea(c, row);
  return row;
};
const page = (query: URLSearchParams) => ({ limit: Math.min(100, Math.max(1, Number(query.get("limit")) || 20)), offset: Math.max(0, Number(query.get("offset")) || 0) });
const log = (store: Store, actor: StoredUser, action: Activity["action"], target: string, place: PlaceRef | null = null) =>
  store.activity.unshift({ id: store.nextId++, actor: actor.display_name, action, target, place, created_at: new Date().toISOString() });
const safeUrl = (value: unknown): string => {
  const url = text(value, 500);
  try {
    if (["http:", "https:"].includes(new URL(url).protocol)) return url;
  } catch {}
  throw invalid();
};
const password = (value: unknown): string => {
  const bytes = typeof value === "string" ? new TextEncoder().encode(value).length : 0;
  if (bytes < 8 || bytes > 72) throw invalid();
  return value as string;
};
const email = (value: unknown): string => {
  const address = text(value, 254).toLowerCase();
  if (!/^[^\s@]+@[^\s@]+$/.test(address)) throw invalid();
  return address;
};
const newSession = (c: Context, user: StoredUser, days: number) => {
  if (c.session) c.store.sessions.delete(c.session);
  const id = crypto.randomUUID();
  c.store.sessions.set(id, { userId: user.id, days });
  return { id, days };
};
const hot = (row: StoredContent) => {
  const score = view.scoreOf(row);
  return Math.sign(score) * Math.log10(Math.max(Math.abs(score), 1)) + new Date(row.created_at).getTime() / 1000 / 45000;
};
const newContent = (c: Context, user: StoredUser, row: Pick<StoredContent, "kind" | "city_slug" | "neighborhood_slug" | "body"> & Partial<StoredContent>): StoredContent => {
  const full: StoredContent = {
    id: c.store.nextId++, author_id: user.id, parent_id: null, root_id: null, depth: 0, title: "", url: "", option_ids: [], status: "visible",
    base_score: 0, votes: new Map(), edited_at: null, created_at: new Date().toISOString(), ...row,
  };
  c.store.contents.push(full);
  return full;
};
const noteOptions = (c: Context): number[] => {
  const ids = Array.isArray(c.body.option_ids) ? (c.body.option_ids as number[]) : [];
  const active = c.store.dimensions.filter((d) => d.is_active);
  const chosen = active.map((d) => d.options.filter((o) => o.is_active && ids.includes(o.id)));
  const matched = chosen.reduce((n, o) => n + o.length, 0);
  if (matched !== ids.length || matched === 0) throw invalid();
  active.forEach((d, i) => {
    if (chosen[i]!.length > 1 || (d.is_required && chosen[i]!.length === 0)) throw invalid();
  });
  return ids;
};
const notify = (c: Context, userId: number, kind: StoredNotification["kind"], about: Partial<StoredNotification> = {}) =>
  c.store.notifications.unshift({
    id: c.store.nextId++, user_id: userId, actor_id: null, kind, read: false, created_at: new Date().toISOString(), content_id: null, place: null, text: "", ...about,
  });
const giftLimits = { min_gift: 20_000, max_gift: 50_000_000 };
const catName = (value: unknown): string => {
  const name = text(value, maxCatName);
  if (!catNamePattern.test(name)) throw invalid();
  return name;
};
const catActivities = ["sleep", "walk", "groom", "play", "guard"] as const satisfies CatActivity[];
const newCat = (c: Context, user: StoredUser, anonymous: boolean): StoredCat => {
  const breed = oneOf(c.body.breed, Object.keys(c.store.catPrices) as CatBreed[]);
  const [name, activity] = [catName(c.body.name), oneOf(c.body.activity, catActivities)];
  const area = openArea(c, placeInBody(c));
  if (view.freePlaces(c.store, view.refOf(area)) === 0) throw conflict();
  const cat: StoredCat = { id: c.store.nextId++, owner_id: user.id, breed, name, ...view.refOf(area), activity, anonymous, ends_at: null, hidden_reason: null, warned: false };
  c.store.cats.push(cat);
  return cat;
};
/** A cat of the person who is logged in, while it lives on the map. */
const ownCat = (c: Context, id: number) => found(view.liveCats(c.store).find((x) => x.id === id && x.owner_id === c.user?.id));
/** Where a reported thing is. People belong to no city. */
const reportedPlace = (store: Store, r: StoredReport): PlaceRef | null =>
  r.kind === "post" ? (store.contents.find((x) => x.id === r.target_id) ?? null) : r.kind === "cat" ? (store.cats.find((x) => x.id === r.target_id) ?? null) : null;
/** Whether an admin with this permission in these cities may see the report. Reports about people need every city. */
const inReach = (store: Store, r: StoredReport, cities: Set<string>) => {
  if (r.kind === "user") return store.users.some((u) => u.id === r.target_id) && store.cities.every((city) => cities.has(city.slug));
  const place = reportedPlace(store, r);
  return place !== null && cities.has(place.city_slug);
};
const openReports = (store: Store, cities: Set<string>) => store.reports.filter((r) => r.status === "open" && inReach(store, r, cities));
const reportedName = (store: Store, r: StoredReport): string => {
  if (r.kind === "post") return contentName(store, store.contents.find((x) => x.id === r.target_id)!);
  return r.kind === "cat" ? store.cats.find((x) => x.id === r.target_id)!.name : store.users.find((x) => x.id === r.target_id)!.display_name;
};
const addReport = (c: Context, user: StoredUser, kind: ReportKind, target: number) => {
  const reason = text(c.body.reason, 100);
  const details = text(c.body.details, 500, 0);
  if (c.store.reports.some((r) => r.kind === kind && r.target_id === target && r.reporter_id === user.id)) throw conflict();
  c.store.reports.unshift({ id: c.store.nextId++, kind, target_id: target, reporter_id: user.id, reason, details, status: "open", created_at: new Date().toISOString(), decided_by: null, decided_at: null });
  return { status: 201, body: {} };
};
const catEvent = (c: Context, cat: StoredCat, what: DonationEvent["what"], by: string | null, text = "") =>
  c.store.catEvents.push({ cat_id: cat.id, at: new Date().toISOString(), what, by, text });
const hideCat = (c: Context, user: StoredUser, cat: StoredCat, reason: string) => {
  cat.hidden_reason = reason;
  notify(c, cat.owner_id, "cat_hidden", { place: placeOf(cat), text: reason });
  catEvent(c, cat, "hidden", user.display_name, reason);
};
const banUser = (c: Context, user: StoredUser, target: StoredUser, reason: string) => {
  if (target.id === user.id || target.role === "owner" || (target.role === "admin" && user.role !== "owner")) throw notAllowed();
  if (view.activeBan(target)) throw conflict();
  const nth = target.bans.filter((b) => !b.lifted).length + 1;
  const days = c.store.settings.ban_base_days! * 2 ** (nth - 1);
  const ends = nth > c.store.settings.max_timed_bans! ? null : new Date(Date.now() + days * 86_400_000).toISOString();
  target.bans.push({ id: c.store.nextId++, reason, starts_at: new Date().toISOString(), ends_at: ends, lifted: false });
  log(c.store, user, "banned", target.display_name);
};
/** A ban stops the permissions of an admin, but they still hold them. */
const heldBy = (store: Store, user: StoredUser) => view.permissionsOf(store, { ...user, bans: [] });
const contentName = (store: Store, row: StoredContent) => row.title || store.areas.find((a) => samePlace(view.refOf(a), row))!.name;

const routes: [method: string, pattern: string, handler: Handler][] = [
  ["GET", "/health", () => ok({ status: "ok" })],

  /* Accounts */
  ["POST", "/auth/register", (c) => {
    const row = { display_name: text(c.body.display_name, 60), email: email(c.body.email), password: password(c.body.password) };
    if (c.store.users.some((u) => u.email === row.email)) throw conflict();
    const user: StoredUser = { id: c.store.nextId++, ...row, bio: "", is_verified: false, role: "user", post_karma: 0, comment_karma: 0, created_at: new Date().toISOString(), cities: [], bans: [] };
    c.store.users.push(user);
    return { ...ok(view.me(c.store, user), 201), session: newSession(c, user, 7) };
  }],
  ["POST", "/auth/login", (c) => {
    const user = c.store.users.find((u) => u.email === String(c.body.email ?? "").trim().toLowerCase() && u.password === c.body.password);
    if (!user) throw unauthenticated();
    return { ...ok(view.me(c.store, user)), session: newSession(c, user, c.body.stay_signed_in === true ? 30 : 7) };
  }],
  ["POST", "/auth/logout", (c) => {
    if (c.session) c.store.sessions.delete(c.session);
    return { status: 204, session: null };
  }],
  ["POST", "/auth/password/forgot", () => ({ status: 202 })],
  ["POST", "/auth/email/resend", () => ({ status: 202 })],
  ["POST", "/auth/password/reset", (c) => {
    password(c.body.password);
    if (c.body.token !== sampleToken) throw invalid();
    return done;
  }],
  ["POST", "/auth/email/verify", (c) => {
    if (c.body.token !== sampleToken) throw invalid();
    if (c.user) c.user.is_verified = true;
    return done;
  }],
  ["GET", "/me", (c) => ok(view.me(c.store, signedIn(c)))],
  ["PATCH", "/me", (c) => {
    const user = signedIn(c);
    const name = text(c.body.display_name, 60);
    const bio = text(c.body.bio, 500, 0);
    Object.assign(user, { display_name: name, bio });
    return ok(view.me(c.store, user));
  }],
  ["PUT", "/me/cities/:id", (c) => {
    const user = signedIn(c);
    const city = found(c.store.cities.find((x) => x.id === Number(c.params[0]) && x.status === "open"));
    const relationship = oneOf<Relationship>(c.body.relationship, ["resident", "frequent_visitor", "tourist"]);
    user.cities = [...user.cities.filter((x) => x.city_id !== city.id), { city_id: city.id, relationship }];
    return done;
  }],
  ["DELETE", "/me/cities/:id", (c) => {
    const user = signedIn(c);
    user.cities = user.cities.filter((x) => x.city_id !== Number(c.params[0]));
    return done;
  }],
  ["PUT", "/me/email", (c) => {
    const user = owns(c, c.body.password);
    const address = email(c.body.email);
    if (c.store.users.some((u) => u.email === address)) throw conflict();
    Object.assign(user, { email: address, is_verified: false });
    return done;
  }],
  ["PUT", "/me/password", (c) => {
    const user = owns(c, c.body.current);
    user.password = password(c.body.password);
    endOthers(c, user);
    return done;
  }],
  ["POST", "/me/sessions/end-others", (c) => {
    endOthers(c, signedIn(c));
    return done;
  }],
  ["POST", "/me/delete", (c) => {
    const user = owns(c, c.body.password);
    if (user.role === "owner") throw conflict();
    for (const [id, session] of c.store.sessions) if (session.userId === user.id) c.store.sessions.delete(id);
    for (const area of c.store.areas) area.ratings.delete(user.id);
    c.store.users = c.store.users.filter((u) => u !== user);
    c.store.cats = c.store.cats.filter((x) => x.owner_id !== user.id);
    c.store.applications = c.store.applications.filter((a) => a.user_id !== user.id);
    c.store.grants = c.store.grants.filter((g) => g.admin_id !== user.id);
    return { status: 204, session: null };
  }],
  ["GET", "/notifications", (c) => {
    const user = signedIn(c);
    const { limit, offset } = page(c.query);
    const rows = c.store.notifications.filter((n) => n.user_id === user.id).sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((n) => view.notification(c.store, n)), total: rows.length });
  }],
  ["POST", "/notifications/read", (c) => {
    const user = signedIn(c);
    for (const n of c.store.notifications) if (n.user_id === user.id) n.read = true;
    return done;
  }],
  ["GET", "/me/ratings", (c) => {
    const user = signedIn(c);
    return ok(c.store.areas.filter((a) => a.ratings.has(user.id)).map((a) => ({ ...view.refOf(a), rating: a.ratings.get(user.id), open: view.isOpen(c.store, a) })));
  }],
  ["POST", "/me/application", (c) => {
    const user = writer(c);
    const message = text(c.body.message, 1000);
    if (view.isAdmin(user) || view.karmaOf(user) < c.store.settings.min_karma_to_apply!) throw notAllowed();
    if (c.store.applications.some((a) => a.user_id === user.id && a.status === "pending")) throw conflict();
    c.store.applications.push({ id: c.store.nextId++, user_id: user.id, message, karma: view.karmaOf(user), status: "pending", created_at: new Date().toISOString() });
    return { status: 201, body: {} };
  }],
  ["GET", "/users/:id", (c) => ok(view.publicUser(c.store, found(c.store.users.find((u) => u.id === Number(c.params[0])))))],
  ["GET", "/users/:id/contents", (c) => {
    const { limit, offset } = page(c.query);
    const replies = oneOf(c.query.get("kind") ?? "posts", ["posts", "replies"] as const) === "replies";
    const open = view.openAreas(c.store).map(view.refOf);
    // A reply is read on the page of its first post.
    const readable = (x: StoredContent) => (x.kind === "comment") === replies && (!replies || c.store.contents.some((root) => root.id === x.root_id && root.status === "visible"));
    const rows = c.store.contents
      .filter((x) => x.author_id === Number(c.params[0]) && x.status === "visible" && readable(x) && open.some((place) => samePlace(place, x)))
      .sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((x) => view.content(c.store, x, c.user)), total: rows.length });
  }],

  /* Places */
  ["GET", "/cities", (c) => {
    const open = view.openAreas(c.store);
    return ok(c.store.cities.map((x): City => ({ ...x, open_count: open.filter((a) => a.city_slug === x.slug).length, total_count: c.store.areas.filter((a) => a.city_slug === x.slug).length })));
  }],
  ["GET", "/cities/:slug/map", (c) => {
    const city = openCity(c);
    return ok(c.store.areas.filter((a) => a.city_slug === city.slug).map((a) => ({ ...view.mapArea(c.store, a), name: a.name })));
  }],
  ["GET", "/cities/:city/neighborhoods/:slug", (c) => ok(view.detail(c.store, areaInPath(c), c.user))],
  ["PUT", "/cities/:city/neighborhoods/:slug/rating", (c) => {
    const user = writer(c);
    const area = areaInPath(c);
    const five = (key: keyof Rating) => whole(c.body[key], 1, 5);
    area.ratings.set(user.id, {
      overall: five("overall"), day_safety: five("day_safety"), night_safety: five("night_safety"), theft_risk: five("theft_risk"),
      solo_comfort: five("solo_comfort"), familiarity: whole(c.body.familiarity, 1, 3),
    });
    return ok(view.detail(c.store, area, user));
  }],
  ["DELETE", "/cities/:city/neighborhoods/:slug/rating", (c) => {
    const user = writer(c);
    const area = areaInPath(c);
    if (!area.ratings.delete(user.id)) throw notFound();
    return ok(view.detail(c.store, area, user));
  }],
  ["GET", "/safety/dimensions", (c) => ok(c.store.dimensions)],

  /* Posts */
  ["GET", "/cities/:city/neighborhoods/:slug/contents", (c) => {
    const area = areaInPath(c);
    const kind = c.query.get("kind");
    const sort = c.query.get("sort") ?? "hot";
    const { limit, offset } = page(c.query);
    const hasReplies = (id: number) => c.store.contents.some((r) => r.root_id === id && r.status === "visible");
    const rows = c.store.contents
      .filter((x) => samePlace(x, view.refOf(area)) && x.kind !== "comment" && (!kind || x.kind === kind) && (x.status === "visible" ? matches(wanted(c), x.title, x.body, person(c.store, x.author_id)?.display_name) : !wanted(c)) && (x.status === "visible" || hasReplies(x.id)))
      .sort((a, b) => (sort === "new" ? b.created_at.localeCompare(a.created_at) : sort === "top" ? view.scoreOf(b) - view.scoreOf(a) : hot(b) - hot(a)) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((x) => view.content(c.store, x, c.user)), total: rows.length });
  }],
  ["POST", "/cities/:city/neighborhoods/:slug/contents", (c) => {
    const user = writer(c);
    const area = areaInPath(c);
    const kind = oneOf(c.body.kind, ["post", "review", "tip", "note", "photo"] as const);
    const row = newContent(c, user, {
      kind,
      ...view.refOf(area),
      title: kind === "note" ? "" : text(c.body.title, 200, kind === "photo" ? 0 : 1),
      body: text(c.body.body, 10_000, 0),
      url: kind === "photo" ? safeUrl(c.body.url) : "",
      option_ids: kind === "note" ? noteOptions(c) : [],
    });
    return ok(view.content(c.store, row, user), 201);
  }],
  ["GET", "/contents/:id/thread", (c) => {
    const root = found(c.store.contents.find((x) => x.id === Number(c.params[0])));
    openArea(c, root);
    const rows = c.store.contents.filter((x) => x.root_id === root.id);
    const under = (parent: number): StoredContent[] =>
      rows.filter((x) => x.parent_id === parent).sort((a, b) => view.scoreOf(b) - view.scoreOf(a) || a.created_at.localeCompare(b.created_at)).flatMap((x) => [x, ...under(x.id)]);
    return ok(under(root.id).map((x) => view.content(c.store, x, c.user)));
  }],
  ["POST", "/contents/:id/replies", (c) => {
    const user = writer(c);
    const parent = visible(c, c.params[0]!);
    const row = newContent(c, user, { kind: "comment", ...placeOf(parent), body: text(c.body.body, 10_000), parent_id: parent.id, root_id: parent.root_id ?? parent.id, depth: parent.depth + 1 });
    const writers = new Set([parent, c.store.contents.find((x) => x.id === row.root_id)!].map((x) => x.author_id));
    writers.delete(user.id);
    for (const id of writers) notify(c, id, "reply", { actor_id: user.id, content_id: row.root_id, place: placeOf(row), text: row.body.slice(0, 140) });
    return ok(view.content(c.store, row, user), 201);
  }],
  ["GET", "/contents/:id", (c) => {
    const row = visible(c, c.params[0]!);
    if (row.kind === "comment") throw notFound();
    return ok(view.content(c.store, row, c.user));
  }],
  ["GET", "/contents/:id/neighbors", (c) => {
    const row = visible(c, c.params[0]!);
    const rows = c.store.contents
      .filter((x) => samePlace(x, row) && x.kind !== "comment" && x.status === "visible")
      .sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id - a.id);
    const at = rows.indexOf(row);
    if (at < 0) throw notFound();
    const beside = (x?: StoredContent) => (x ? { id: x.id, title: x.title, kind: x.kind as PostKind } : null);
    return ok({ previous: beside(rows[at - 1]), next: beside(rows[at + 1]) } satisfies PostNeighbors);
  }],
  ["PATCH", "/contents/:id", (c) => {
    const user = writer(c);
    const row = visible(c, c.params[0]!);
    if (row.author_id !== user.id) throw notAllowed();
    const titled = !["note", "comment"].includes(row.kind);
    const title = titled ? text(c.body.title, 200, row.kind === "photo" ? 0 : 1) : "";
    const body = text(c.body.body, 10_000, row.kind === "comment" ? 1 : 0);
    Object.assign(row, { title, body, edited_at: new Date().toISOString() });
    return ok(view.content(c.store, row, user));
  }],
  ["DELETE", "/contents/:id", (c) => {
    const user = writer(c);
    const row = visible(c, c.params[0]!);
    if (row.author_id !== user.id) throw notAllowed();
    row.status = "deleted";
    return done;
  }],
  ["PUT", "/contents/:id/vote", (c) => {
    const user = writer(c);
    const row = visible(c, c.params[0]!);
    if (row.author_id === user.id) throw notAllowed();
    const value = whole(c.body.value, -1, 1) as -1 | 0 | 1;
    const before = row.votes.get(user.id) ?? 0;
    if (value === 0) row.votes.delete(user.id);
    else row.votes.set(user.id, value);
    const author = c.store.users.find((u) => u.id === row.author_id);
    if (author) author[row.kind === "comment" ? "comment_karma" : "post_karma"] += value - before;
    return ok({ score: view.scoreOf(row), my_vote: value });
  }],
  ["POST", "/contents/:id/reports", (c) => {
    const user = writer(c);
    const row = visible(c, c.params[0]!);
    if (row.author_id === user.id) throw notAllowed();
    return addReport(c, user, "post", row.id);
  }],

  ["POST", "/cats/:id/reports", (c) => {
    const user = writer(c);
    const cat = found(c.store.cats.find((x) => x.id === Number(c.params[0]) && view.shownCats(c.store).some((one) => one.id === x.id)));
    if (cat.owner_id === user.id) throw notAllowed();
    return addReport(c, user, "cat", cat.id);
  }],
  ["POST", "/users/:id/reports", (c) => {
    const user = writer(c);
    const target = found(c.store.users.find((x) => x.id === Number(c.params[0])));
    if (target.id === user.id) throw notAllowed();
    return addReport(c, user, "user", target.id);
  }],

  /* Cats and donations */
  ["GET", "/cats/shop", (c) => {
    const homes = view.openAreas(c.store).map(view.refOf).map((place) => ({ ...place, free: view.freePlaces(c.store, place) }));
    const cats = Object.entries(c.store.catPrices).map(([breed, weekly_price]) => ({ breed: breed as CatBreed, weekly_price }));
    return ok({ cats, stays: catStays, ...giftLimits, homes } satisfies CatShop);
  }],
  ["POST", "/donations", (c) => {
    const user = writer(c);
    const kind = oneOf(c.body.kind, ["gift", "cat", "extend"] as const);
    const row: StoredDonation = {
      id: c.store.nextId++, user_id: user.id, kind, status: "pending", deleted: null, amount: 0, days: null, anonymous: c.body.anonymous === true, cat_id: null, created_at: new Date().toISOString(),
    };
    if (kind === "gift") row.amount = whole(c.body.amount, giftLimits.min_gift, giftLimits.max_gift);
    else {
      const stay = catStays.find((s) => s.days === c.body.days);
      if (!stay) throw invalid();
      const cat = kind === "extend" ? ownCat(c, Number(c.body.cat_id)) : newCat(c, user, row.anonymous);
      Object.assign(row, { cat_id: cat.id, days: stay.days, amount: c.store.catPrices[cat.breed] * stay.weeks_paid, anonymous: cat.anonymous });
    }
    c.store.donations.push(row);
    return ok({ id: row.id, pay_url: `/cats/pay/${row.id}` }, 201);
  }],
  ["GET", "/cities/:slug/cats", (c) => {
    const city = openCity(c);
    return ok(view.shownCats(c.store).filter((x) => x.city_slug === city.slug));
  }],
  ["GET", "/cats/friends", (c) => ok(view.friends(c.store))],
  ["GET", "/me/donations", (c) => {
    const user = signedIn(c);
    const { limit, offset } = page(c.query);
    const rows = c.store.donations.filter((d) => d.user_id === user.id).sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((d) => view.donation(c.store, d)), total: rows.length });
  }],
  ["GET", "/me/cats", (c) => {
    const user = signedIn(c);
    const rows = c.store.cats.filter((x) => x.owner_id === user.id && x.ends_at !== null);
    return ok(rows.sort((a, b) => b.ends_at!.localeCompare(a.ends_at!)).map((x) => view.myCat(c.store, x)));
  }],
  ["PATCH", "/cats/:id", (c) => {
    writer(c);
    const cat = ownCat(c, Number(c.params[0]));
    const name = catName(c.body.name);
    const activity = oneOf(c.body.activity, catActivities);
    const place = placeInBody(c);
    if (typeof c.body.anonymous !== "boolean") throw invalid();
    if (!samePlace(place, cat)) {
      openArea(c, place);
      if (view.freePlaces(c.store, place) === 0) throw conflict();
    }
    Object.assign(cat, { name, activity, ...place, anonymous: c.body.anonymous });
    return ok(view.myCat(c.store, cat));
  }],
  ["GET", "/donations/:id", (c) => {
    const user = signedIn(c);
    return ok(view.donation(c.store, found(c.store.donations.find((d) => d.id === Number(c.params[0]) && d.user_id === user.id))));
  }],
  // Stands in for the payment provider. The Go server hears from the real one instead.
  ["POST", "/sample/payments/:id", (c) => {
    const user = signedIn(c);
    const row = found(c.store.donations.find((d) => d.id === Number(c.params[0]) && d.user_id === user.id));
    if (row.status !== "pending") throw conflict();
    row.status = oneOf(c.body.result, ["paid", "cancelled", "failed"] as const);
    const cat = c.store.cats.find((x) => x.id === row.cat_id);
    if (cat && row.status === "paid") {
      const from = Math.max(Date.now(), cat.ends_at ? new Date(cat.ends_at).getTime() : 0);
      Object.assign(cat, { ends_at: new Date(from + row.days! * 86_400_000).toISOString(), warned: false });
    }
    return done;
  }],

  /* Admin: places */
  ["GET", "/admin/me", (c) => ok(view.me(c.store, admin(c)))],
  ["GET", "/admin/cities/:city/neighborhoods", (c) => {
    admin(c, "neighborhoods.manage", c.params[0]);
    return ok(c.store.areas.filter((a) => a.city_slug === c.params[0]).map((a) => ({ id: a.id, slug: a.slug, name: a.name, status: a.status, score: a.base.count || a.ratings.size ? view.score(c.store, a) : null })));
  }],
  ["PATCH", "/admin/cities/:city/neighborhoods", (c) => {
    const user = admin(c, "neighborhoods.manage", c.params[0]);
    const status = oneOf<PlaceStatus>(c.body.status, ["open", "locked"]);
    const ids = Array.isArray(c.body.ids) ? (c.body.ids as number[]) : [];
    const rows = c.store.areas.filter((a) => a.city_slug === c.params[0] && ids.includes(a.id));
    if (!rows.length || rows.length !== new Set(ids).size) throw invalid();
    rows.forEach((a) => (a.status = status));
    log(c.store, user, status === "open" ? "opened" : "locked", rows.length === 1 ? rows[0]!.name : `${rows.length}`, rows.length === 1 ? view.refOf(rows[0]!) : null);
    return done;
  }],
  ["POST", "/admin/cities/:city/neighborhoods", (c) => {
    const user = admin(c, "neighborhoods.manage", c.params[0]);
    const city = found(c.store.cities.find((x) => x.slug === c.params[0]));
    const status = oneOf<PlaceStatus>(c.body.status || "locked", ["open", "locked"]);
    const wanted = Array.isArray(c.body.neighborhoods) ? (c.body.neighborhoods as Record<string, unknown>[]) : [];
    if (!wanted.length || wanted.length > 500) throw invalid();
    const rows = wanted.map((one) => ({ name: text(one.name, 100), slug: slugOf(one.slug) }));
    const before = c.store.areas.filter((a) => a.city_slug === city.slug);
    const twice = (key: "name" | "slug") => new Set(rows.map((row) => row[key])).size < rows.length || rows.some((row) => before.some((a) => a[key] === row[key]));
    if (twice("name") || twice("slug")) throw conflict();
    const added = rows.map((row): StoredArea => ({ id: c.store.nextId++, city_slug: city.slug, ...row, status, base: { count: 0, mean: { overall: 0, day_safety: 0, night_safety: 0, theft_risk: 0, solo_comfort: 0, familiarity: 0 } }, ratings: new Map() }));
    c.store.areas.push(...added);
    log(c.store, user, "added", added.length === 1 ? added[0]!.name : `${added.length}`, added.length === 1 ? view.refOf(added[0]!) : null);
    return ok(added.map((a) => ({ id: a.id, slug: a.slug, name: a.name, status, score: null })), 201);
  }],
  ["PATCH", "/admin/cities/:city/neighborhoods/:id", (c) => {
    const [user, area] = [admin(c, "neighborhoods.manage", c.params[0]), ownArea(c)];
    const name = text(c.body.name, 100);
    if (c.store.areas.some((a) => a !== area && a.city_slug === area.city_slug && a.name === name)) throw conflict();
    area.name = name;
    log(c.store, user, "renamed_place", name, view.refOf(area));
    return done;
  }],
  ["DELETE", "/admin/cities/:city/neighborhoods/:id", (c) => {
    const [user, area] = [admin(c, "neighborhoods.manage", c.params[0]), ownArea(c)];
    const here = (place: PlaceRef) => samePlace(place, view.refOf(area));
    if (area.base.count || area.ratings.size || c.store.contents.some(here) || c.store.cats.some(here)) throw conflict();
    c.store.areas.splice(c.store.areas.indexOf(area), 1);
    log(c.store, user, "deleted", area.name);
    return done;
  }],
  ["POST", "/admin/cities", (c) => {
    const user = admin(c, "cities.manage");
    const name = text(c.body.name, 100);
    const slug = slugOf(c.body.slug);
    if (c.store.cities.some((x) => x.slug === slug || x.name === name)) throw conflict();
    c.store.cities.push({ id: c.store.nextId++, name, slug, status: "locked" });
    log(c.store, user, "added", name);
    return { status: 201, body: {} };
  }],
  ["PATCH", "/admin/cities/:id", (c) => {
    const user = admin(c, "cities.manage");
    const city = found(c.store.cities.find((x) => x.id === Number(c.params[0])));
    if (c.body.name === undefined && c.body.status === undefined) throw invalid();
    const name = c.body.name === undefined ? city.name : text(c.body.name, 100);
    const status = oneOf<PlaceStatus>(c.body.status ?? city.status, ["open", "locked"]);
    if (c.body.status === "open" && !c.store.areas.some((a) => a.city_slug === city.slug)) throw conflict();
    if (c.store.cities.some((x) => x !== city && x.name === name)) throw conflict();
    Object.assign(city, { name, status });
    if (c.body.name !== undefined) log(c.store, user, "renamed_place", name);
    if (c.body.status !== undefined) log(c.store, user, status === "open" ? "opened" : "locked", name);
    return done;
  }],
  ["DELETE", "/admin/cities/:id", (c) => {
    const user = admin(c, "cities.manage");
    const city = found(c.store.cities.find((x) => x.id === Number(c.params[0])));
    if (c.store.areas.some((a) => a.city_slug === city.slug) || c.store.grants.some((grant) => grant.city_id === city.id)) throw conflict();
    c.store.cities.splice(c.store.cities.indexOf(city), 1);
    log(c.store, user, "deleted", city.name);
    return done;
  }],

  /* Admin: moderation */
  ["GET", "/admin/stats", (c) => {
    const cities = view.citiesFor(c.store, admin(c, "stats.view"), "stats.view");
    return ok({
      open_reports: openReports(c.store, cities).length,
      pending_applications: c.store.applications.filter((a) => a.status === "pending").length,
      open_neighborhoods: c.store.areas.filter((a) => a.status === "open" && cities.has(a.city_slug)).length,
      banned_users: c.store.users.filter((u) => view.activeBan(u)).length,
    });
  }],
  ["GET", "/admin/activity", (c) => {
    const cities = view.citiesFor(c.store, admin(c, "stats.view"), "stats.view");
    return ok(c.store.activity.filter((item) => !item.place || cities.has(item.place.city_slug)).slice(0, 8));
  }],
  ["GET", "/admin/reports", (c) => {
    const cities = view.citiesFor(c.store, admin(c, "reports.review"), "reports.review");
    const [kind, open] = [c.query.get("kind"), c.query.get("status") !== "decided"];
    const { limit, offset } = page(c.query);
    const rows = c.store.reports
      .filter((r) => (r.status === "open") === open && (!kind || r.kind === kind) && inReach(c.store, r, cities))
      .filter((r) => {
        const row = r.kind === "post" ? c.store.contents.find((x) => x.id === r.target_id) : undefined;
        const place = reportedPlace(c.store, r);
        return matches(wanted(c), reportedName(c.store, r), row?.body, r.reason, r.details, person(c.store, r.reporter_id)?.display_name, ...(place ? placeNames(place) : []));
      })
      .sort((a, b) => (open ? b.created_at.localeCompare(a.created_at) : b.decided_at!.localeCompare(a.decided_at!)) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((r) => view.report(c.store, r)), total: rows.length });
  }],
  ["POST", "/admin/reports/:id/resolve", (c) => {
    const cities = view.citiesFor(c.store, admin(c, "reports.review"), "reports.review");
    const report = found(c.store.reports.find((r) => r.id === Number(c.params[0])));
    const user = admin(c, "reports.review");
    if (!inReach(c.store, report, cities)) throw notAllowed();
    if (typeof c.body.upheld !== "boolean") throw invalid();
    const status = c.body.upheld ? "upheld" : "dismissed";
    // Admins can change their mind, but the same answer twice does nothing.
    if (report.status === status) throw conflict();
    const before = report.status;
    const name = reportedName(c.store, report);
    if (report.kind === "post") {
      const row = c.store.contents.find((x) => x.id === report.target_id)!;
      if (c.body.upheld) {
        if (row.status === "visible") notify(c, row.author_id, "post_removed", { content_id: row.id, place: placeOf(row), text: report.reason });
        if (row.status !== "deleted") row.status = "removed";
      } else if (before === "upheld" && row.status === "removed") row.status = "visible";
    } else if (report.kind === "cat") {
      const cat = c.store.cats.find((x) => x.id === report.target_id)!;
      if (c.body.upheld) {
        if (cat.hidden_reason === null) hideCat(c, user, cat, report.reason);
      } else if (before === "upheld" && cat.hidden_reason !== null) {
        cat.hidden_reason = null;
        catEvent(c, cat, "shown", user.display_name);
      }
    } else {
      const target = c.store.users.find((x) => x.id === report.target_id)!;
      const ban = view.activeBan(target);
      if (c.body.upheld) {
        admin(c, "users.ban");
        if (!ban) banUser(c, user, target, report.reason);
      } else if (before === "upheld" && ban) {
        admin(c, "users.ban");
        target.bans.find((b) => b.id === ban.id)!.lifted = true;
      }
    }
    // The other open reports about the same thing are answered by this too. A new decision changes only this one.
    const answered = c.body.upheld ? c.store.reports.filter((r) => r === report || (r.kind === report.kind && r.target_id === report.target_id && r.status === "open")) : [report];
    for (const one of answered) {
      Object.assign(one, { status, decided_by: user.display_name, decided_at: new Date().toISOString() });
      notify(c, one.reporter_id, `report_${status}`, { place: reportedPlace(c.store, one) && placeOf(reportedPlace(c.store, one)!), text: name });
    }
    // A ban has its own entry already.
    if (!c.body.upheld || report.kind !== "user") log(c.store, user, c.body.upheld ? (report.kind === "cat" ? "hidden" : "removed") : "dismissed", name);
    return done;
  }],
  ["GET", "/admin/contents", (c) => {
    const user = admin(c, "content.moderate");
    const cities = view.citiesFor(c.store, user, "content.moderate");
    const [kind, status, city] = [c.query.get("kind"), c.query.get("status"), c.query.get("city")];
    const { limit, offset } = page(c.query);
    const rows = c.store.contents
      .filter((x) => x.status !== "deleted" && cities.has(x.city_slug) && (!kind || x.kind === kind) && (!status || x.status === status) && (!city || x.city_slug === city))
      .filter((x) => matches(wanted(c), x.title, x.body, person(c.store, x.author_id)?.display_name, ...placeNames(x)))
      .sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((x) => view.fullContent(c.store, x, user)), total: rows.length });
  }],
  ["PATCH", "/admin/contents/:id", (c) => {
    admin(c, "content.moderate");
    const row = found(c.store.contents.find((x) => x.id === Number(c.params[0]) && x.status !== "deleted"));
    const user = admin(c, "content.moderate", row.city_slug);
    const reason = text(c.body.reason, 300);
    if (typeof c.body.removed !== "boolean") throw invalid();
    if ((row.status === "removed") === c.body.removed) throw conflict();
    row.status = c.body.removed ? "removed" : "visible";
    if (c.body.removed) notify(c, row.author_id, "post_removed", { content_id: row.id, place: placeOf(row), text: reason });
    log(c.store, user, c.body.removed ? "removed" : "restored", contentName(c.store, row));
    return ok(view.content(c.store, row, user));
  }],
  ["GET", "/admin/users", (c) => {
    admin(c, "users.view");
    const { limit, offset } = page(c.query);
    const status = c.query.has("status") ? oneOf(c.query.get("status"), ["banned", "admins"]) : null;
    const rows = c.store.users.filter((u) => matches(wanted(c), u.display_name) && (status === null || (status === "banned" ? view.activeBan(u) !== null : view.isAdmin(u))));
    return ok({ items: rows.slice(offset, offset + limit).map((u) => view.adminUser(c.store, u)), total: rows.length });
  }],
  ["POST", "/admin/users/:id/ban", (c) => {
    const user = admin(c, "users.ban");
    const target = found(c.store.users.find((u) => u.id === Number(c.params[0])));
    banUser(c, user, target, text(c.body.reason, 300));
    return ok(view.adminUser(c.store, target), 201);
  }],
  ["DELETE", "/admin/users/:id/ban", (c) => {
    const user = admin(c, "users.ban");
    const target = found(c.store.users.find((u) => u.id === Number(c.params[0])));
    if (target.role === "admin" && user.role !== "owner") throw notAllowed();
    const active = view.activeBan(target);
    if (!active) throw notFound();
    target.bans.find((b) => b.id === active.id)!.lifted = true;
    log(c.store, user, "unbanned", target.display_name);
    return ok(view.adminUser(c.store, target));
  }],

  /* Admin: cats */
  ["GET", "/admin/cats", (c) => {
    admin(c, "donations.manage");
    const { limit, offset } = page(c.query);
    const rows = c.store.cats.filter((x) => x.ends_at !== null && matches(wanted(c), x.name, person(c.store, x.owner_id)?.display_name, ...placeNames(x))).sort((a, b) => b.ends_at!.localeCompare(a.ends_at!) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((x) => view.adminCat(c.store, x)), total: rows.length });
  }],
  ["GET", "/admin/income", (c) => {
    admin(c, "donations.manage");
    return ok(view.income(c.store));
  }],
  ["GET", "/admin/donations", (c) => {
    admin(c, "donations.manage");
    const status = c.query.get("status");
    const { limit, offset } = page(c.query);
    const rows = c.store.donations
      .filter((d) => !status || (status === "deleted" ? d.deleted !== null : d.status === status && d.deleted === null))
      .filter((d) => {
        const cat = c.store.cats.find((x) => x.id === d.cat_id);
        return matches(wanted(c), String(d.id), person(c.store, d.user_id)?.display_name, cat?.name, ...(cat ? placeNames(cat) : []));
      })
      .sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id - a.id);
    return ok({ items: rows.slice(offset, offset + limit).map((d) => view.adminDonation(c.store, d)), total: rows.length });
  }],
  ["GET", "/admin/donations/:id", (c) => {
    admin(c, "donations.manage");
    return ok(view.adminDonationDetail(c.store, found(c.store.donations.find((d) => d.id === Number(c.params[0])))));
  }],
  ["POST", "/admin/donations/:id/delete", (c) => {
    const user = admin(c, "donations.manage");
    const row = found(c.store.donations.find((d) => d.id === Number(c.params[0])));
    const reason = text(c.body.reason, 300);
    if (row.deleted) throw conflict();
    const now = new Date().toISOString();
    row.deleted = { reason, by: user.display_name, at: now };
    const cat = c.store.cats.find((x) => x.id === row.cat_id);
    if (cat?.ends_at && row.status === "paid") {
      // Without the first payment the cat has to go. Without a later one it only loses those days.
      const left = row.kind === "cat" ? now : new Date(new Date(cat.ends_at).getTime() - row.days! * 86_400_000).toISOString();
      if (cat.ends_at > left) cat.ends_at = left;
    }
    notify(c, row.user_id, "donation_deleted", { place: cat ? placeOf(cat) : null, text: reason });
    log(c.store, user, "deleted_donation", String(row.id));
    return ok(view.adminDonationDetail(c.store, row));
  }],
  ["PATCH", "/admin/cats/:id", (c) => {
    const user = admin(c, "donations.manage");
    const cat = found(c.store.cats.find((x) => x.id === Number(c.params[0]) && x.ends_at !== null));
    if (c.body.name !== undefined) {
      if (!view.liveCats(c.store).includes(cat)) throw notFound();
      const name = catName(c.body.name);
      const activity = oneOf(c.body.activity ?? cat.activity, catActivities);
      const place = c.body.city_slug === undefined ? placeOf(cat) : placeInBody(c);
      const ends = c.body.ends_at === undefined ? cat.ends_at! : text(c.body.ends_at, 30);
      const time = new Date(ends).getTime();
      if (!(time > 0) || (ends !== cat.ends_at && (time <= Date.now() || time > Date.now() + 730 * 86_400_000))) throw invalid();
      if (!samePlace(place, cat)) {
        openArea(c, place);
        if (view.freePlaces(c.store, place) === 0) throw conflict();
      }
      Object.assign(cat, { name, activity, ...place, ends_at: new Date(time).toISOString() });
      catEvent(c, cat, "changed", user.display_name, name);
      notify(c, cat.owner_id, "cat_changed", { place, text: name });
      log(c.store, user, "changed", name);
    }
    if (c.body.hidden === true) {
      if (cat.hidden_reason !== null) throw conflict();
      hideCat(c, user, cat, text(c.body.reason, 300));
      log(c.store, user, "hidden", cat.name);
    } else if (c.body.hidden === false) {
      if (cat.hidden_reason === null) throw conflict();
      cat.hidden_reason = null;
      catEvent(c, cat, "shown", user.display_name);
      log(c.store, user, "shown", cat.name);
    }
    return ok(view.adminCat(c.store, cat));
  }],
  ["PUT", "/admin/cats/prices/:breed", (c) => {
    admin(c, "donations.manage");
    const breed = oneOf(c.params[0], Object.keys(c.store.catPrices) as CatBreed[]);
    c.store.catPrices[breed] = whole(c.body.weekly_price, 1000, giftLimits.max_gift);
    return done;
  }],

  /* Admin: team and settings */
  ["GET", "/admin/applications", (c) => {
    if (admin(c).role !== "owner") throw notAllowed();
    return ok(
      c.store.applications.filter((a) => a.status === "pending").map((a) => ({
        id: a.id, message: a.message, karma_at_apply: a.karma, created_at: a.created_at, user: view.publicUser(c.store, c.store.users.find((u) => u.id === a.user_id)!),
      })),
    );
  }],
  ["POST", "/admin/applications/:id/decide", (c) => {
    if (admin(c).role !== "owner") throw notAllowed();
    const application = found(c.store.applications.find((a) => a.id === Number(c.params[0])));
    if (application.status !== "pending") throw conflict();
    if (typeof c.body.approve !== "boolean") throw invalid();
    application.status = c.body.approve ? "approved" : "rejected";
    if (c.body.approve) c.store.users.find((u) => u.id === application.user_id)!.role = "admin";
    notify(c, application.user_id, c.body.approve ? "application_approved" : "application_rejected");
    return done;
  }],
  ["GET", "/admin/team", (c) => {
    admin(c, "admins.manage");
    return ok(c.store.users.filter(view.isAdmin).map((u) => ({ ...view.adminUser(c.store, u), permissions: heldBy(c.store, u) })));
  }],
  ["DELETE", "/admin/team/:id", (c) => {
    const user = admin(c, "admins.manage");
    const target = found(c.store.users.find((u) => u.id === Number(c.params[0])));
    if (target.id === user.id || target.role !== "admin") throw notAllowed();
    const mine = view.permissionsOf(c.store, user);
    if (!heldBy(c.store, target).every(({ key, city_id }) => mine.some((p) => p.key === key && (p.city_id === null || p.city_id === city_id)))) throw notAllowed();
    c.store.grants = c.store.grants.filter((g) => g.admin_id !== target.id);
    target.role = "user";
    log(c.store, user, "removed_admin", target.display_name);
    return done;
  }],
  ["POST", "/admin/team/:id/grants", (c) => {
    const user = admin(c, "admins.manage");
    const target = found(c.store.users.find((u) => u.id === Number(c.params[0]) && view.isAdmin(u)));
    const key = oneOf(c.body.key, view.everyPermission);
    const city = c.body.city_id === null || c.body.city_id === undefined ? null : found(c.store.cities.find((x) => x.id === c.body.city_id)).id;
    const scoped: PermissionKey[] = ["neighborhoods.manage", "content.moderate", "reports.review", "stats.view"];
    if (city !== null && !scoped.includes(key)) throw invalid();
    if (target.id === user.id || target.role === "owner") throw notAllowed();
    if (!view.permissionsOf(c.store, user).some((p) => p.key === key && (p.city_id === null || p.city_id === city))) throw notAllowed();
    if (c.store.grants.some((g) => g.admin_id === target.id && g.key === key && g.city_id === city)) throw conflict();
    c.store.grants.push({ id: c.store.nextId++, admin_id: target.id, key, city_id: city });
    return { status: 201, body: {} };
  }],
  ["DELETE", "/admin/grants/:id", (c) => {
    const user = admin(c, "admins.manage");
    const grant = found(c.store.grants.find((g) => g.id === Number(c.params[0])));
    if (grant.admin_id === user.id) throw notAllowed();
    if (!view.permissionsOf(c.store, user).some((p) => p.key === grant.key && (p.city_id === null || p.city_id === grant.city_id))) throw notAllowed();
    c.store.grants = c.store.grants.filter((g) => g !== grant);
    return done;
  }],
  ["PATCH", "/admin/safety/dimensions/:id", (c) => {
    admin(c, "safety.manage");
    const row = found(c.store.dimensions.find((d) => d.id === Number(c.params[0])));
    if (c.body.label !== undefined) row.label = text(c.body.label, 60);
    if (typeof c.body.is_active === "boolean") row.is_active = c.body.is_active;
    if (typeof c.body.is_required === "boolean") row.is_required = c.body.is_required;
    return done;
  }],
  ["POST", "/admin/safety/dimensions/:id/options", (c) => {
    admin(c, "safety.manage");
    const row = found(c.store.dimensions.find((d) => d.id === Number(c.params[0])));
    const label = text(c.body.label, 60);
    if (row.options.some((o) => o.label === label)) throw conflict();
    const id = c.store.nextId++;
    row.options.push({ id, dimension_id: row.id, key: `option_${id}`, label, is_active: true, sort_order: row.options.length + 1 });
    return { status: 201, body: {} };
  }],
  ["PATCH", "/admin/safety/options/:id", (c) => {
    admin(c, "safety.manage");
    const row = found(c.store.dimensions.flatMap((d) => d.options).find((o) => o.id === Number(c.params[0])));
    if (c.body.label !== undefined) row.label = text(c.body.label, 60);
    if (typeof c.body.is_active === "boolean") row.is_active = c.body.is_active;
    return done;
  }],
  ["GET", "/admin/settings", (c) => {
    admin(c, "settings.manage");
    return ok(Object.entries(c.store.settings).map(([key, value]) => ({ key, value })));
  }],
  ["PUT", "/admin/settings/:key", (c) => {
    admin(c, "settings.manage");
    const value = c.body.value;
    found(settingRules[c.params[0]!]);
    if (typeof value !== "number" || !settingAllows(c.params[0]!, value)) throw invalid();
    c.store.settings[c.params[0]!] = value;
    return done;
  }],
];

const compiled = routes.map(([method, pattern, handler]) => ({ method, handler, regex: new RegExp(`^${pattern.replace(/:\w+/g, "([^/]+)")}$`) }));

/** Answers one request the way the Go API is planned to. */
export function handleSample(request: SampleRequest): SampleResponse {
  const store = getStore(request.store);
  const userId = request.session ? store.sessions.get(request.session)?.userId : undefined;
  const user = store.users.find((u) => u.id === userId);
  for (const route of compiled) {
    const match = route.method === request.method && route.regex.exec(request.path);
    if (!match) continue;
    try {
      return route.handler({ store, user, body: request.body ?? {}, query: request.query ?? new URLSearchParams(), session: request.session, params: match.slice(1).map(decodeURIComponent) });
    } catch (error) {
      if (error instanceof Refusal) return { status: error.status, body: { error: { code: error.code, message: error.code } } };
      throw error;
    }
  }
  return { status: 404, body: { error: { code: "not_found", message: "not_found" } } };
}
