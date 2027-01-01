import { useAspectName } from "@/features/reviews/useAspects";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { Content } from "@/lib/types";
import { moderationMessages } from "./moderationMessages";

/** A review or a reply in one line: its title, its text, its stars, or that it holds only pictures. */
export function useReviewName() {
  const t = useMessages(moderationMessages);
  const aspectName = useAspectName();
  const format = useFormat();
  const list = new Intl.ListFormat(useLocale(), { type: "unit", style: "short" });
  return ({ title, body, aspects, images }: Content) =>
    title || body || list.format(aspects.map((rated) => `${aspectName(rated)} ${format.number(rated.stars)}`)) || (images.length ? t.onlyPictures : t.gone);
}
