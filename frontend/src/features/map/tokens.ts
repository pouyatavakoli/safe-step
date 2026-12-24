import type { Point } from "./geometry";

export type TokenInput = { slug: string; at: Point; name: string; /** Room around the centre, in board units. */ room: number };
export type TokenLayout = { scale: number; nameSize: number; nameShown: boolean };

type Box = { left: number; top: number; right: number; bottom: number; slug: string };
const overlaps = (a: Box, b: Box) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;

/**
 * Sizes tokens for the current zoom, and hides names that would cover another name or token.
 * The first tokens win, so the chosen place should come first.
 */
export function layoutTokens(tokens: readonly TokenInput[], zoom: number): Map<string, TokenLayout> {
  const size = Math.min(1.5, (1.45 / zoom) ** 0.6);
  const scaleOf = ({ room }: TokenInput) => Math.min(size, 1.35) * Math.max(0.68, Math.min(1, room / 14));
  const taken: Box[] = tokens.map((token) => {
    const m = scaleOf(token);
    const [x, y] = token.at;
    return { left: x - 13 * m, top: y - 13 * m, right: x + 13 * m, bottom: y + 15 * m, slug: token.slug };
  });

  return new Map(
    tokens.map((token) => {
      const scale = scaleOf(token);
      const [x, y] = token.at;
      const half = (token.name.length * 5.1 * size) / 2 + 2;
      const line = y + 25 * scale;
      const box = { left: x - half, right: x + half, top: line - 8 * size, bottom: line + 3 * size, slug: token.slug };
      const nameShown = !taken.some((other) => other.slug !== token.slug && overlaps(other, box));
      if (nameShown) taken.push(box);
      return [token.slug, { scale, nameSize: (9 * size) / scale, nameShown }];
    }),
  );
}
