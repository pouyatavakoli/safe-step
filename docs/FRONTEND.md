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
- `e2e/journeys.spec.ts` follows people through the site: exploring, voting, rating, writing, reporting and running it as an admin.
- `e2e/pages.spec.ts` opens every page in English and Persian, on a desktop and a phone. It fails on accessibility problems that WCAG 2.2 AA tools can find, and on pages wider than the screen. Add new pages to its list.
- `e2e/touch.spec.ts` uses real touches. It checks seven sizes of phones and tablets for sideways scrolling, buttons lower than 44 px and letters that make a phone zoom in.
- Each browser test gets its own data through the `sample_store` cookie, so tests run at the same time without disturbing each other.

## Connect the Go server

1. Build the endpoints below, with the JSON in `frontend/src/lib/types.ts`. `frontend/src/sample/handler.ts` shows every rule and error.
2. Errors look like `{"error": {"code": "not_found", "message": "..."}}`. `frontend/src/lib/api.ts` lists the codes.
3. Keep the login in an `httpOnly` cookie named `session`.
4. Set `API_URL` to the server, leave out `SAMPLE_API`, then build and start the site.

## Map shapes

`frontend/src/features/map/tehran.json` holds the 22 districts' 372 neighbourhoods.

- `land` is the colour of a tile and `has` lists what stands out there. `frontend/scripts/city/land.mjs` works both out from the parks, farms, factories and railways in OpenStreetMap.
- `tehranLandmarks.ts` holds the landmarks and their real positions. `landmarks.tsx` holds their drawings, `drawings.tsx` the small pieces.
- `emblems.tsx` holds the carvings on locked tiles, all from Iran before the common era.

- The outlines come from OpenStreetMap, under the ODbL licence. Every map must show "© OpenStreetMap contributors".
- Shared borders were simplified together, so neighbouring tiles have no gaps between them.
- Points are already projected to board units, with north at the top. They are not latitude and longitude.
- `slug` joins a shape to a neighbourhood in the API. When two places share a name, the slug ends with the district number.
- `land` only chooses the colour and drawings of a tile. It says nothing about safety.

## Phones

- `useCamera.ts` moves the map. While fingers move, only a CSS transform changes, and the browser slides a picture that is already drawn. React draws a sharp one when they stop. Do not set React state for every move.
- Tiles outside the view, and tiles too small to see, have no small drawings.
- `Sheet.tsx` is a panel beside the page on wide screens and a sheet to drag on phones. `TabBar.tsx` is the bar at the bottom of phones.
- `--head` and `--bar` in `globals.css` are the heights of the header and the bar, with room for the notch.

## Cats and donations

- `features/cats/costumes.tsx` holds what each cat wears, and `CatArt.tsx` holds the five poses. A new cat needs a costume, a name with a story, and a price.
- `POST /api/donations` answers with `pay_url`, the payment provider's page. The provider sends people back to `/cats/result/{id}`. The site never asks for card details.
- The server must learn the result from the provider itself, never from the browser. `POST /api/sample/payments/{id}` and `/cats/pay/{id}` stand in for the provider and work only with `SAMPLE_API=1`.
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
| `POST /api/me/delete` | Delete the account. Needs the password. Posts stay with an empty `author` |
| `PUT /api/me/cities/{id}` | Link to a city |
| `GET /api/notifications?limit&offset`, `POST /api/notifications/read` | Replies, removed posts and application answers. The second marks all as read. `GET /api/me` holds `unread_count` |
| `GET /api/me/ratings` | Own ratings |
| `POST /api/me/application` | Apply to become an admin |
| `GET /api/users/{id}`, `GET /api/users/{id}/contents` | Public profile |
| `GET /api/cities`, `GET /api/cities/{slug}/map` | Cities, and the status and scores of all tiles |
| `GET /api/neighborhoods/{slug}` | Scores, safety summary and own rating |
| `PUT`, `DELETE /api/neighborhoods/{slug}/rating` | Rate |
| `GET /api/neighborhoods/{slug}/contents?kind&sort&limit&offset` | Posts |
| `POST /api/neighborhoods/{slug}/contents` | Write |
| `GET /api/contents/{id}/thread`, `POST /api/contents/{id}/replies` | Replies |
| `GET /api/contents/{id}` | One post, for its own page |
| `PATCH`, `DELETE /api/contents/{id}` | Edit or delete own content |
| `PUT /api/contents/{id}/vote` | Vote with `1`, `-1`, or `0` to clear |
| `POST /api/contents/{id}/reports` | Report |
| `GET /api/cats/shop` | Prices, lengths of stay, limits for gifts, and the places left in each open neighbourhood |
| `POST /api/donations` | Start a gift (`kind: "gift"`, `amount`), add time (`kind: "extend"`, `cat_id`, `days`) or a cat (`kind: "cat"`, `breed`, `name`, `neighborhood_slug`, `activity`, `days`), with `anonymous`. Answers `{id, pay_url}`, or 409 when the neighbourhood is full |
| `GET /api/donations/{id}` | Own donation and its status |
| `GET /api/cities/{slug}/cats` | Cats that live on the map now |
| `GET /api/cats/friends` | The same cats, and the people who gave and may be named |
| `GET /api/me/cats`, `PATCH /api/cats/{id}` | Own cats. Change the name, neighbourhood, activity or `anonymous` |
| `GET /api/admin/cats`, `PATCH /api/admin/cats/{id}` | All cats. Rename, or hide with a reason |
| `GET /api/admin/income`, `PUT /api/admin/cats/prices/{breed}` | Money that arrived, and prices |
| `GET /api/safety/dimensions` | Choices for safety notes |
| `GET`, `PATCH /api/admin/neighborhoods` | List, open and lock |
| `POST /api/admin/cities`, `PATCH /api/admin/cities/{id}` | Add, open and lock |
| `GET /api/admin/stats`, `GET /api/admin/activity` | Overview |
| `GET /api/admin/reports`, `POST /api/admin/reports/{id}/resolve` | Reports |
| `PATCH /api/admin/contents/{id}` | Remove or restore a post, with a reason |
| `GET /api/admin/users`, `POST`, `DELETE /api/admin/users/{id}/ban` | Users and bans |
| `GET /api/admin/applications`, `POST /api/admin/applications/{id}/decide` | Applications |
| `GET /api/admin/team`, `POST /api/admin/team/{id}/grants`, `DELETE /api/admin/grants/{id}` | Permissions |
| `PATCH /api/admin/safety/dimensions/{id}`, `POST /api/admin/safety/dimensions/{id}/options`, `PATCH /api/admin/safety/options/{id}` | Safety choices |
| `GET /api/admin/settings`, `PUT /api/admin/settings/{key}` | Score settings |

The backend needs one change before it can serve all of this: neighbourhoods have no `status` yet, only cities do.

## Languages

The site speaks English and Persian. The `locale` cookie holds the choice.

- Texts live in a `messages.ts` file beside the feature that uses them. The type check fails when a language misses a text.
- To add a language, add it to `locales` in `src/lib/i18n/index.ts`. The type check then lists every file that needs its texts.
- Use `ms-`, `me-`, `start` and `end` instead of left and right, so pages also work from right to left.
- Format numbers and dates with `useFormat()`.
