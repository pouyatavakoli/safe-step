import { samePlace } from "@/features/cities/cities";
import type { AdminDonation, AdminDonationDetail, DonationEvent, Report, PlaceRef, AdminCat, AdminUser, CatFriends, Income, MyCat, Ban, Content, MapArea, Me, NeighborhoodDetail, Notification, Permission, PermissionKey, PublicUser, SafetyLine, Score, Cat, Donation } from "@/lib/types";
import type { Store, StoredArea, StoredContent, StoredNotification, StoredUser, StoredCat, StoredDonation, StoredReport } from "./store";

export const everyPermission: PermissionKey[] = [
  "neighborhoods.manage", "content.moderate", "reports.review", "stats.view", "cities.manage",
  "users.view", "users.ban", "safety.manage", "settings.manage", "donations.manage", "admins.manage",
];

const round = (n: number) => Math.round(n * 100) / 100;
export const isAdmin = (u: StoredUser) => u.role !== "user";
export const karmaOf = (u: StoredUser) => u.post_karma + u.comment_karma;

export function activeBan(u: StoredUser): Ban | null {
  const ban = u.bans.find((b) => !b.lifted && (b.ends_at === null || new Date(b.ends_at) > new Date()));
  return ban ? { id: ban.id, reason: ban.reason, starts_at: ban.starts_at, ends_at: ban.ends_at } : null;
}

export function permissionsOf(store: Store, u: StoredUser): Permission[] {
  if (u.role === "user" || activeBan(u)) return [];
  if (u.role === "owner") return everyPermission.map((key, i) => ({ id: -1 - i, key, city_id: null, city_slug: null }));
  const slugOf = (id: number | null) => store.cities.find((city) => city.id === id)?.slug ?? null;
  return store.grants.filter((g) => g.admin_id === u.id).map(({ id, key, city_id }) => ({ id, key, city_id, city_slug: slugOf(city_id) }));
}

/** The cities where somebody may do this. */
export const citiesFor = (store: Store, u: StoredUser, key: PermissionKey) => {
  const grants = permissionsOf(store, u).filter((p) => p.key === key);
  return new Set(store.cities.filter((city) => grants.some((p) => p.city_id === null || p.city_id === city.id)).map((city) => city.slug));
};

export const refOf = (a: StoredArea): PlaceRef => ({ city_slug: a.city_slug, neighborhood_slug: a.slug });
export const isOpen = (store: Store, a: StoredArea) => a.status === "open" && store.cities.some((city) => city.slug === a.city_slug && city.status === "open");
export const openAreas = (store: Store) => store.areas.filter((a) => isOpen(store, a));

export function publicUser(store: Store, u: StoredUser): PublicUser {
  return {
    id: u.id,
    display_name: u.display_name,
    bio: u.bio,
    post_karma: u.post_karma,
    comment_karma: u.comment_karma,
    contribution_count: store.contents.filter((c) => c.author_id === u.id && c.status === "visible").length,
    created_at: u.created_at,
  };
}

export const adminUser = (store: Store, u: StoredUser): AdminUser => ({ ...publicUser(store, u), role: u.role, ban: activeBan(u) });

/** Trust, from docs/RULES.md. */
function trust(store: Store, u: StoredUser): number {
  const age = (Date.now() - new Date(u.created_at).getTime()) / 86_400_000;
  const mine = store.contents.filter((c) => c.author_id === u.id);
  const visible = mine.filter((c) => c.status === "visible").length;
  const removed = mine.filter((c) => c.status === "removed").length;
  const value =
    1 + 0.5 * Math.min(age / 365, 1) + (u.is_verified ? 0.5 : 0) + Math.min(Math.log10(1 + Math.max(karmaOf(u), 0)) / 3, 1) +
    0.25 * Math.min(visible / 20, 1) - Math.min(0.25 * removed, 1);
  return round(Math.min(store.settings.trust_max!, Math.max(0.25, value)));
}

