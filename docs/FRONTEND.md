# Front End

The website lives in `frontend/`. It uses Next.js, TypeScript and Tailwind CSS.

## Run it

| Command | What it does |
|---|---|
| `make web` | Starts the site. `/api/*` goes to `API_URL` |
| `make web-sample` | Starts the site with sample data. It needs no Go server and no database |
| `make web-check` | Runs lint, type check, unit tests and the build |
| `make web-e2e` | Builds the site with sample data and tests it in a real browser |

Before the first `make web-e2e`, run `npx playwright install chromium` in `frontend/`.

`API_URL` and `SAMPLE_API` are read when the site is built, so set them for `npm run build` as well as `npm run start`.

## Tests

- Unit tests stand beside the code in `src/`. They use the sample API through `src/test/api.ts`.
- `e2e/journeys.spec.ts` follows people through the site: exploring, voting, writing reviews, reporting and running it as an admin.
- `e2e/pages.spec.ts` opens every page in English and Persian, on a desktop and a phone. It fails on accessibility problems that WCAG 2.2 AA tools can find, and on pages wider than the screen. Add new pages to its list.
- `e2e/press.spec.ts` presses every control on every page as a guest, a member and the owner. Each press must change something. Add new pages to its lists.
- `e2e/text.spec.ts` finds words that are cut or cover each other, at five sizes in both languages.
- `e2e/touch.spec.ts` uses real touches. It checks seven sizes of phones and tablets for sideways scrolling, buttons lower than 44 px and letters that make a phone zoom in.
- Each browser test gets its own data through the `sample_store` cookie, so tests run at the same time without disturbing each other.

## Connect the Go server

1. Build the endpoints below, with the JSON in `frontend/src/lib/types.ts`. `frontend/src/sample/handler.ts` shows every rule and error.
2. Errors look like `{"error": {"code": "not_found", "message": "..."}}`. `frontend/src/lib/api.ts` lists the codes.
3. Keep the login in an `httpOnly` cookie named `session`.
4. Set `SITE_URL` to the public address of the site, such as `https://example.org`. Shared links need it to show a picture.
5. Set `API_URL` to the server, leave out `SAMPLE_API`, then build and start the site.

## Map shapes

`frontend/src/features/cities/maps/` has one shape file for each city, and `names.json` with the names of all neighbourhoods. A page loads only the shapes of the city it shows. Lists and search need only the names.

Names and slugs are unique inside one city, so a neighbourhood is always a pair: `city_slug` and `neighborhood_slug`. `cities.ts` builds addresses from it, such as `/tehran?place=bazaar`. `/` opens the city a visitor saw last.


- `land` is the colour of a tile and `has` lists what stands out there. `frontend/scripts/city/land.mjs` works both out from the parks, farms, factories and railways in OpenStreetMap.
- A landmarks file for each city, such as `tehranLandmarks.ts`, holds the real positions. `landmarks.tsx` holds their drawings, `drawings.tsx` the small pieces.
- `components/SearchField.tsx` is the only search field. `lib/text.ts` decides what matches and what is marked, and `lib/useFilter.ts` keeps searches and filters in the address. `features/search` is the search in the header.
- `Loading` in `components/Status.tsx` is the only loading state. It shows `Rosette`, the carved rosette of Persepolis, after 200 ms.
- `useGate` runs an action that needs an account. It asks guests before they go to login. A page that needs an account shows `LoginNeeded` from `components/AskLogin.tsx`, so nothing jumps to login by itself.
- `Table` in `components/Table.tsx` measures itself. When it does not fit, each row becomes a card, so every `<td>` needs `data-label`.
- `BackButton`, `Steps` and `CloseButton` in `components/` are the only buttons for moving around. `lib/trail.ts` knows whether going back stays on the site.
- `features/location` finds the neighbourhood around the visitor. The position stays on the device. `cities/world.ts` holds the place of each city in the world, also for cities without a map.
- `placing.ts` decides where scores, names, landmarks and cats stand, so that none covers another. Give a new landmark its size there. Names without room are left out, so `PlaceTag` in `Board.tsx` shows the name of the place under the mouse or the keyboard.

