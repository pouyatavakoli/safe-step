import type { Score } from "./types";

type Known = Score | null | undefined;

/** The scores that somebody gave, or null. An answer that an older version of the site saved on this device counts as none. */
export const knownScore = (score: Known): Score | null => (score?.aspects ? score : null);

/**
 * The overall score, or the one of an aspect such as `night`, when enough reviews stand behind it. Otherwise null.
 * The map, lists and sorting use only this, so a place with too few reviews is treated like one without a score.
 */
export function enoughScore(score: Known, key: "overall" | (string & {}) = "overall"): number | null {
  const known = knownScore(score);
  if (!known) return null;
  if (key === "overall") return known.enough ? known.overall : null;
  const aspect = known.aspects.find((one) => one.key === key);
  return aspect?.enough ? aspect.score : null;
}
