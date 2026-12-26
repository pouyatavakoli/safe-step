import hamedan from "@/features/cities/maps/hamedan";
import shiraz from "@/features/cities/maps/shiraz";
import tehran from "@/features/cities/maps/tehran";
import type { CityMap } from "@/features/map/city";
import type { AdminDonation, DonationEvent, ReportKind, ReportStatus, Activity, ApplicationStatus, Ban, Cat, CatBreed, City, Donation, Notification, PermissionKey, PlaceStatus, Rating, Relationship, Role, SafetyDimension } from "@/lib/types";
import * as seed from "./data";

export type StoredUser = {
  id: number;
  email: string;
  password: string;
  display_name: string;
  bio: string;
  is_verified: boolean;
  role: Exclude<Role, "guest">;
  post_karma: number;
  comment_karma: number;
  created_at: string;
  cities: { city_id: number; relationship: Relationship }[];
  bans: (Ban & { lifted: boolean })[];
};

export type StoredContent = {
  id: number;
  kind: "post" | "review" | "tip" | "note" | "photo" | "comment";
  author_id: number;
  city_slug: string;
  neighborhood_slug: string;
  parent_id: number | null;
  root_id: number | null;
  depth: number;
  title: string;
  body: string;
  url: string;
  option_ids: number[];
  status: "visible" | "removed" | "deleted";
  /** Votes from people who are not in the sample. */
  base_score: number;
  votes: Map<number, 1 | -1>;
  edited_at: string | null;
  created_at: string;
};

export type StoredArea = {
  id: number;
  city_slug: string;
  slug: string;
  name: string;
  status: PlaceStatus;
  /** Ratings from people who are not in the sample: their number and mean values. */
  base: { count: number; mean: Rating };
  ratings: Map<number, Rating>;
};

export type StoredNotification = Omit<Notification, "actor" | "post"> & { user_id: number; actor_id: number | null };

export type StoredCat = Omit<Cat, "owner"> & { owner_id: number; anonymous: boolean; hidden_reason: string | null; /** The owner heard that it leaves soon. */ warned: boolean };
export type StoredDonation = Omit<Donation, "cat" | "pay_url" | "deleted_reason"> & { deleted: AdminDonation["deleted"]; user_id: number; cat_id: number | null };

/** Something that happened to the cat of a donation. */
export type StoredCatEvent = DonationEvent & { cat_id: number };
export type StoredReport = { id: number; kind: ReportKind; target_id: number; reporter_id: number; reason: string; details: string; status: ReportStatus; created_at: string; decided_by: string | null; decided_at: string | null };

export type Store = {
  catEvents: StoredCatEvent[];
  nextId: number;
  users: StoredUser[];
  sessions: Map<string, { userId: number; days: number }>;
  cities: Omit<City, "open_count" | "total_count">[];
  areas: StoredArea[];
  contents: StoredContent[];
  dimensions: SafetyDimension[];
  reports: StoredReport[];
  applications: { id: number; user_id: number; message: string; karma: number; status: ApplicationStatus; created_at: string }[];
  grants: { id: number; admin_id: number; key: PermissionKey; city_id: number | null }[];
  settings: Record<string, number>;
  activity: Activity[];
  notifications: StoredNotification[];
  cats: StoredCat[];
  donations: StoredDonation[];
  catPrices: Record<CatBreed, number>;
};

const day = 86_400_000;
const ago = (days: number) => new Date(Date.now() - days * day).toISOString();

/** The same number from 0 to 1 every time for the same text. */
function steady(text: string): number {
  let hash = 2166136261;
  for (const char of text) hash = Math.imul(hash ^ char.charCodeAt(0), 16777619);
  return ((hash >>> 0) % 1000) / 1000;
}

function sampleRatings(slug: string): StoredArea["base"] {
  if (seed.unratedSlugs.has(slug)) return { count: 1, mean: { overall: 4, day_safety: 4, night_safety: 3, theft_risk: 2, solo_comfort: 4, familiarity: 2 } };
  const base = 3.1 + steady(slug) * 1.3;
  const vary = (key: string, shift: number) => Math.min(4.9, Math.max(1.4, base + shift + steady(slug + key) * 0.6));
  return {
    count: Math.round(5 + steady(slug + "count") ** 2 * 90),
    mean: {
      overall: vary("overall", -0.2),
      day_safety: vary("day", 0.1),
      night_safety: vary("night", -0.9),
      theft_risk: 6 - vary("theft", -0.5),
      solo_comfort: vary("solo", -0.4),
      familiarity: 2,
    },
  };
}