- The outlines come from OpenStreetMap, under the ODbL licence. Every map must show "© OpenStreetMap contributors".
- Shared borders were simplified together, so neighbouring tiles have no gaps between them.
- Points are already projected to board units, with north at the top. They are not latitude and longitude.
- A city without a shape file, such as one that an admin added, gets a six-sided tile for each neighbourhood from `features/map/tiles.ts`. The tiles are in order of name and the map says that they do not show where places are. Names come from `name` in the answer of the API. Give `useCity` the areas of such a city.
- `slug` joins a shape to a neighbourhood in the API. When two places in one city share a name, the slug ends with the district number.
- `land` only chooses the colour and drawings of a tile. It says nothing about safety.

### Add a city

1. Write `frontend/scripts/city/<city>.mjs`. `settings.d.ts` beside it explains every setting. Tehran is older than the script and has no settings file.
2. Run `node scripts/city/build.mjs <city>` in `frontend/`. It downloads the shapes, says which names are missing, and writes the shapes and `names.json`. It fetches `osmtogeojson` and `mapshaper` with `npx`.
3. Write `maps/<city>Landmarks.ts` with real positions, and `horizon` for famous places far outside the city, and `maps/<city>.ts` with its mountains and sleeping cat.
4. Add one line to `maps` in `frontend/src/features/cities/cities.ts`, and the Persian name below it.
5. Add the city to the API. For the sample, that is `maps` in `sample/store.ts` and `openSlugs` in `sample/data.ts`. For the Go server, add its middle to `scripts/city/seed.mjs`, run `node scripts/city/seed.mjs` in `frontend/`, and then `make seed`.

6. Start the site with sample data and run `node scripts/share.mjs http://localhost:3000`. It makes the pictures for shared links.

No page needs a change.

## Sharing

- `lib/share.ts` gives a page its picture. A page sets its own title and sentence, and the root layout has the ones for all others.
- `components/useShare.ts` opens the share menu of a phone, or copies the link. `/shiraz?cat=12` opens the map with the card of one cat.

## Phones

- `useCamera.ts` moves the map. While fingers move, only a CSS transform changes, and the browser slides a picture that is already drawn. React draws a sharp one when they stop. Do not set React state for every move.
- Tiles outside the view, and tiles too small to see, have no small drawings.
- `Sheet.tsx` is a panel beside the page on wide screens and a sheet to drag on phones. `TabBar.tsx` is the bar at the bottom of phones.
- `--head` and `--bar` in `globals.css` are the heights of the header and the bar, with room for the notch.

## Cats and donations

- `features/cats/costumes.tsx` holds what each cat wears, and `CatArt.tsx` holds the five poses. A new cat needs a costume, a name with a story, and a price.
- `POST /api/donations` answers with `pay_url`, the payment provider's page. The provider sends people back to `/cats/result/{id}`. The site never asks for card details.
- The server must learn the result from the provider itself, never from the browser.
- `POST /api/sample/payments/{id}` and `/cats/pay/{id}` stand in for the provider.
- With `PAYMENTS=test` the Go server enables these endpoints and `/cats/pay/{id}` opens.
- With neither `SAMPLE_API=1` nor `PAYMENTS=test` the page is 404.
- The prices in the sample are examples.
- Cats on the map are small drawings of their own above the board. Do not move them into the board's SVG: a moving part in there makes the browser draw the whole map for every frame.
- Cats stand still when they are tiny, while the map moves, and for people who prefer less motion.

## Sample API

`frontend/src/sample/` answers `/api/*` in memory, with the rules in [RULES.md](RULES.md). Pages do not know which API they use, so connecting the Go server means starting the site without `SAMPLE_API=1`.

Sample accounts all use the password `walk-safely-1`:

