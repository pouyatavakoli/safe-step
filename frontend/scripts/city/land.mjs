// Works out what covers each neighbourhood, from OpenStreetMap shapes.
/** The ground a tag describes, or null when the map does not care about it. */
function groundOf({ leisure, landuse, natural, aeroway, amenity, access }) {
  if (natural === "water") return "water";
  if (natural === "bare_rock" || natural === "scree" || natural === "scrub" || natural === "heath" || landuse === "quarry") return "rock";
  if (leisure === "park" || leisure === "garden" || leisure === "golf_course" || landuse === "forest" || natural === "wood") return access === "private" ? null : "green";
  if (landuse === "farmland" || landuse === "orchard" || landuse === "meadow") return "farm";
  if (landuse === "industrial" || landuse === "military" || landuse === "railway") return landuse === "railway" ? "rail" : "industry";
  if (landuse === "retail" || landuse === "commercial" || amenity === "marketplace") return "market";
  if (aeroway === "aerodrome") return "airport";
  if (amenity === "university") return "campus";
  if (leisure === "stadium" || leisure === "sports_centre") return "sport";
  if (landuse === "cemetery") return "rest";
  return null;
}

const contains = (ring, x, y) => {
  let inside = false;
  for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
    const [ax, ay] = ring[i];
    const [bx, by] = ring[j];
    if (ay > y !== by > y && x < ((bx - ax) * (y - ay)) / (by - ay) + ax) inside = !inside;
  }
  return inside;
};
const boxOf = (ring) => [Math.min(...ring.map((p) => p[0])), Math.min(...ring.map((p) => p[1])), Math.max(...ring.map((p) => p[0])), Math.max(...ring.map((p) => p[1]))];

/**
 * The share of each kind of ground in each tile, from 0 to 1.
 * `tiles` hold rings on the board. `toBoard` turns [longitude, latitude] into a point on the board.
 */
export function groundShares(tiles, elements, toBoard, step = 2) {
  const shapes = [];
  for (const element of elements) {
    const ground = groundOf(element.tags ?? {});
    if (!ground) continue;
    const lines = element.type === "way" ? [element.geometry] : element.members.filter((m) => m.role !== "inner" && m.geometry).map((m) => m.geometry);
    for (const line of lines) {
      const ring = line.filter(Boolean).map((p) => toBoard([p.lon, p.lat]));
      if (ring.length > 2) shapes.push({ ground, ring, box: boxOf(ring) });
    }
  }
  return tiles.map(({ rings }) => {
    const [left, top, right, bottom] = boxOf(rings[0]);
    const near = shapes.filter(({ box }) => box[0] < right && box[2] > left && box[1] < bottom && box[3] > top);
    const count = {};
    let all = 0;
    // Small tiles need closer points to be measured fairly.
    const gap = Math.min(step, Math.sqrt(((right - left) * (bottom - top)) / 300));
    for (let x = left; x < right; x += gap)
      for (let y = top; y < bottom; y += gap) {
        if (!contains(rings[0], x, y)) continue;
        all++;
        for (const ground of new Set(near.filter((s) => contains(s.ring, x, y)).map((s) => s.ground))) count[ground] = (count[ground] ?? 0) + 1;
      }
    return Object.fromEntries(Object.entries(count).map(([ground, n]) => [ground, n / all]));
  });
}

const features = { park: ["green", 0.12], farm: ["farm", 0.1], factory: ["industry", 0.1], train: ["rail", 0.05], market: ["market", 0.1], campus: ["campus", 0.08], sport: ["sport", 0.05], water: ["water", 0.02] };

/**
 * Chooses the colour of each tile from what covers it, and lists what stands out there.
 * Streets of homes have two fitting colours. They take the one that fewer neighbours use, so borders stay clear.
 * `old`, `hills` and `ruins` are sets of slugs: the old town, tiles that climb a mountain, and tiles over an ancient city.
 */
export function chooseLand(tiles, shares, { old, hills, ruins }) {
  const corners = tiles.map((tile) => new Set(tile.rings.flat().map(String)));
  const neighbours = tiles.map((_, i) => tiles.map((_, j) => j).filter((j) => j !== i && [...corners[i]].some((corner) => corners[j].has(corner))));
  const has = shares.map((share) => Object.entries(features).filter(([, [ground, least]]) => (share[ground] ?? 0) >= least).map(([name]) => name));
  const land = tiles.map((tile, i) => {
    const share = shares[i];
    if (hills.has(tile.slug)) return "stone";
    if ((share.green ?? 0) >= 0.25) return "forest";
    if ((share.farm ?? 0) >= 0.1) return "wheat";
    if ((share.industry ?? 0) >= 0.2 || (share.airport ?? 0) >= 0.2 || (share.rail ?? 0) >= 0.2) return "sand";
    if ((share.market ?? 0) >= 0.2) return "brick";
    if ((share.green ?? 0) >= 0.09) return "meadow";
    return null;
  });
  tiles.forEach((tile, i) => {
    if (land[i]) return;
    const options = old.has(tile.slug) ? ["brick", "sand"] : ["wheat", "sand", "meadow", "brick"];
    const used = (option) => neighbours[i].filter((j) => land[j] === option).length;
    land[i] = options.reduce((best, option) => (used(option) < used(best) ? option : best));
  });
  return tiles.map((tile, i) => ({ ...tile, land: land[i], has: ruins.has(tile.slug) ? ["ruins", ...has[i]] : has[i] }));
}
