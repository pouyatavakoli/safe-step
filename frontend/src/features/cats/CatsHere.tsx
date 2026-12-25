"use client";

import { ButtonLink } from "@/components/Button";
import { useMessages } from "@/lib/i18n/client";
import type { Cat, PlaceRef } from "@/lib/types";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { catHomeLink } from "./rules";

/** The cats of one neighbourhood, for its panel. */
export function CatsHere({ place, cats, onCat }: { place: PlaceRef; cats: readonly Cat[]; onCat: (cat: Cat) => void }) {
  const t = useMessages(careMessages);
  return (
    <section>
      <h3 className="text-lg">{t.here}</h3>
      {cats.length ? (
        <ul className="mt-2 grid grid-cols-3 gap-2">
          {cats.map((cat) => (
            <li key={cat.id}>
              <button type="button" aria-label={t.meet(cat.name)} onClick={() => onCat(cat)} className="grid w-full justify-items-center rounded-lg bg-wash p-2 hover:bg-line">
                <CatPicture breed={cat.breed} activity={cat.activity} className="h-16 w-full" />
                <bdi className="max-w-full truncate text-sm font-semibold">{cat.name}</bdi>
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <p className="mt-1 text-muted">{t.none}</p>
      )}
      <ButtonLink href={catHomeLink(place)} variant="plain" className="mt-3">
        {t.inviteHere}
      </ButtonLink>
    </section>
  );
}