/** The cities whose shapes are ready. */
const maps: CityMap[] = [tehran, hamedan, shiraz];

export function createStore(): Store {
  let nextId = 1000;
  const id = () => nextId++;

  const areas = maps.flatMap((city) => city.places.map((n) => ({ city: city.slug, ...n }))).map((n, i): StoredArea => ({
    id: i + 1,
    city_slug: n.city,
    slug: n.slug,
    name: n.en,
    status: seed.openSlugs[n.city]?.has(n.slug) ? "open" : "locked",
    base: seed.openSlugs[n.city]?.has(n.slug) ? sampleRatings(n.slug) : { count: 0, mean: { overall: 0, day_safety: 0, night_safety: 0, theft_risk: 0, solo_comfort: 0, familiarity: 0 } },
    ratings: new Map(),
  }));

  const contents: StoredContent[] = [];
  const add = (c: Partial<StoredContent> & Pick<StoredContent, "kind" | "author_id" | "city_slug" | "neighborhood_slug" | "body" | "base_score" | "created_at">) => {
    const row: StoredContent = { id: id(), parent_id: null, root_id: null, depth: 0, title: "", url: "", option_ids: [], status: "visible", votes: new Map(), edited_at: null, ...c };
    contents.push(row);
    return row;
  };
  const reply = (root: StoredContent, turn: number, days: number, by = seed.writers.filter((writer) => writer !== root.author_id)) =>
    add({
      kind: "comment", author_id: by[turn % by.length]!, city_slug: root.city_slug, neighborhood_slug: root.neighborhood_slug, body: seed.replies[turn % seed.replies.length]!,
      parent_id: root.id, root_id: root.id, depth: 1, base_score: Math.round(steady(`reply ${turn}`) * 14), created_at: ago(days),
    });

  // The bazaar comes first, because reports and tests point to its posts.
  const reported = seed.posts.map((p, i) => {
    const root = add({ kind: p.kind, author_id: p.author, city_slug: "tehran", neighborhood_slug: "bazaar", title: p.title, body: p.body, option_ids: p.options ?? [], base_score: p.score, created_at: ago(p.days) });
    if (i < 2) [6, 4].forEach((author, j) => reply(root, j, p.days - 0.5 - j * 0.1, [author]));
    return root;
  });

  // Every other place has two to five posts. They take turns, so that the newest posts of a place, of a person and of
  // the whole site all say something different.
  const others = maps
    .flatMap((city) => city.places.map((place) => ({ ...place, city: city.slug })))
    .filter((place) => seed.openSlugs[place.city]?.has(place.slug) && place.slug !== "bazaar")
    .sort((a, b) => steady(a.city + a.slug) - steady(b.city + b.slug));
  let replyTurn = 2;
  others.forEach((place, i) => {
    const posts = 2 + Math.floor(steady(`${place.slug} posts`) * 4);
    for (let n = 0; n < posts; n++) {
      const turn = i + n * others.length;
      const text = seed.texts[turn % seed.texts.length]!;
      const named = (words: string) => words.replace("{place}", text.fa ? place.fa : place.en);
      const days = 0.3 + turn * 0.14;
      const root = add({
        kind: text.kind, author_id: seed.writers[turn % seed.writers.length]!, city_slug: place.city, neighborhood_slug: place.slug, title: named(text.title), body: named(text.body),
        option_ids: text.options ?? [], base_score: Math.round(steady(`${place.slug} ${n} votes`) ** 2 * 130) - 3, created_at: ago(days),
      });
      const answers = Math.floor(steady(`${place.slug} ${n} replies`) * 3);
      for (let j = 0; j < answers; j++) reply(root, replyTurn++, days * (0.8 - j * 0.2));
    }
  });

  // The newest replies in the bazaar are news for the people they answer.
  const notifications = contents
    .filter((c) => c.neighborhood_slug === "bazaar" && c.parent_id !== null)
    .map((c) => ({ reply: c, post: contents.find((p) => p.id === c.parent_id)! }))
    .filter(({ reply, post }) => reply.author_id !== post.author_id)
    .map(({ reply, post }, i): StoredNotification => ({
      id: id(), user_id: post.author_id, actor_id: reply.author_id, kind: "reply", read: i > 1, created_at: reply.created_at,
      content_id: post.id, place: { city_slug: post.city_slug, neighborhood_slug: post.neighborhood_slug }, text: reply.body.slice(0, 140),
    }));

  const cats = seed.cats.map((cat): StoredCat => ({
    id: id(), owner_id: cat.owner, breed: cat.breed, name: cat.name, city_slug: cat.city, neighborhood_slug: cat.slug, activity: cat.activity, anonymous: cat.anonymous ?? false,
    ends_at: new Date(Date.now() + cat.daysLeft * day).toISOString(), hidden_reason: null, warned: false,
  }));
  const donations = cats.map((cat, i): StoredDonation => ({
    id: id(), user_id: cat.owner_id, kind: "cat", status: "paid", deleted: null, amount: seed.catPrices[cat.breed] * 7, days: 90, anonymous: cat.anonymous, cat_id: cat.id, created_at: ago(90 - seed.cats[i]!.daysLeft),
  }));
  donations.push({ id: id(), user_id: 4, kind: "gift", status: "paid", deleted: null, amount: 200_000, days: null, anonymous: false, cat_id: null, created_at: ago(3) });
  donations.push({ id: id(), user_id: 6, kind: "gift", status: "failed", deleted: null, amount: 50_000, days: null, anonymous: true, cat_id: null, created_at: ago(2) });

  return {
    catEvents: [],
    notifications,
    cats,
    donations,
    catPrices: { ...seed.catPrices },
    users: seed.users.map((u) => ({
      id: u.id,
      email: u.email,
      password: seed.samplePassword,
      display_name: u.name,
      bio: u.bio ?? "",
      is_verified: u.verified ?? true,
      role: u.role ?? "user",
      post_karma: u.karma[0],
      comment_karma: u.karma[1],
      created_at: `${u.joined}T09:00:00.000Z`,
      cities: [{ city_id: 1, relationship: "resident" }],
      bans: u.banned ? [{ id: id(), reason: "Unkind replies", starts_at: ago(1), ends_at: new Date(Date.now() + 7 * day).toISOString(), lifted: false }] : [],
    })),
    sessions: new Map(),
    cities: structuredClone(seed.cities),
    areas,
    contents,
    dimensions: structuredClone(seed.dimensions),
    reports: [
      ...seed.reports.map((r): StoredReport => ({ id: id(), kind: "post", target_id: reported[r.post]!.id, reporter_id: r.reporter, reason: r.reason, details: r.details, status: "open", created_at: ago(r.days), decided_by: null, decided_at: null })),
    ],
    applications: seed.applications.map((a) => {
      const [post, comment] = seed.users.find((u) => u.id === a.user)!.karma;
      return { id: id(), user_id: a.user, message: a.message, karma: post + comment, status: "pending", created_at: ago(a.days) };
    }),
    grants: seed.adminGrants.map((g) => ({ id: id(), admin_id: g.admin, key: g.key, city_id: g.city })),
    settings: { ...seed.settings },
    activity: [{ id: id(), actor: "Arash", action: "opened", target: "Sanaei", place: { city_slug: "tehran", neighborhood_slug: "sanaei" }, created_at: ago(1) }],
    nextId,
  };
}

const stores = ((globalThis as { sampleStores?: Map<string, Store> }).sampleStores ??= new Map());
const maxStores = 200;

/** Returns the store with this name. Tests use their own names so they can run at the same time. */
export function getStore(name = "default"): Store {
  let store = stores.get(name);
  if (!store) {
    if (stores.size >= maxStores) stores.delete(stores.keys().next().value!);
    store = createStore();
    stores.set(name, store);
  }
  return store;
}
