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
export type PlaceRef = {
  city_slug: string;
  neighborhood_slug: string;
  /** The name that the API stores. The site has better ones for the cities it has a map of. */
  neighborhood_name?: string;
};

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

/** One thing people can rate in a review, such as night safety. */
export type Aspect = { id: number; key: string; label: string; is_active: boolean; sort_order: number };
/** `enough` is false while too few reviews rate it. The site then shows the score in grey. */
export type AspectScore = { aspect_id: number; key: string; label: string; score: number; review_count: number; enough: boolean };
/** Worked out from reviews and their votes. Aspects that nobody rated are left out. */
export type Score = {
  overall: number;
  enough: boolean;
  confidence: number;
  /** Reviews that rate at least one aspect. */
  review_count: number;
  aspects: AspectScore[];
};

export type MapArea = { id: number; slug: string; name?: string; status: PlaceStatus; score: Score | null };

export type NeighborhoodDetail = MapArea & { city_slug: string };

/** 5 stars is always best. */
export type AspectRating = { aspect_id: number; key: string; label: string; stars: number };
export type ReviewImage = { id: number; url: string };
/** What people send to write or change a review. At least one of the three is filled. */
export type ReviewDraft = { body: string; aspects: { aspect_id: number; stars: number }[]; image_ids: number[] };

export type SortKey = "hot" | "new" | "top";

export type Content = PlaceRef & {
  id: number;
  kind: "review" | "comment";
  /** Empty when that account is deleted, and for other people when `anonymous`. */
  author: { id: number; display_name: string } | null;
  anonymous: boolean;
  parent_id: number | null;
  root_id: number | null;
  depth: number;
  /** Only older reviews have one. */
  title: string;
  body: string;
  aspects: AspectRating[];
  images: ReviewImage[];
  status: "visible" | "removed" | "deleted";
  score: number;
  my_vote: -1 | 0 | 1;
  reply_count: number;
  edited_at: string | null;
  created_at: string;
};

/** A review beside another one, in the order from new to old. Without a title, `title` is the start of its text. */
export type PostNeighbor = Pick<Content, "id" | "title">;
export type PostNeighbors = { previous: PostNeighbor | null; next: PostNeighbor | null };

export type Notification = {
  id: number;
  kind: "reply" | "post_removed" | "report_upheld" | "report_dismissed" | "donation_deleted" | "cat_changed" | "cat_hidden" | "cat_leaving" | "application_approved" | "application_rejected";
  read: boolean;
  created_at: string;
  /** Who replied. Empty for the other kinds, and when that account is deleted. */
  actor: { id: number; display_name: string } | null;
  /** The post that the reply belongs to, or that was removed. */
  content_id: number | null;
  place: PlaceRef | null;
  /** The start of a reply, the reason for a removal, or the name of a cat. */
  text: string;
  /** What an admin removed: its title, or the start of its text. Null for the other kinds, and when the writer has deleted it since. */
  post: { kind: Content["kind"]; text: string } | null;
};

export type Page<T> = { items: T[]; total: number };

export type ReportKind = "post" | "cat" | "user";
export type ReportStatus = "open" | "upheld" | "dismissed";
export type Report = {
  id: number;
  kind: ReportKind;
  reason: string;
  details: string;
  status: ReportStatus;
  /** All open reports about the same thing, this one included. */
  open_reports: number;
  created_at: string;
  /** Who decided and when, once somebody has. */
  decided_by: string | null;
  decided_at: string | null;
  /** Empty when that account is deleted. */
  reporter: { id: number; display_name: string } | null;
  /** What it is about: the one of the three that `kind` names. */
  content: Content | null;
  cat: AdminCat | null;
  user: AdminUser | null;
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
  action: "removed" | "dismissed" | "banned" | "unbanned" | "opened" | "locked" | "added" | "renamed_place" | "deleted" | "restored" | "hidden" | "shown" | "renamed" | "changed" | "deleted_donation" | "removed_admin";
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
  /** Where to go on paying. Null when the payment is finished, or was started 15 minutes ago or earlier. */
  pay_url: string | null;
  /** Why an admin deleted it. Null when nobody did. */
  deleted_reason: string | null;
};
/** A cat as its own person sees it. */
export type MyCat = Cat & { anonymous: boolean; hidden_reason: string | null };
export type AdminCat = MyCat & { paid: number; /** The payment that brought it. */ donation_id: number | null };
export type DonationStatus = Donation["status"];
/** A donation as admins see it. The person is empty when that account is deleted. */
export type AdminDonation = Omit<Donation, "cat" | "pay_url" | "deleted_reason"> & {
  person: { id: number; display_name: string } | null;
  cat: AdminCat | null;
  /** A deleted donation gives nothing any more. Its record stays for the accounts. */
  deleted: { reason: string; by: string; at: string } | null;
};
export type DonationEvent = { at: string; what: "started" | "paid" | "cancelled" | "failed" | "changed" | "hidden" | "shown" | "deleted"; /** Empty for the person who gave. */ by: string | null; text: string };
export type AdminDonationDetail = AdminDonation & { events: DonationEvent[] };
export type CatFriends = { cats: Cat[]; /** People who gave and let us show their name. */ people: { id: number; display_name: string }[] };
/** Money that arrived, in toman. */
export type Income = { this_month: number; total: number; gifts: number; cats: number };
