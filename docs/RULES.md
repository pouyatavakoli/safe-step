# Business rules

## Settings
| Key | Default |
|---|---|
| trust_max | 3 |
| half_life_days | 180 |
| min_ratings | 3 |
| min_confirmations | 3 |
| ban_base_days | 1 |
| max_timed_bans | 5 |
| min_karma_to_apply | 100 |

`trust_max` is a number of 0.25 or more. Every other setting is a whole number of 1 or more.

## Trust
`1 + 0.5*min(ageDays/365,1) + (0.5 if verified) + min(log10(1+max(karma,0))/3, 1) + 0.25*min(contributions/20,1) - min(0.25*removed,1)`, limited to 0.25 .. trust_max.
Karma = post_karma + comment_karma. Contributions = visible content. Removed = content removed by admins.

## Neighbourhood score
- Weight = trust × 0.5^(age in days / half_life_days) × familiarity factor (1 → 0.8, 2 → 1.0, 3 → 1.2).
- Each score is the weighted mean. Theft safety uses `6 - theft_risk`.
- Fewer than min_ratings ratings: all scores are null. Confidence = total weight / (total weight + 10).
- Ratings by users with an active ban do not count. After a ban ends by itself they count again within ten minutes.
- Stored scores refresh when a rating, ban or setting changes, and after a ban ends. Age decay applies at that moment.

## Safety summary
- Group visible notes by their exact set of chosen options.
- Supporters: distinct users who wrote or upvoted a note in the group. Opposers: distinct users who downvoted one and support none.
- Users with an active ban are ignored.
- Weight = sum of supporters' trust minus sum of opposers'. Trust is worked out at that moment.
- Confirmed when supporters - opposers >= min_confirmations and weight > 0.
- Order: confirmed first, then weight, highest first.

## Safety options
The seed creates these dimensions and options, all active, in this order.

| Order | Dimension | Label | Required |
|---|---|---|---|
| 1 | `what` | What is the problem? | yes |
| 2 | `who` | Who is most at risk? | no |
| 3 | `when` | When does it happen? | no |
| 4 | `level` | How serious is it? | yes |

| Dimension | Order | Option | Label |
|---|---|---|---|
| `what` | 1 | `theft` | Theft or pickpocketing |
| `what` | 2 | `robbery` | Robbery or threats |
| `what` | 3 | `harassment` | Harassment |
| `what` | 4 | `disorder` | Fights or disorder |
| `what` | 5 | `poor_lighting` | Poor lighting |
| `what` | 6 | `traffic` | Dangerous traffic |
| `who` | 1 | `women` | Women |
| `who` | 2 | `alone` | People on their own |
| `who` | 3 | `visitors` | Visitors and tourists |
| `who` | 4 | `children` | Children and teenagers |
| `when` | 1 | `day` | Daytime |
| `when` | 2 | `night` | After dark |
| `level` | 1 | `low` | Be aware |
| `level` | 2 | `medium` | Take care |
| `level` | 3 | `high` | Avoid if possible |

- Leaving `who` or `when` out of a note means anyone or any time. There are no options for these, because they would split the same warning into two groups.
- `who` describes who is at risk, never who causes the problem.

## Sorting
- new: created_at, newest first
- top: score, then created_at
- hot: `sign(score)*log10(max(|score|,1)) + unix_seconds/45000`
- Ties: higher id first. Thread replies: score, then oldest first.

## Bans
- Platform-wide. A banned user can log in and read, but cannot write, vote, rate or report.
- A banned user can still request and use a password reset. The ban stays active.
- The nth ban that was not lifted lasts `ban_base_days * 2^(n-1)` days. When n > max_timed_bans it is permanent.
- Active: lifted_at is null, and ends_at is null or in the future.
- Only an active ban can be lifted.
- Only the owner can ban an admin or lift an admin's ban.

## Guests
A guest can see the city list, the map and content in open cities without logging in. Everything else needs an account.

## Cities
A locked city is listed but its neighbourhoods cannot be opened, rated or written in.
A locked neighbourhood stays on the map without a score, and cannot be opened, rated or written in either.
Admins can add, rename and delete neighbourhoods in a locked city too. A city needs at least one before it can open.
New cities and neighbourhoods start locked. Their address names never change.
A neighbourhood with ratings, posts or cats cannot be deleted, only locked. A city can be deleted while it has no neighbourhoods and no admin ever had a permission for it.

## Permissions
| Key | Can be limited to a city |
|---|---|
| neighborhoods.manage | yes |
| content.moderate | yes |
| reports.review | yes |
| stats.view | yes |
| cities.manage | no |
| users.view | no |
| users.ban | no |
| safety.manage | no |
| settings.manage | no |
| donations.manage | no |
| admins.manage | no |

- The owner has every permission. There is exactly one owner, created by the seed.
- An admin needs an active grant. A grant with no city covers every city. A banned or removed admin has none.
- To grant or revoke, an admin needs admins.manage and must hold that permission with the same or wider scope.
- Nobody can change their own grants or the owner's.

## Admin applications
A user may apply when not banned, not already an admin, with karma >= min_karma_to_apply and no pending application. Only the owner decides. Approval creates an admin with no permissions.

## Reports
- People can report posts, cats and other people, but not themselves or what is theirs, and each thing only once.
- Upholding a report removes the post, hides the cat or bans the person. It also answers the other open reports about the same thing.
- An admin can decide again later. Taking a decision back shows the post or cat again, or lifts the ban.
- Everyone who reported gets the decision, never the name of the admin. The reported person never learns who reported them.
- An admin neither sees nor decides reports about themselves or what they wrote. Only the owner does.
- reports.review counts per city for posts and cats. People belong to no city, so reports about them need it for every city, and upholding one also needs users.ban.

## Donations and cats
- Amounts are whole toman. A gift is at least 20,000.
- The server works out the price of a cat: weekly price times the weeks paid. A stay is 7, 30 or 90 days and costs 1, 3 or 7 weeks.
- At most three cats live in a neighbourhood at the same time. A payment that has started keeps its place for 15 minutes.
- A cat arrives when the payment is confirmed, and leaves after its last day. Nothing renews by itself.
- A cancelled or failed payment gives no cat.
- Names have 1 to 20 letters, numbers or spaces.
- Givers may stay unnamed. The API then sends no owner with the cat.
- A banned user cannot give or name a cat. A deleted account takes its cats along.
- The owner of a cat may rename it, move it to a neighbourhood with room, and change what it does. Paid days follow after its last day.
- An admin with donations.manage can change a cat's name, neighbourhood, activity and last day, and its person is told. They can also hide it with a reason that its owner sees. A hidden cat keeps its place, and its time keeps running.
- They can delete a donation with a reason. A cat leaves at once, added days are taken back, and the person is no longer thanked for it. The payment stays in the accounts. No money goes back by itself.
- People hear three days before their cat leaves.
- Admins with donations.manage see who gave, also when the giver is unnamed in public.
- Donations never change scores, votes or karma.
