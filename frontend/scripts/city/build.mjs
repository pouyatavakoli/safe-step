// Turns OpenStreetMap neighbourhoods into the tiles of one city.
//   node scripts/city/build.mjs hamedan          writes the shapes and the names
//   node scripts/city/build.mjs hamedan --list   only lists what OpenStreetMap has, to fill in the settings
// Downloads stay in scripts/city/data, which git ignores. Delete them to get fresh ones.
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { chooseLand, groundShares } from "./land.mjs";

const here = dirname(fileURLToPath(import.meta.url));
const maps = join(here, "../../src/features/cities/maps");
const data = join(here, "data");
const [slug, option] = process.argv.slice(2);
if (!slug) throw new Error("Name a city, such as: node scripts/city/build.mjs hamedan");
/** See scripts/city/settings.d.ts for what each setting means. */
const { box, width, detail, names, skip = [], old = [], hills = [], ruins = [], land = {} } = (await import(`./${slug}.mjs`)).default;
const [west, south, east, north] = box;

/* Download */
mkdirSync(data, { recursive: true });
async function overpass(name, query) {
  const file = join(data, `${slug}-${name}.json`);
  if (!existsSync(file)) {
    const response = await fetch("https://overpass-api.de/api/interpreter", {
      method: "POST",
      headers: { "user-agent": "city-shapes/1.0" },
      body: new URLSearchParams({ data: `[out:json][timeout:90][bbox:${south},${west},${north},${east}];${query}out geom;` }),
    });
    if (!response.ok) throw new Error(`Overpass answered ${response.status}. Wait a minute and try again.`);
    writeFileSync(file, await response.text());
  }
  return JSON.parse(readFileSync(file, "utf8")).elements;
}
const relations = await overpass("shapes", 'rel[boundary=administrative][admin_level~"^(9|11)$"];');
const ground = await overpass("land", '(nwr[landuse];nwr[leisure~"park|garden|golf_course|stadium|sports_centre"];nwr[natural~"water|wood|bare_rock|scree|scrub|heath"];nwr[aeroway=aerodrome];nwr[amenity~"university|marketplace"];);');

const wanted = relations.filter((relation) => relation.tags.admin_level === "11" && !skip.includes(relation.id));
if (option === "--list") {
  for (const { id, tags } of wanted) console.log(id, tags.name ?? "?", "|", tags["name:en"] ?? "?");
  process.exit();
}

/* Shapes. Neighbours share their borders, so all of them are simplified together. Where shapes overlap, the smallest one wins. */
const run = (tool, args) => execFileSync("npx", ["--yes", tool, ...args], { stdio: ["ignore", "pipe", "inherit"], maxBuffer: 1e9 });
const file = (name) => join(data, `${slug}-${name}`);
writeFileSync(file("in.json"), JSON.stringify({ elements: [...wanted, ...relations.filter((relation) => relation.tags.admin_level === "9")] }));
writeFileSync(file("in.geojson"), run("osmtogeojson", ["-m", file("in.json")]));
const converted = JSON.parse(readFileSync(file("in.geojson"), "utf8")).features.filter(({ geometry }) => geometry.type.includes("Polygon"));
writeFileSync(file("places.geojson"), JSON.stringify({ type: "FeatureCollection", features: converted.filter(({ properties }) => properties.admin_level === "11") }));
run("mapshaper", [file("places.geojson"), "-snap", "-clean", "overlap-rule=min-area", "-simplify", `interval=${detail}`, "keep-shapes", "-filter-slivers", "-o", file("out.geojson"), "force"]);
run("mapshaper", [file("out.geojson"), "-points", "inner", "-o", file("points.geojson"), "force"]);
const read = (name) => JSON.parse(readFileSync(file(name), "utf8")).features.filter(({ geometry }) => geometry);
const idOf = ({ id, properties }) => Number(String(properties.id ?? properties["@id"] ?? id).split("/").pop());

