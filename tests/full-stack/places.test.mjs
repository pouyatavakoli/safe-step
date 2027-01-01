// The seeded cities must match the maps of the site. Runs against the real Go API and PostgreSQL.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { before, test } from "node:test";

const site = process.env.SITE_URL ?? "http://127.0.0.1:3000";
const names = JSON.parse(readFileSync(new URL("../../frontend/src/features/cities/maps/names.json", import.meta.url), "utf8"));
const get = (path) => fetch(`${site}${path}`);

before(async () => {
  for (let i = 0; i < 120; i++) {
    if (await get("/api/health").then((answer) => answer.ok, () => false)) return;
    await new Promise((done) => setTimeout(done, 500));
  }
  assert.fail("The site did not reach the API");
});

for (const [city, places] of Object.entries(names)) {
  test(`every place on the map of ${city} is in the database`, async () => {
    const answer = await get(`/api/cities/${city}/map`);
    assert.equal(answer.status, 200);
    const areas = await answer.json();
    assert.deepEqual(areas.map((area) => area.slug).sort(), Object.keys(places).sort());
    for (const status of ["open", "locked"]) assert.ok(areas.some((area) => area.status === status), `${city} has no ${status} place`);
  });
}

test("the pages of the seeded cities open", async () => {
  for (const path of [...Object.keys(names).map((city) => `/${city}`), "/cities", "/neighborhoods"]) assert.equal((await get(path)).status, 200, path);
});
