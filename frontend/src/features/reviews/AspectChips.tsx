"use client";

import { StarIcon } from "@heroicons/react/24/solid";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { AspectRating } from "@/lib/types";
import { reviewMessages } from "./messages";
import { useAspectName } from "./useAspects";

/** What a review rates, each with its stars as a number. */
export function AspectChips({ aspects }: { aspects: readonly AspectRating[] }) {
  const t = useMessages(reviewMessages);
  const format = useFormat();
  const nameOf = useAspectName();
  if (!aspects.length) return null;
  return (
    <ul className="my-1.5 flex flex-wrap gap-1.5">
      {aspects.map((rated) => (
        <li key={rated.aspect_id} className="inline-flex items-center gap-1.5 rounded-md bg-wash px-2 py-0.5 text-[13px] font-semibold text-ink">
          <span dir="auto">{nameOf(rated)}</span>{" "}
          <span className="inline-flex items-center gap-0.5">
            <StarIcon className="size-3.5 text-warn" />
            <span aria-hidden="true">{format.number(rated.stars)}</span>
            <span className="sr-only">{t.outOf(format.number(rated.stars))}</span>
          </span>
        </li>
      ))}
    </ul>
  );
}
