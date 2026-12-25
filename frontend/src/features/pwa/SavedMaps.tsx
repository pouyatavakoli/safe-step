"use client";

import { ArrowDownTrayIcon, CheckCircleIcon, TrashIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { Button } from "@/components/Button";
import { Progress } from "@/components/Stats";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { cityPath } from "@/features/cities/cities";
import { useCityName } from "@/features/cities/useCityName";
import { useFormat, useLocale, useMessages } from "@/lib/i18n/client";
import type { City } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { removeCity, saveCity, savedCities, type SavedCity } from "./cities";
import { pwaMessages } from "./messages";
import { canSave } from "./worker";

/** The cities that work without a connection, and those that could. */
export function SavedMaps({ className = "" }: { className?: string }) {
  const t = useMessages(pwaMessages);
  const nameOf = useCityName();
  const { data } = useApi<City[]>("/cities");
  const [saved, setSaved] = useState<SavedCity[] | null>(null);
  const look = useCallback(() => void savedCities().then(setSaved, () => {}), []);
  useEffect(look, [look]);
  const cities = data?.filter((city) => city.status === "open");
  // Some browsers cannot save. They get no promise that the page cannot keep.
  if (!cities?.length || !saved || !canSave()) return null;
  return (
    <section id="offline" aria-labelledby="offline-title" className={`card scroll-mt-20 ${className}`}>
      <h2 id="offline-title" className="text-lg">
        {t.maps}
      </h2>
      <p className="text-muted">{t.mapsLead}</p>
      <ul className="mt-2 divide-y divide-line">
        {cities.map((city) => (
          <Row key={city.slug} slug={city.slug} name={nameOf(city)} saved={saved.find((one) => one.slug === city.slug)} onChange={look} />
        ))}
      </ul>
    </section>
  );
}

function Row({ slug, name, saved, onChange }: { slug: string; name: string; saved?: SavedCity; onChange: () => void }) {
  const t = useMessages(pwaMessages);
  const format = useFormat();
  const locale = useLocale();
  const toast = useToast();
  const errorText = useErrorText();
  const [part, setPart] = useState<number | null>(null);

  async function save() {
    setPart(0);
    try {
      await saveCity(slug, locale, setPart);
      toast(t.citySaved(name));
    } catch (error) {
      toast(errorText(error));
    }
    setPart(null);
    onChange();
  }

  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3">
      <div className="min-w-0 flex-1 basis-40">
        <Link href={cityPath(slug)} className="font-semibold hover:underline">
          {name}
        </Link>
        {part !== null ? (
          <Progress label={t.saving(name)} value={Math.round(part * 100)} max={100} />
        ) : (
          <span className="flex flex-wrap items-center gap-x-1.5 text-sm text-muted">
            {saved?.whole && <CheckCircleIcon className="size-4 text-ok" />}
            {saved ? `${saved.whole ? t.whole : t.partly} · ${t.size(format.number(Math.max(0.1, Math.round(saved.bytes / 100_000) / 10)))} · ${format.date(saved.savedAt)}` : t.notSaved}
          </span>
        )}
      </div>
      <div className="flex gap-2">
        <Button size="sm" variant="plain" disabled={part !== null} aria-label={saved?.whole ? t.refreshCity(name) : t.saveCity(name)} onClick={() => void save()}>
          <ArrowDownTrayIcon className="size-5" />
          {part !== null ? t.busy : saved?.whole ? t.refresh : t.save}
        </Button>
        {saved && part === null && (
          <Button
            size="sm"
            variant="plain"
            aria-label={t.removeCity(name)}
            onClick={() =>
              void removeCity(slug).then(() => {
                toast(t.cityRemoved(name));
                onChange();
              })
            }
          >
            <TrashIcon className="size-5" />
          </Button>
        )}
      </div>
    </li>
  );
}
