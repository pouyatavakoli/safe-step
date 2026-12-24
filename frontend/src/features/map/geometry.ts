export type Point = readonly [x: number, y: number];
export type Ring = readonly Point[];

/** Signed area. The sign says which way round the points go. */
export function area(ring: Ring): number {
  let sum = 0;
  ring.forEach(([x, y], i) => {
    const [nextX, nextY] = ring[(i + 1) % ring.length]!;
    sum += x * nextY - nextX * y;
  });
  return sum / 2;
}

export function contains(ring: Ring, [x, y]: Point): boolean {
  let inside = false;
  ring.forEach(([ax, ay], i) => {
    const [bx, by] = ring[(i || ring.length) - 1]!;
    if (ay > y !== by > y && x < ((bx - ax) * (y - ay)) / (by - ay) + ax) inside = !inside;
  });
  return inside;
}

/** Distance from a point to the nearest border of the shape. */
export function edgeDistance(ring: Ring, [x, y]: Point): number {
  let nearest = Infinity;
  ring.forEach(([ax, ay], i) => {
    const [bx, by] = ring[(i + 1) % ring.length]!;
    const dx = bx - ax;
    const dy = by - ay;
    const along = Math.max(0, Math.min(1, ((x - ax) * dx + (y - ay) * dy) / (dx * dx + dy * dy || 1)));
    nearest = Math.min(nearest, Math.hypot(x - ax - along * dx, y - ay - along * dy));
  });
  return nearest;
}

export function bounds(points: Iterable<Point>) {
  const box = { left: Infinity, top: Infinity, right: -Infinity, bottom: -Infinity };
  for (const [x, y] of points) {
    box.left = Math.min(box.left, x);
    box.right = Math.max(box.right, x);
    box.top = Math.min(box.top, y);
    box.bottom = Math.max(box.bottom, y);
  }
  return box;
}

/* The board is seen from the south and rises towards the mountains in the north. */
const squash = 0.76;
const slope = 0.11;
const flatFrom = 560;
const openLift = 7;
const thickness = { open: 17, locked: 11 };

export const liftAt = (centre: Point, open: boolean) => Math.max(0, (flatFrom - centre[1]) * slope) + (open ? openLift : 0);

export const project = ([x, y]: Point, lift = 0): Point => [x, y * squash - lift];

const pathOf = (ring: Ring) => `M${ring.map(([x, y]) => `${x.toFixed(1)} ${y.toFixed(1)}`).join("L")}Z`;
const clockwise = (ring: Ring): Ring => (area(ring) < 0 ? [...ring].reverse() : ring);

export const outline = (rings: readonly Ring[]) => rings.map(pathOf).join("");

/** The SVG paths of a thick tile: its face, and the side below it. */
export function raisedTile(rings: readonly Ring[], centre: Point, open: boolean) {
  const lift = liftAt(centre, open);
  const depth = open ? thickness.open : thickness.locked;
  let top = "";
  let side = "";
  for (const ring of rings) {
    const face = clockwise(ring.map((point) => project(point, lift)));
    const down = ([x, y]: Point): Point => [x, y + depth];
    top += pathOf(face);
    // The side is the lower face plus one wall for each edge, all wound the same way so that none cancel out.
    side += pathOf(face.map(down));
    face.forEach((a, i) => {
      const b = face[(i + 1) % face.length]!;
      side += pathOf(clockwise([a, b, down(b), down(a)]));
    });
  }
  return { top, side, lift };
}
