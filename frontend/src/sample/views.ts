import type { AdminUser, Ban, Content, MapArea, Me, NeighborhoodDetail, Notification, Permission, PermissionKey, PublicUser, SafetyLine, Score, Cat, Donation } from "@/lib/types";
import type { Store, StoredArea, StoredContent, StoredNotification, StoredUser, StoredCat, StoredDonation } from "./store";

export const everyPermission: PermissionKey[] = [
  "neighborhoods.manage", "content.moderate", "reports.review", "stats.view", "cities.manage",
  "users.view", "users.ban", "safety.manage", "settings.manage", "admins.manage",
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
  if (u.role === "owner") return everyPermission.map((key, i) => ({ id: -1 - i, key, city_id: null }));
  return store.grants.filter((g) => g.admin_id === u.id).map(({ id, key, city_id }) => ({ id, key, city_id }));
}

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

export const mapArea = (store: Store, a: StoredArea): MapArea => ({ id: a.id, slug: a.slug, status: a.status, score: a.status === "open" ? score(store, a) : null });

export const scoreOf = (c: StoredContent) => c.base_score + [...c.votes.values()].reduce<number>((sum, v) => sum + v, 0);

export function content(store: Store, c: StoredContent, viewer?: StoredUser): Content {
  const hidden = c.status !== "visible";
  const author = store.users.find((u) => u.id === c.author_id);
  return {
    id: c.id,
    kind: c.kind,
    author: hidden || !author ? null : { id: author.id, display_name: author.display_name },
    neighborhood_slug: c.slug,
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
    reply_count: store.contents.filter((r) => r.root_id === c.id && r.status === "visible").length,
    edited_at: c.edited_at,
    created_at: c.created_at,
  };
}

/** Groups notes by their exact choices, as docs/RULES.md describes. */
function safety(store: Store, slug: string): SafetyLine[] {
  const groups = new Map<string, StoredContent[]>();
  for (const c of store.contents) {
    if (c.slug !== slug || c.kind !== "note" || c.status !== "visible") continue;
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
  safety: safety(store, a.slug),
  my_rating: (viewer && a.ratings.get(viewer.id)) || null,
});

export function notification(store: Store, { id, kind, read, created_at, content_id, neighborhood_slug, text, actor_id }: StoredNotification): Notification {
  const actor = store.users.find((u) => u.id === actor_id);
  return { id, kind, read, created_at, content_id, neighborhood_slug, text, actor: actor ? { id: actor.id, display_name: actor.display_name } : null };
}

/** Cats that live on the map now. */
export const liveCats = (store: Store) => store.cats.filter((cat) => cat.ends_at !== null && new Date(cat.ends_at) > new Date());

export function cat(store: Store, { owner_id, anonymous, ...row }: StoredCat): Cat {
  const owner = anonymous ? undefined : store.users.find((u) => u.id === owner_id);
  return { ...row, owner: owner ? { id: owner.id, display_name: owner.display_name } : null };
}

export function donation(store: Store, { id, kind, status, amount, days, anonymous, created_at, cat_id }: StoredDonation): Donation {
  const found = store.cats.find((x) => x.id === cat_id);
  return { id, kind, status, amount, days, anonymous, created_at, cat: found ? cat(store, found) : null };
}

/** A payment that has started keeps its place on the map for this long. */
const holdFor = 15 * 60_000;
export const catsPerPlace = 3;

/** How many more cats fit in a neighbourhood. */
export function freePlaces(store: Store, slug: string): number {
  const held = store.donations.filter((d) => d.status === "pending" && Date.now() - new Date(d.created_at).getTime() < holdFor).map((d) => d.cat_id);
  const taken = [...liveCats(store), ...store.cats.filter((x) => held.includes(x.id))].filter((x) => x.neighborhood_slug === slug).length;
  return Math.max(0, catsPerPlace - taken);
}