export function me(store: Store, u: StoredUser): Me {
  warnLeaving(store, u);
  return {
    ...publicUser(store, u),
    email: u.email,
    is_verified: u.is_verified,
    role: u.role,
    permissions: permissionsOf(store, u),
    trust_score: trust(store, u),
    ban: activeBan(u),
    cities: u.cities,
    unread_count: store.notifications.filter((n) => n.user_id === u.id && !n.read).length,
    karma_to_apply: store.settings.min_karma_to_apply!,
    application: store.applications.findLast((a) => a.user_id === u.id)?.status ?? null,
  };
}

export function score(store: Store, area: StoredArea): Score {
  const mine = [...area.ratings.values()];
  const count = area.base.count + mine.length;
  const mean = (key: keyof StoredArea["base"]["mean"]) => (area.base.mean[key] * area.base.count + mine.reduce((sum, r) => sum + r[key], 0)) / count;
  const enough = count >= store.settings.min_ratings!;
  return {
    overall: enough ? round(mean("overall")) : null,
    day: enough ? round(mean("day_safety")) : null,
    night: enough ? round(mean("night_safety")) : null,
    theft_safety: enough ? round(6 - mean("theft_risk")) : null,
    solo_comfort: enough ? round(mean("solo_comfort")) : null,
    confidence: round(count / (count + 10)),
    rating_count: count,
  };
}

/** Visitors get no score at all below the minimum number of ratings, like from the Go server. */
export function mapArea(store: Store, a: StoredArea): MapArea {
  const full = a.status === "open" ? score(store, a) : null;
  return { id: a.id, slug: a.slug, status: a.status, score: full?.overall == null ? null : full };
}

export const scoreOf = (c: StoredContent) => c.base_score + [...c.votes.values()].reduce<number>((sum, v) => sum + v, 0);

export function content(store: Store, c: StoredContent, viewer?: StoredUser): Content {
  const hidden = c.status !== "visible";
  const author = store.users.find((u) => u.id === c.author_id);
  return {
    id: c.id,
    kind: c.kind,
    author: hidden || !author ? null : { id: author.id, display_name: author.display_name },
    city_slug: c.city_slug,
    neighborhood_slug: c.neighborhood_slug,
    parent_id: c.parent_id,
    root_id: c.root_id,
    depth: c.depth,
    title: hidden ? "" : c.title,
    body: hidden ? "" : c.body,
    url: hidden ? "" : c.url,
    option_ids: hidden ? [] : c.option_ids,
    status: c.status,
    score: scoreOf(c),
    my_vote: (viewer && c.votes.get(viewer.id)) || 0,
    reply_count: store.contents.filter((r) => (c.kind === "comment" ? r.parent_id : r.root_id) === c.id && r.status === "visible").length,
    edited_at: c.edited_at,
    created_at: c.created_at,
  };
}

/** For admins, who also read what they removed. What the writer deleted is gone. */
export function fullContent(store: Store, c: StoredContent, viewer?: StoredUser): Content {
  const row = content(store, c, viewer);
  return c.status === "removed" ? { ...row, title: c.title, body: c.body, url: c.url, option_ids: c.option_ids, author: person(store, c.author_id) } : row;
}

/** Groups notes by their exact choices, as docs/RULES.md describes. */
function safety(store: Store, place: PlaceRef): SafetyLine[] {
  const groups = new Map<string, StoredContent[]>();
  for (const c of store.contents) {
    if (!samePlace(c, place) || c.kind !== "note" || c.status !== "visible") continue;
    const key = [...c.option_ids].sort((a, b) => a - b).join();
    groups.set(key, [...(groups.get(key) ?? []), c]);
  }
  return [...groups.values()]
    .map((notes) => {
      const supporters = notes.reduce((n, c) => n + 1 + Math.max(0, Math.round(c.base_score / 4)) + [...c.votes.values()].filter((v) => v === 1).length, 0);
      const opposers = notes.reduce((n, c) => n + [...c.votes.values()].filter((v) => v === -1).length, 0);
      return { option_ids: notes[0]!.option_ids, supporters, opposers, confirmed: supporters - opposers >= store.settings.min_confirmations! };
    })
    .sort((a, b) => Number(b.confirmed) - Number(a.confirmed) || b.supporters - a.supporters);
}

