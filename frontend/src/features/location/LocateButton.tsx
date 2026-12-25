"use client";

import { MapPinIcon } from "@heroicons/react/24/outline";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { placePath } from "@/features/cities/cities";
import { useCityName } from "@/features/cities/useCityName";
import { usePlaceName } from "@/features/map/usePlaceName";
import { showPlace } from "@/features/map/useSelectedPlace";
import { useMessages } from "@/lib/i18n/client";
import { BuildingPicture } from "./BuildingPicture";
import { askPosition, hereStore, whereIs, type Failure, type Found } from "./locate";
import { locationMessages } from "./messages";

type Answer = Exclude<Found, { kind: "open" }> | { kind: "failed"; why: Failure };

/** Finds the neighbourhood where the visitor stands. It opens on the map, or a card says why it cannot. */
export function LocateButton({ city, className }: { /** The city that is on the screen. */ city: string; className: string }) {
  const t = useMessages(locationMessages);
  const router = useRouter();
  const [looking, setLooking] = useState(false);
  const [answer, setAnswer] = useState<Answer | null>(null);

  async function look() {
    if (looking) return;
    setAnswer(null);
    setLooking(true);
    try {
      const { longitude, latitude } = await askPosition();
      const found = await whereIs(longitude, latitude);
      hereStore.set(found.kind !== "far" && found.at ? { city: found.city, at: found.at } : null);
      if (found.kind !== "open") setAnswer(found);
      else if (found.city === city) showPlace(city, found.place);
      else router.push(placePath({ city_slug: found.city, neighborhood_slug: found.place }));
    } catch (reason) {
      setAnswer({ kind: "failed", why: reason === "refused" || reason === "slow" ? reason : "missing" });
    } finally {
      setLooking(false);
    }
  }

  return (
    <>
      <button type="button" aria-label={t.button} aria-busy={looking} onClick={() => void look()} className={className}>
        <MapPinIcon className={`size-5 ${looking ? "motion-safe:animate-bounce" : ""}`} />
      </button>
      <span aria-live="polite" className="sr-only">
        {looking && t.looking}
      </span>
      {answer && <AnswerCard answer={answer} onClose={() => setAnswer(null)} onAgain={() => void look()} />}
    </>
  );
}

/** The same card for every place that is not open yet, so that no city is a dead end. */
function AnswerCard({ answer, onClose, onAgain }: { answer: Answer; onClose: () => void; onAgain: () => void }) {
  const t = useMessages(locationMessages);
  const cityName = useCityName();
  const placeName = usePlaceName();
  const failed = answer.kind === "failed";
  const place = answer.kind === "building" && (answer.place ? t.both(placeName({ city_slug: answer.city, neighborhood_slug: answer.place }), cityName({ slug: answer.city })) : cityName({ slug: answer.city }));
  return (
    <Dialog title={failed ? t.failTitle[answer.why] : place ? t.buildingTitle(place) : t.outsideTitle} onClose={onClose}>
      <div className="grid gap-4">
        {!failed && <BuildingPicture className="w-full" />}
        <p>{failed ? t.failLead[answer.why] : place ? t.buildingLead : t.outsideLead}</p>
        <p className="text-sm text-muted">{t.private}</p>
        <div className="flex flex-wrap gap-2">
          {failed ? <Button onClick={onAgain}>{t.again}</Button> : <ButtonLink href="/cities">{t.openCities}</ButtonLink>}
        </div>
      </div>
    </Dialog>
  );
}
