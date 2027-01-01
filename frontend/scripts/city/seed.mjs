// Writes the cities and neighbourhoods that the Go server creates on a new database.
//   node scripts/city/seed.mjs
// The names come from the maps, and the open places from the sample data, so both always match the site.
import { readFileSync, writeFileSync } from "node:fs";
import ts from "typescript";

const file = (path) => new URL(path, import.meta.url);
const names = JSON.parse(readFileSync(file("../../src/features/cities/maps/names.json"), "utf8"));

// Not every build of Node.js reads TypeScript by itself.
const { outputText } = ts.transpileModule(readFileSync(file("../../src/sample/data.ts"), "utf8"), { compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ESNext } });
const { openSlugs } = await import(`data:text/javascript;base64,${Buffer.from(outputText).toString("base64")}`);

/** The middle of each city. */
const cities = [
  { slug: "tehran", name: "Tehran", latitude: 35.7, longitude: 51.389 },
  { slug: "hamedan", name: "Hamedan", latitude: 34.798, longitude: 48.515 },
  { slug: "shiraz", name: "Shiraz", latitude: 29.61, longitude: 52.531 },
];

const forgotten = Object.keys(names).filter((slug) => !cities.some((city) => city.slug === slug));
if (forgotten.length) throw new Error(`Add these cities to scripts/city/seed.mjs: ${forgotten.join(", ")}`);

const rows = cities.map((city) => {
  const places = Object.entries(names[city.slug]).map(([slug, [name, , district]]) => ({ slug, name, district }));
  const unknown = [...(openSlugs[city.slug] ?? [])].filter((slug) => !places.some((place) => place.slug === slug));
  if (unknown.length) throw new Error(`No such places in ${city.name}: ${unknown.join(", ")}`);
  return {
    ...city,
    neighborhoods: places.map(({ slug, name, district }) => {
      // A name is unique in its city, so places that share one also get their district, and a number when even that is the same.
      const twins = places.filter((other) => other.slug !== slug && other.name === name);
      const number = twins.some((other) => other.district === district) ? `, ${slug.split("-").pop()}` : "";
      return { slug, name: twins.length ? `${name} (District ${district}${number})` : name, open: openSlugs[city.slug]?.has(slug) ?? false };
    }),
  };
});

// One place on each line keeps changes easy to read.
const text = rows
  .map(({ neighborhoods, ...city }) => `  {\n    ${JSON.stringify(city).slice(1, -1)},\n    "neighborhoods": [\n${neighborhoods.map((place) => `      ${JSON.stringify(place)}`).join(",\n")}\n    ]\n  }`)
  .join(",\n");
writeFileSync(file("../../../backend/internal/service/seed/cities.json"), `[\n${text}\n]\n`);
for (const { name, neighborhoods } of rows) console.log(`${name}: ${neighborhoods.length} places, ${neighborhoods.filter((place) => place.open).length} open`);
