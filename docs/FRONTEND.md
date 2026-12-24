# Front End

The website lives in `frontend/`. It uses Next.js, TypeScript and Tailwind CSS.

## Run it

| Command | What it does |
|---|---|
| `make web` | Starts the site. `/api/*` goes to `API_URL` |
| `make web-check` | Runs lint, type check, unit tests and the build |

## Map shapes

`frontend/src/features/map/tehran.json` holds the 22 districts' 372 neighbourhoods.

- The outlines come from OpenStreetMap, under the ODbL licence. Every map must show "© OpenStreetMap contributors".
- Shared borders were simplified together, so neighbouring tiles have no gaps between them.
- Points are already projected to board units, with north at the top. They are not latitude and longitude.
- `slug` joins a shape to a neighbourhood in the API. When two places share a name, the slug ends with the district number.
- `land` only chooses the colour and drawings of a tile. It says nothing about safety.
