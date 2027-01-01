# Business rules

## Settings
| Key | Default |
|---|---|
| trust_max | 3 |
| half_life_days | 180 |
| min_ratings | 3 |
| ban_base_days | 1 |
| max_timed_bans | 5 |
| min_karma_to_apply | 100 |

`min_ratings` is the number of reviews needed before a score counts as enough.

`trust_max` is a number of 0.25 or more. Every other setting is a whole number of 1 or more.

## Trust
`1 + 0.5*min(ageDays/365,1) + (0.5 if verified) + min(log10(1+max(karma,0))/3, 1) + 0.25*min(contributions/20,1) - min(0.25*removed,1)`, limited to 0.25 .. trust_max.
Karma = post_karma + comment_karma. Contributions = visible content. Removed = content removed by admins.

## Aspects
An aspect is one thing that a review can rate. The seed creates these, all active, in this order. 5 stars is always best.

| Order | Key | Label |
|---|---|---|
| 1 | `day` | Daytime safety |
| 2 | `night` | Night safety |
| 3 | `phone` | Phone safety |
| 4 | `theft` | Safe from theft |
| 5 | `solo` | Comfortable alone |
| 6 | `harassment` | Free from harassment |
| 7 | `lighting` | Street lighting |
| 8 | `traffic` | Traffic safety |

- Admins with safety.manage can add and rename aspects, and switch them off and on. Two aspects cannot have the same label.
- An aspect that is switched off cannot be chosen and does not count in any score. Old reviews still show it.
- The key of an aspect never changes. A new one gets `aspect_` and a number.

## Reviews
- A review has stars for aspects, a text or images. It needs at least one of the three. No aspect is compulsory.
- A person can write any number of reviews for the same neighbourhood. Each one counts by itself.
- Each aspect gets 1 to 5 stars, once in a review. The text has at most 10,000 characters.
- Everyone with an account can vote a review up or down, reply to it, or report it. A banned user cannot.
- Only its writer can edit a review. An aspect that was switched off later may stay in it.
- When its writer deletes a review, its stars and images are deleted too. When an admin removes it, they stay, so that it can be restored.
- Anonymous reviews come from the ratings that people gave before reviews had stars. Those were never public. Only the writer sees who wrote one, and admins do not. They are not on the public profile, a search for the writer does not find them, and they are deleted with the account. New reviews cannot be anonymous. Votes on an anonymous review count for the score of the place, but change nobody's karma, because karma is public.

## Images
- A review has at most 5 images. Each is a JPEG or PNG of at most 5 MB and 40 megapixels.
- The server saves every image again as JPEG. This removes metadata, such as where a photo was taken.
- An image is uploaded first and waits for its review. Only the person who uploaded it can see it then. A person can have 20 waiting images. After 24 hours they are deleted.
- Everyone can see the images of a visible review in an open place.
- When a review is removed or its place is locked, only admins with content.moderate or reports.review for that city can see its images.

## Neighbourhood score
- Scores come only from reviews. A review counts when it is visible, rates at least one active aspect, and its writer has no active ban.
- Weight = trust × 0.5^(age in days / half_life_days) × vote factor.
- Net votes = upvotes - downvotes. The vote factor is `1 + net` when net is 0 or more, and `1 / (1 - net)` when it is below 0. So +40 gives 41, 0 gives 1, and -1 gives 0.5.
- The score of an aspect is the weighted mean of its stars.
- The overall score is the weighted mean of the reviews. Each review counts with the mean of its own stars.
- Confidence = total weight / (total weight + 10).
- A score has enough reviews when at least min_ratings reviews count for it. With fewer, the site still shows the score, but in grey. Such aspects are under "Not rated enough yet", which is closed at first.
- An aspect that nobody rated has no score. A neighbourhood where no review rates anything has no score at all.
- Scores are stored. They are worked out again when a review with stars is published, edited, deleted, removed, restored or voted on, when a ban starts or ends, when a setting changes, and when an aspect is switched off or on. Age counts as it is at that moment.
- After a ban ends by itself, the reviews of that person count again within ten minutes.

**Example:** A review gives night safety 5 and phone safety 3, says "Lovely, but watch your phone", and has 40 net votes. Its vote factor is 41. A second review gives night safety 2 and has no votes, so its factor is 1. Both people have the same trust and wrote on the same day. Night safety is (41 × 5 + 1 × 2) / 42 = 4.9. Phone safety is 3, from one review. The first review has a mean of 4, so overall is (41 × 4 + 1 × 2) / 42 = 4.0. With min_ratings at 3, all three scores are grey.

## Sorting
- new: created_at, newest first
- top: score, then created_at
- hot: `sign(score)*log10(max(|score|,1)) + unix_seconds/45000`
- Ties: higher id first. Thread replies: score, then oldest first.

## Bans
- Platform-wide. A banned user can log in and read, but cannot write, upload images, vote or report.
- A banned user can still request and use a password reset. The ban stays active.
- The nth ban that was not lifted lasts `ban_base_days * 2^(n-1)` days. When n > max_timed_bans it is permanent.
- Active: lifted_at is null, and ends_at is null or in the future.
- Only an active ban can be lifted.
- Only the owner can ban an admin or lift an admin's ban.

## Guests
A guest can see the city list, the map, and reviews with their images in open cities without logging in. Everything else needs an account.

## Cities
A locked city is listed but its neighbourhoods cannot be opened, and nobody can review them or reply there.
A locked neighbourhood stays on the map without a score. It cannot be opened or reviewed either.
Admins can add, rename and delete neighbourhoods in a locked city too. A city needs at least one before it can open.
New cities and neighbourhoods start locked. Their address names never change.
A neighbourhood with reviews or cats cannot be deleted, only locked. A city can be deleted while it has no neighbourhoods and no admin ever had a permission for it.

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
- People can report reviews, replies, cats and other people, but not themselves or what is theirs, and each thing only once.
- Upholding a report removes the review or reply, hides the cat or bans the person. It also answers the other open reports about the same thing.
- An admin can decide again later. Taking a decision back shows the review, reply or cat again, or lifts the ban.
- Everyone who reported gets the decision, never the name of the admin. The reported person never learns who reported them.
- An admin neither sees nor decides reports about themselves or what they wrote. Only the owner does.
- reports.review counts per city for reviews, replies and cats. People belong to no city, so reports about them need it for every city, and upholding one also needs users.ban.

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
