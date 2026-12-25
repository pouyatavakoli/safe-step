/** Shapes of the JSON the API sends. docs/FRONTEND.md lists every endpoint. */

export type Role = "guest" | "user" | "admin" | "owner";
export type PlaceStatus = "open" | "locked";

export type PermissionKey =
  | "neighborhoods.manage"
  | "content.moderate"
  | "reports.review"
  | "stats.view"
  | "cities.manage"
  | "users.view"
  | "users.ban"
  | "safety.manage"
  | "settings.manage"
  | "donations.manage"
  | "admins.manage";

/** A neighbourhood. Its slug is unique inside its city only. */
export type PlaceRef = { city_slug: string; neighborhood_slug: string };

/** Without a city it works everywhere. */
export type Permission = { id: number; key: PermissionKey; city_id: number | null; city_slug: string | null };
export type Ban = { id: number; reason: string; starts_at: string; ends_at: string | null };
export type Relationship = "resident" | "frequent_visitor" | "tourist";
export type ApplicationStatus = "pending" | "approved" | "rejected";

export type PublicUser = {
  id: number;
  display_name: string;
  bio: string;
  post_karma: number;
  comment_karma: number;
  contribution_count: number;
  created_at: string;
};

export type Me = PublicUser & {
  email: string;
  is_verified: boolean;
  role: Exclude<Role, "guest">;
  permissions: Permission[];
  trust_score: number;
  ban: Ban | null;
  cities: { city_id: number; relationship: Relationship }[];
  application: ApplicationStatus | null;
  /** The karma a user needs before they can apply as an admin. */
  karma_to_apply: number;
  /** Notifications that this person has not seen. */
  unread_count: number;
};

export type City = { id: number; name: string; slug: string; status: PlaceStatus; open_count: number; /** All neighbourhoods. 0 when the city has no map yet. */ total_count: number };

export type Score = {
  overall: number | null;
  day: number | null;
  night: number | null;
  theft_safety: number | null;
  solo_comfort: number | null;
  confidence: number;
  rating_count: number;
};

export type MapArea = { id: number; slug: string; status: PlaceStatus; score: Score | null };

export type Rating = {
  overall: number;
  day_safety: number;
  night_safety: number;
  theft_risk: number;
  solo_comfort: number;
  familiarity: number;
};

export type SafetyOption = {
  id: number;
  dimension_id: number;
  key: string;
  label: string;
  is_active: boolean;
  sort_order: number;
};
export type SafetyDimension = {
  id: number;
  key: string;
  label: string;
  is_required: boolean;
  is_active: boolean;
  sort_order: number;
  options: SafetyOption[];
};
export type SafetyLine = { option_ids: number[]; supporters: number; opposers: number; confirmed: boolean };

export type NeighborhoodDetail = MapArea & { city_slug: string } & { safety: SafetyLine[]; my_rating: Rating | null };

export type PostKind = "post" | "review" | "tip" | "note" | "photo";
export type SortKey = "hot" | "new" | "top";

export type Content = PlaceRef & {
  id: number;
  kind: PostKind | "comment";
  author: { id: number; display_name: string } | null;
  parent_id: number | null;
  root_id: number | null;
  depth: number;
  title: string;
  body: string;
  url: string;
  option_ids: number[];
  status: "visible" | "removed" | "deleted";
  score: number;
  my_vote: -1 | 0 | 1;
  reply_count: number;
  edited_at: string | null;
  created_at: string;
};

/** A post beside another one, in the order from new to old. */
export type PostNeighbor = Pick<Content, "id" | "title"> & { kind: PostKind };
export type PostNeighbors = { previous: PostNeighbor | null; next: PostNeighbor | null };

export type Notification = {
  id: number;
  kind: "reply" | "post_removed" | "cat_hidden" | "cat_leaving" | "application_approved" | "application_rejected";
  read: boolean;
  created_at: string;
  /** Who replied. Empty for the other kinds, and when that account is deleted. */
  actor: { id: number; display_name: string } | null;
  /** The post that the reply belongs to, or that was removed. */
  content_id: number | null;
  place: PlaceRef | null;
  /** The start of a reply, the reason for a removal, or the name of a cat. */
  text: string;
};

export type Page<T> = { items: T[]; total: number };

export type Report = {
  id: number;
  reason: string;
  details: string;
  created_at: string;
  /** Empty when that account is deleted. */
  reporter: { id: number; display_name: string } | null;
  content: Content;
};

export type AdminUser = PublicUser & { role: Exclude<Role, "guest">; ban: Ban | null };
export type Application = {
  id: number;
  user: PublicUser;
  message: string;
  karma_at_apply: number;
  created_at: string;
};
export type Setting = { key: string; value: number };
export type Activity = {
  id: number;
  actor: string;
  action: "removed" | "dismissed" | "banned" | "unbanned" | "opened" | "locked" | "restored" | "hidden" | "shown" | "renamed";
  target: string;
  /** The neighbourhood that was opened or locked, when it was only one. */
  place: PlaceRef | null;
  created_at: string;
};
export type Stats = { open_reports: number; pending_applications: number; open_neighborhoods: number; banned_users: number };

export type CatBreed = "lotus" | "lion" | "griffin" | "immortal" | "scribe" | "ibex" | "courier" | "gardener";
export type CatActivity = "sleep" | "walk" | "groom" | "play" | "guard";
/** A cat on the map. Its owner is empty when they asked to stay unnamed. */
export type Cat = PlaceRef & {
  id: number;
  breed: CatBreed;
  name: string;
  activity: CatActivity;
  owner: { id: number; display_name: string } | null;
  /** Empty until the payment arrives. */
  ends_at: string | null;
};
export type CatShop = {
  /** Prices for one week, in toman. */
  cats: { breed: CatBreed; weekly_price: number }[];
  /** A stay costs the weekly price times `weeks_paid`, so longer stays cost less for each week. */
  stays: { days: number; weeks_paid: number }[];
  min_gift: number;
  max_gift: number;
  /** Every open neighbourhood, and how many more cats fit there. */
  homes: (PlaceRef & { free: number })[];
};
export type Donation = {
  id: number;
  kind: "gift" | "cat" | "extend";
  status: "pending" | "paid" | "cancelled" | "failed";
  amount: number;
  days: number | null;
  anonymous: boolean;
  cat: Cat | null;
  created_at: string;
};
/** A cat as its own person sees it. */
export type MyCat = Cat & { anonymous: boolean; hidden_reason: string | null };
export type AdminCat = MyCat & { paid: number };
export type CatFriends = { cats: Cat[]; /** People who gave and let us show their name. */ people: { id: number; display_name: string }[] };
/** Money that arrived, in toman. */
export type Income = { this_month: number; total: number; gifts: number; cats: number };