/* The board: `width` units wide, with north at the top. */
const across = width / (east - west);
const down = across / Math.cos((((north + south) / 2) * Math.PI) / 180);
const toBoard = ([longitude, latitude]) => [Math.round((longitude - west) * across * 10) / 10, Math.round((north - latitude) * down * 10) / 10];
const contains = (ring, [x, y]) => {
  let inside = false;
  ring.forEach(([ax, ay], i) => {
    const [bx, by] = ring.at(i - 1);
    if (ay > y !== by > y && x < ((bx - ax) * (y - ay)) / (by - ay) + ax) inside = !inside;
  });
  return inside;
};
const digits = (text) => text.replace(/[۰-۹]/g, (digit) => "۰۱۲۳۴۵۶۷۸۹".indexOf(digit));
const districts = converted
  .filter(({ properties }) => properties.admin_level === "9" && /\d/.test(digits(properties.name ?? "")))
  .map(({ properties, geometry }) => ({ number: Number(digits(properties.name).match(/\d+/)[0]), polygons: geometry.type === "Polygon" ? [geometry.coordinates] : geometry.coordinates }));

const inner = new Map(read("points.geojson").map((feature) => [idOf(feature), feature.geometry.coordinates]));
for (const { id, tags } of wanted) if (!inner.has(id)) console.log(`Left out, because another shape covers it: ${id} ${tags.name ?? "?"}`);
const area = (ring) => Math.abs(ring.reduce((sum, [x, y], i) => sum + ring.at(i - 1)[0] * y - x * ring.at(i - 1)[1], 0) / 2);
const missing = [];
const tiles = read("out.geojson").map((feature) => {
  const id = idOf(feature);
  const { type, coordinates } = feature.geometry;
  const point = inner.get(id);
  const [en, fa] = names[id] ?? [feature.properties["name:en"], feature.properties.name];
  if (!en || !fa) missing.push(`${id} ${fa ?? "?"} | ${en ?? "?"}`);
  const district = districts.find(({ polygons }) => polygons.some(([outer]) => contains(outer, point)))?.number;
  return {
    slug: (en ?? "").toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, ""),
    en,
    fa,
    ...(district && { district }),
    centre: toBoard(point),
    rings: (type === "Polygon" ? [coordinates] : coordinates).map(([outer]) => outer.slice(0, -1).map(toBoard)).sort((a, b) => area(b) - area(a)),
  };
});
if (missing.length) throw new Error(`Add these names to scripts/city/${slug}.mjs, or skip them:\n${missing.join("\n")}`);
// Places with the same name get the number of their district in the address.
const shared = tiles.filter((tile) => tile.district && tiles.some((other) => other !== tile && other.slug === tile.slug));
for (const tile of shared) tile.slug += `-${tile.district}`;
const twice = tiles.filter((tile) => tiles.some((other) => other !== tile && other.slug === tile.slug));
if (twice.length) throw new Error(`These names are used twice:\n${twice.map((tile) => `${tile.slug} ${tile.fa} at ${tile.centre}`).join("\n")}`);

/* Colours */
for (const [name, list] of Object.entries({ old, hills, ruins, land: Object.keys(land) })) {
  for (const place of list) if (!tiles.some((tile) => tile.slug === place)) throw new Error(`"${place}" in ${name} is not a neighbourhood`);
}
const neighborhoods = chooseLand(tiles, groundShares(tiles, ground, toBoard), { old: new Set(old), hills: new Set(hills), ruins: new Set(ruins) })
  .map(({ slug: place, en, fa, district, centre, land: colour, has, rings }) => ({ slug: place, en, fa, district, centre, land: land[place] ?? colour, has, rings }))
  .sort((a, b) => a.slug.localeCompare(b.slug));
writeFileSync(join(maps, `${slug}.json`), JSON.stringify({ source: "OpenStreetMap contributors", licence: "ODbL 1.0", neighborhoods }));

const namesFile = join(maps, "names.json");
const all = JSON.parse(readFileSync(namesFile, "utf8"));
all[slug] = Object.fromEntries(neighborhoods.map(({ slug: place, en, fa, district }) => [place, district ? [en, fa, district] : [en, fa]]));
writeFileSync(namesFile, JSON.stringify(all));

const areas = neighborhoods.map(({ rings }) => area(rings[0])).sort((a, b) => a - b);
const points = neighborhoods.flatMap(({ rings }) => rings.flat());
console.log(`${neighborhoods.length} neighbourhoods, ${points.length} points, middle tile ${Math.round(areas[areas.length >> 1])} square units`);
console.log(`On the board: ${["x", "y"].map((axis, i) => `${axis} ${Math.min(...points.map((p) => p[i]))} to ${Math.max(...points.map((p) => p[i]))}`).join(", ")}`);
console.log(`Landmarks: at = (longitude, latitude) => [(longitude - ${west}) * ${across.toFixed(2)}, (${north} - latitude) * ${down.toFixed(2)}]`);