export const detail = (store: Store, a: StoredArea, viewer?: StoredUser): NeighborhoodDetail => ({
  ...mapArea(store, a),
  name: a.name,
  city_slug: a.city_slug,
  safety: safety(store, refOf(a)),
  my_rating: (viewer && a.ratings.get(viewer.id)) || null,
});

/** The first 80 characters, cut at a whole word. Only a single word that is longer than that is cut inside. */
function startOf(body: string): string {
  const letters = [...body];
  if (letters.length <= 80) return body;
  const words = letters.slice(0, 81).join("").replace(/\s+\S*$/, "");
  return `${[...words].slice(0, 80).join("")}…`;
}

/** Enough for the writer to know which post it was. */
function removedPost(store: Store, id: number | null): Notification["post"] {
  const row = store.contents.find((c) => c.id === id && c.status !== "deleted");
  return row ? { kind: row.kind, text: row.title || startOf(row.body) } : null;
}

export function notification(store: Store, { id, kind, read, created_at, content_id, place, text, actor_id }: StoredNotification): Notification {
  const actor = store.users.find((u) => u.id === actor_id);
  return { id, kind, read, created_at, content_id, place, text, actor: actor ? { id: actor.id, display_name: actor.display_name } : null, post: kind === "post_removed" ? removedPost(store, content_id) : null };
}

/** Cats whose time has not ended. Hidden ones keep their place. */
export const liveCats = (store: Store) => store.cats.filter((x) => x.ends_at !== null && new Date(x.ends_at) > new Date());

/** Cats that everyone can see: those in open neighbourhoods that no admin has hidden. */
export function shownCats(store: Store): Cat[] {
  const open = openAreas(store).map(refOf);
  return liveCats(store).filter((x) => x.hidden_reason === null && open.some((place) => samePlace(place, x))).map((x) => cat(store, x));
}

const person = (store: Store, id: number) => {
  const u = store.users.find((x) => x.id === id);
  return u ? { id: u.id, display_name: u.display_name } : null;
};

export const cat = (store: Store, { id, breed, name, city_slug, neighborhood_slug, activity, ends_at, anonymous, owner_id }: StoredCat): Cat => ({
  id, breed, name, city_slug, neighborhood_slug, activity, ends_at, owner: anonymous ? null : person(store, owner_id),
});

export const myCat = (store: Store, x: StoredCat): MyCat => ({ ...cat(store, x), anonymous: x.anonymous, hidden_reason: x.hidden_reason });

export const adminCat = (store: Store, x: StoredCat): AdminCat => ({
  ...myCat(store, x),
  owner: person(store, x.owner_id),
  paid: store.donations.filter((d) => d.cat_id === x.id && d.status === "paid").reduce((sum, d) => sum + d.amount, 0),
  donation_id: store.donations.find((d) => d.cat_id === x.id && d.kind === "cat")?.id ?? null,
});

export function friends(store: Store): CatFriends {
  const ids = new Set(store.donations.filter((d) => d.status === "paid" && !d.deleted && !d.anonymous).map((d) => d.user_id));
  const people = store.users.filter((u) => ids.has(u.id)).map(({ id, display_name }) => ({ id, display_name }));
  return { cats: shownCats(store).sort((a, b) => b.id - a.id), people };
}