| Email | Role |
|---|---|
| `owner@example.test` | Owner |
| `admin@example.test` | Admin for Tehran |
| `mina@example.test` | User with enough karma to apply |
| `neda@example.test` | User |
| `sara@example.test` | User who has not verified their email |
| `kian@example.test` | Banned user |

The reset and verify pages accept the token `sample-token`. Restarting the site resets all data.

## Endpoints the site expects

The T18 to T24 tasks define `/api/health`, `/api/auth/*`, `/api/me` and `/api/admin/me`. The rest are proposals for the backend. `frontend/src/lib/types.ts` holds the exact JSON.

| Endpoint | Use |
|---|---|
| `PATCH /api/me` | Change name and bio |
| `PUT /api/me/email`, `PUT /api/me/password` | Change them. Both need the current password: 403 when it is wrong |
| `POST /api/me/sessions/end-others` | Log out every other device |
| `POST /api/me/delete` | Delete the account. Needs the password. Reviews and replies stay with an empty `author`, but anonymous reviews are deleted |
| `PUT /api/me/cities/{id}` | Link to a city |
| `GET /api/notifications?limit&offset`, `POST /api/notifications/read` | Replies, removed reviews and application answers. The second marks all as read. `GET /api/me` holds `unread_count` |
| `POST /api/me/application` | Apply to become an admin |
| `GET /api/users/{id}`, `GET /api/users/{id}/contents?kind&limit&offset` | Public profile. `kind` is `posts` for reviews, also when it is missing, or `replies`. Only the person sees their own anonymous reviews there |
| `GET /api/cities`, `GET /api/cities/{slug}/map` | Cities, and the status and scores of all tiles. `score` is null when no review rates anything |
| `GET /api/aspects` | What a review can rate, in order |
| `GET /api/cities/{city}/neighborhoods/{slug}` | Overall score and the score of each aspect. `enough` is false while too few reviews count |
| `GET /api/cities/{city}/neighborhoods/{slug}/contents?aspect&sort&query&limit&offset` | Reviews. `aspect` is a key, such as `phone`, and gives only the reviews that rate it. `sort` is `hot`, `new` or `top` |
| `POST /api/cities/{city}/neighborhoods/{slug}/contents` | Write a review with `body`, `aspects` and `image_ids`. 400 when all three are empty |
| `POST /api/images` | Upload one JPEG or PNG as the raw body, at most 5 MB. Answers `{id, url}`. Put the `id` in `image_ids`. 409 when 20 images are waiting |
| `GET /api/images/{id}` | The picture. 404 for people who may not see it |
| `GET /api/contents/{id}/thread`, `POST /api/contents/{id}/replies` | Replies |
| `GET /api/contents/{id}` | One review, for its own page |
| `PATCH`, `DELETE /api/contents/{id}` | Edit or delete own content. Editing a review sends all of it again, and a reply only its `body` |
| `PUT /api/contents/{id}/vote` | Vote with `1`, `-1`, or `0` to clear |
| `POST /api/contents/{id}/reports`, `POST /api/cats/{id}/reports`, `POST /api/users/{id}/reports` | Report with a `reason` and `details`. 409 for the second time, 403 for what is your own |
| `GET /api/cats/shop` | Prices, lengths of stay, limits for gifts, and the places left in each open neighbourhood |
| `POST /api/donations` | Start a gift (`kind: "gift"`, `amount`), add time (`kind: "extend"`, `cat_id`, `days`) or a cat (`kind: "cat"`, `breed`, `name`, `city_slug`, `neighborhood_slug`, `activity`, `days`), with `anonymous`. Answers `{id, pay_url}`, or 409 when the neighbourhood is full |
| `GET /api/donations/{id}` | Own donation and its status. `pay_url` is the address to go on paying while the payment waits, for 15 minutes, and otherwise null |
| `GET /api/cities/{slug}/cats` | Cats that live on the map now |
| `GET /api/cats/friends` | The same cats, and the people who gave and may be named |
| `GET /api/me/cats`, `PATCH /api/cats/{id}` | Own cats. Change the name, neighbourhood, activity or `anonymous` |
| `GET /api/me/donations?limit&offset` | Own donations, with `pay_url` and `deleted_reason` |
| `GET /api/admin/cats`, `PATCH /api/admin/cats/{id}` | All cats. Change `name`, place, `activity` and `ends_at`, or hide with a reason |
| `GET /api/admin/donations?query&status`, `GET /api/admin/donations/{id}` | All donations, and one with its `events` |
| `POST /api/admin/donations/{id}/delete` | Delete with a `reason`. The record stays |
| `GET /api/admin/income`, `PUT /api/admin/cats/prices/{breed}` | Money that arrived, and prices |
| `GET`, `PATCH /api/admin/cities/{city}/neighborhoods` | List, open and lock |
| `POST /api/admin/cities/{city}/neighborhoods`, `PATCH`, `DELETE /api/admin/cities/{city}/neighborhoods/{id}` | Add up to 500 at once, rename, and delete unused ones |
| `POST /api/admin/cities`, `PATCH`, `DELETE /api/admin/cities/{id}` | Add, rename, open, lock, and delete empty ones |
| `GET /api/admin/stats`, `GET /api/admin/activity` | Overview |
| `GET /api/admin/reports?status&kind&query&limit&offset`, `POST /api/admin/reports/{id}/resolve` | Reports, `open` or `decided`, about a `post` (a review or reply), `cat` or `user`. `open_reports` counts the open reports about the same thing. `upheld` can change later |
| `GET /api/admin/contents?query&kind&aspect&status&city&limit&offset` | All reviews and replies in the cities of this admin. `kind` is `review` or `comment` |
| `PATCH /api/admin/contents/{id}` | Remove or restore a review or reply, with a reason |
| `GET /api/admin/users?query&status`, `POST`, `DELETE /api/admin/users/{id}/ban` | Users and bans |
| `GET /api/admin/applications`, `POST /api/admin/applications/{id}/decide` | Applications |
| `GET /api/admin/team`, `DELETE /api/admin/team/{id}`, `POST /api/admin/team/{id}/grants`, `DELETE /api/admin/grants/{id}` | Admins and their permissions. The first `DELETE` makes an admin an ordinary user |
| `GET`, `POST /api/admin/aspects`, `PATCH /api/admin/aspects/{id}` | Aspects, also those that are switched off. Add one with a `label`, or change `label` and `is_active`. Each answers with the whole list. 409 when the label exists |
| `GET /api/admin/settings`, `PUT /api/admin/settings/{key}` | Score settings |

