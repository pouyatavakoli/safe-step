# Schema

All `id` columns are auto-increment primary keys. `*_id` columns are foreign keys. Times are `timestamptz`. Columns are not null unless marked `null`. Every table with `created_at` or `updated_at` uses GORM's automatic values. Deletes are restricted unless marked "cascade".

| Table | Columns and rules |
|---|---|
| users | id; email(254) unique; password_hash; display_name(60); bio(500); avatar_url(500); is_verified bool; is_admin bool default false; is_owner bool null; appointed_by_id null (users.id); appointed_at null; removed_at null; post_karma int; comment_karma int; trust_score float default 1; created_at; updated_at; deleted_at null; constraints.sql: at most one row with is_owner true |
| cities | id; name(100) unique; slug(100) unique; status check `open`,`locked` default `locked`; center_lat float null; center_lng float null; created_at |
| user_cities | PK(user_id cascade, city_id cascade); relationship check `resident`,`frequent_visitor`,`tourist` |
| user_tokens | id; user_id cascade; token_hash(64) unique; purpose check `password_reset`,`email_verify`; expires_at; used_at null; created_at |
| sessions | id; user_id cascade; token_hash(64) unique; expires_at; created_at |
| notifications | id PK; user_id NOT NULL (users.id, ON DELETE CASCADE); actor_id NULL (users.id, ON DELETE SET NULL); kind text NOT NULL check `reply`,`post_removed`,`report_upheld`,`report_dismissed`,`donation_deleted`,`cat_changed`,`cat_hidden`,`cat_leaving`,`application_approved`,`application_rejected`; is_read bool NOT NULL default false; content_id NULL (contents.id, ON DELETE SET NULL); neighborhood_id NULL (neighborhoods.id, ON DELETE SET NULL); text(300) NOT NULL; created_at NOT NULL; index(user_id, created_at DESC, id DESC); partial index(user_id) WHERE is_read = false |
| neighborhoods | id; city_id; name(100); slug(100); status check `open`,`locked` default `open`; description text; boundary jsonb null; created_at; updated_at; unique(city_id,name); unique(city_id,slug) |
| neighborhood_scores | PK neighborhood_id cascade; overall float null; confidence float; review_count int; computed_at |
| aspect_scores | PK(neighborhood_id cascade, aspect_id cascade); score float; review_count int |
| contents | id; kind check `review`,`comment`; author_id; neighborhood_id; parent_id null; root_id null; depth int; title(200); body text; is_anonymous bool default false; status check `visible`,`removed`,`deleted` default `visible`; upvotes, downvotes, score int; edited_at null; created_at; updated_at; unique(id,neighborhood_id); check: parent_id set exactly when kind is `comment`; root_id set exactly when parent_id is set; constraints.sql: (parent_id,neighborhood_id) and (root_id,neighborhood_id) reference contents(id,neighborhood_id) |
| content_votes | PK(user_id, content_id cascade); value smallint check -1,1; created_at; updated_at |
| aspects | id; key(40) unique; label(60); is_active bool; sort_order int |
| review_aspects | PK(content_id cascade, aspect_id); stars smallint check 1..5; index(aspect_id) |
| images | id; uploader_id (users.id); content_id null cascade (null while the image waits for its review); position int; data bytea null; url(500); created_at; index(uploader_id); index(content_id); index(created_at); check: exactly one of data and url is filled |
| cats | id; owner_id (users.id); breed check lotus,lion,griffin,immortal,scribe,ibex,courier,gardener; name(20); neighborhood_id (neighborhoods.id); activity check sleep,walk,groom,play,guard; anonymous bool default false; ends_at null; hidden_reason(300) null; warned bool default false; created_at; updated_at |
| cat_prices | PK breed; weekly_price bigint check 1000..50000000 |
| cat_events | id; cat_id (cats.id, cascade); what check changed,hidden,shown; by_id (users.id); text(300); created_at |
| donations | id; user_id (users.id); kind check gift,cat,extend; status check pending,paid,cancelled,failed default pending; amount bigint > 0; days null (7/30/90 otherwise); anonymous bool default false; cat_id (cats.id, set null), null for a gift; created_at; finished_at null; deleted_at null; deleted_by_id null; delete_reason(300) null; constraints.sql: days null exactly when kind is gift, cat_id null for gifts, delete columns all null or all set |
| permissions | id; key(40) unique; description(200) |
| admin_grants | id; admin_id (users.id); permission_id; city_id null; granted_by_id; granted_at; revoked_at null; constraints.sql: unique active (admin_id, permission_id, coalesce(city_id,0)) |
| admin_applications | id; user_id; message(1000); karma_at_apply int; status check `pending`,`approved`,`rejected` default `pending`; decided_by_id null; decided_at null; created_at; constraints.sql: one pending per user |
| bans | id; user_id; issued_by_id; reason(300); starts_at; ends_at null (permanent); lifted_at null; scores_refreshed_at null (set once the scores are refreshed after the ban ended by itself) |
| reports | id; reporter_id; content_id null cascade; target_user_id null (users.id); cat_id null (cats.id, cascade); reason(100); details(500); status check `open`,`upheld`,`dismissed` default `open`; resolved_by_id null; resolved_at null; created_at; constraints.sql: exactly one of content_id, target_user_id and cat_id is set; one open per (reporter_id, content_id), per (reporter_id, target_user_id) and per (reporter_id, cat_id) |
| moderation_actions | id; actor_id; action(30); content_id null; target_user_id null; city_id null and neighborhood_id null (no foreign keys, so a place can still be deleted); reason(300); created_at |
| scoring_settings | PK key(50); value float; description(200); updated_at |

A deleted account keeps its row in `users`, with deleted_at set and without email, password, name, bio or avatar. Reviews, replies, votes, reports and the moderation log still point at it. Its received notifications, sessions, tokens, city links, applications and grants are deleted. So are its anonymous reviews, and its images that wait for a review. Notifications received by other users remain; if their actor account is deleted, the actor is returned as null. Its cats are deleted too, which removes their events and clears cat_id on its donations while the donation rows stay for the accounts.

There is no `admins` table: admin data is stored on `users`. An active admin has is_admin true and removed_at null.

The EER diagram shows concepts. Where it and this file differ (for example REVIEW and COMMENT share `contents`, and ADMIN is stored on `users`), build from this file.

A neighbourhood without a row in `neighborhood_scores` has not been worked out yet. `overall` is null when no review rates anything there.

## Data from before

Before, ratings, safety notes, tips, photos and posts were separate things. `make migrate` turns them into reviews, in one transaction. Running it again changes nothing.

| Before | Now |
|---|---|
| Posts, tips, safety notes and photos | Reviews. Titles, votes and replies stay |
| The address of a photo | A row in `images` with `url` |
| The choices of a safety note | The first line of its text |
| A rating | An anonymous review without text, with the date of the last change. Its stars are for `day`, `night`, `theft` and `solo`. `theft` is 6 minus the old theft risk |
| The overall and familiarity answers of a rating | Deleted. They have no place in a review |
| The setting `min_confirmations` | Deleted |

The old tables and columns are dropped at the end. Then all neighbourhoods that have reviews with stars get new scores. Make a backup first, because there is no way back.