export function income(store: Store): Income {
  const paid = store.donations.filter((d) => d.status === "paid");
  const month = new Date().toISOString().slice(0, 7);
  const sum = (rows: StoredDonation[]) => rows.reduce((total, d) => total + d.amount, 0);
  return { this_month: sum(paid.filter((d) => d.created_at.startsWith(month))), total: sum(paid), gifts: sum(paid.filter((d) => d.kind === "gift")), cats: liveCats(store).length };
}

const warnBefore = 3 * 86_400_000;
/** Tells people once when their cat leaves within three days. */
export function warnLeaving(store: Store, u: StoredUser) {
  for (const x of liveCats(store)) {
    if (x.owner_id !== u.id || x.warned || new Date(x.ends_at!).getTime() - Date.now() > warnBefore) continue;
    x.warned = true;
    store.notifications.unshift({ id: store.nextId++, user_id: u.id, actor_id: null, kind: "cat_leaving", read: false, created_at: new Date().toISOString(), content_id: null, place: { city_slug: x.city_slug, neighborhood_slug: x.neighborhood_slug }, text: x.name });
  }
}

export function donation(store: Store, { id, kind, status, amount, days, anonymous, created_at, cat_id, deleted }: StoredDonation): Donation {
  const found = store.cats.find((x) => x.id === cat_id);
  const pay_url = status === "pending" && isHeld(created_at) ? `/cats/pay/${id}` : null;
  return { id, kind, status, amount, days, anonymous, created_at, pay_url, cat: found ? cat(store, found) : null, deleted_reason: deleted?.reason ?? null };
}

export function adminDonation(store: Store, row: StoredDonation): AdminDonation {
  const { id, kind, status, amount, days, anonymous, created_at, cat_id, user_id, deleted } = row;
  const found = store.cats.find((x) => x.id === cat_id);
  return { id, kind, status, amount, days, anonymous, created_at, deleted, person: person(store, user_id), cat: found ? adminCat(store, found) : null };
}

export function adminDonationDetail(store: Store, row: StoredDonation): AdminDonationDetail {
  const paid: DonationEvent[] = row.status === "pending" ? [] : [{ at: row.created_at, what: row.status, by: null, text: "" }];
  const cat = row.kind === "gift" ? [] : store.catEvents.filter((event) => event.cat_id === row.cat_id).map(({ at, what, by, text }) => ({ at, what, by, text }));
  const deleted: DonationEvent[] = row.deleted ? [{ at: row.deleted.at, what: "deleted", by: row.deleted.by, text: row.deleted.reason }] : [];
  return { ...adminDonation(store, row), events: [{ at: row.created_at, what: "started", by: null, text: "" }, ...paid, ...cat, ...deleted] };
}

export function report(store: Store, r: StoredReport): Report {
  const row = r.kind === "post" ? store.contents.find((x) => x.id === r.target_id) : undefined;
  const found = r.kind === "cat" ? store.cats.find((x) => x.id === r.target_id) : undefined;
  const user = r.kind === "user" ? store.users.find((x) => x.id === r.target_id) : undefined;
  const { id, kind, reason, details, status, created_at, decided_by, decided_at } = r;
  return {
    id, kind, reason, details, status, created_at, decided_by, decided_at, reporter: person(store, r.reporter_id),
    content: row ? fullContent(store, row) : null, cat: found ? adminCat(store, found) : null, user: user ? adminUser(store, user) : null,
  };
}

/** A payment that has started keeps its place on the map for this long. */
const holdFor = 15 * 60_000;
const isHeld = (created_at: string) => Date.now() - new Date(created_at).getTime() < holdFor;
export const catsPerPlace = 3;

/** How many more cats fit in a neighbourhood. */
export function freePlaces(store: Store, place: PlaceRef): number {
  const held = store.donations.filter((d) => d.status === "pending" && isHeld(d.created_at)).map((d) => d.cat_id);
  const live = new Set(liveCats(store));
  const taken = store.cats.filter((x) => (live.has(x) || held.includes(x.id)) && samePlace(x, place)).length;
  return Math.max(0, catsPerPlace - taken);
}
