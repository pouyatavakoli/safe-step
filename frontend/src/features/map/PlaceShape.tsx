import type { Place } from "./city";
import { bounds, outline } from "./geometry";

/** A neighbourhood's own shape, small, with a little depth. */
export function PlaceShape({ place, className = "h-16 w-[72px]" }: { place: Place; className?: string }) {
  const { left, top, right, bottom } = bounds(place.rings.flat());
  const edge = Math.max(right - left, bottom - top) * 0.08;
  const path = outline(place.rings);
  return (
    <svg viewBox={`${left - edge} ${top - edge} ${right - left + 2 * edge} ${bottom - top + 3 * edge}`} className={`shrink-0 ${className}`} aria-hidden="true">
      <path d={path} transform={`translate(0 ${edge})`} fill={`var(--${place.land}-side)`} />
      <path d={path} fill={`var(--${place.land})`} />
    </svg>
  );
}