## Installing and offline

- `features/pwa/sw.js` is the service worker, and `/sw.js` serves it with the time of the build on top. It runs only in production builds. A development server removes a worker that an earlier production run left at the same address.
- It saves the files under `/_next/static`, and a copy of the offline page in each language. It asks for pages without cookies, so a copy never holds an account.
- The map of a city that somebody opened is saved too, with the neighbourhoods they opened. `features/pwa/cities.ts` saves a whole city, lists what is on the device and removes it.
- Only the public addresses in `sw.js` are saved, and without the visitor's own votes. A new endpoint is never saved until you add it there. Think of accounts first.
- A saved answer has the header `X-Saved-At`. `lib/saved.ts` remembers it, so a page can say how old its scores are. Fresh answers replace saved ones as soon as there is a connection, and `useApi` and `usePages` ask again by themselves.
- A new version waits until the visitor presses the button in the notice.
- Logging out also removes the recent searches from the device. Whatever you store on the device for a person belongs there too.
- Browser tests block the service worker, except `e2e/pwa.spec.ts`.

## Languages

The site speaks English and Persian. The `locale` cookie holds the choice.

- Texts live in a `messages.ts` file beside the feature that uses them. The type check fails when a language misses a text.
- To add a language, add it to `locales` in `src/lib/i18n/index.ts`. The type check then lists every file that needs its texts.
- Use `ms-`, `me-`, `start` and `end` instead of left and right, so pages also work from right to left.
- Format numbers and dates with `useFormat()`.
