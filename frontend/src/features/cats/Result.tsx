"use client";

import type { ReactNode } from "react";
import { ShareIcon } from "@heroicons/react/24/outline";
import { Button, ButtonLink } from "@/components/Button";
import { shared } from "@/components/messages";
import { useShare } from "@/components/useShare";
import { Loading, LoadError } from "@/components/Status";
import { catOnMap, placePath } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Donation } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { CatScene } from "./CatScene";
import { catMessages } from "./messages";
import { catLink } from "./rules";

/** Where the payment provider sends people back to. */
export function Result({ id }: { id: string }) {
  const { data: donation, error, reload } = useApi<Donation>(`/donations/${id}`);
  return (
    <main id="main" className="page max-w-[640px]">
      {error ? <LoadError error={error} retry={reload} /> : !donation ? <Loading /> : <Outcome donation={donation} reload={reload} />}
    </main>
  );
}

function Outcome({ donation, reload }: { donation: Donation; reload: () => void }) {
  const t = useMessages(catMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const care = useMessages(careMessages);
  const share = useShare();
  const s = useMessages(shared);
  const { cat, status } = donation;
  const longer = donation.kind === "extend";
  const again = !cat ? "/cats/give" : longer ? "/account?tab=cats" : catLink({ ...cat, anonymous: donation.anonymous }, donation.days!);

  if (status === "paid" && cat) {
    const place = nameOf(cat);
    return (
      <Message
        picture={<CatScene place={cat} breed={cat.breed} activity={cat.activity} tag={cat.name} label={t.preview(cat.name, place)} />}
        title={longer ? care.longer(cat.name) : t.paidCat(cat.name)}
        text={`${longer ? care.longerText(format.date(cat.ends_at!)) : t.paidCatText(place, format.date(cat.ends_at!))}${donation.anonymous ? ` ${t.thanksUnnamed}` : ""}`}
      >
        <ButtonLink href={placePath(cat)}>{t.seeOnMap}</ButtonLink>
        <Button variant="plain" onClick={() => void share(catOnMap(cat), care.shareCat(cat.name, place))}>
          <ShareIcon className="size-5" />
          {s.share}
        </Button>
        <ButtonLink href="/cats" variant="plain">
          {t.another}
        </ButtonLink>
      </Message>
    );
  }
  if (status === "paid") {
    return (
      <Message picture={<CatPicture breed="gardener" activity="play" className="h-40" />} title={t.paidGift} text={t.paidGiftText}>
        <ButtonLink href="/">{t.backToMap}</ButtonLink>
      </Message>
    );
  }
  return (
    <Message picture={<CatPicture breed={cat?.breed ?? "scribe"} activity={status === "pending" ? "guard" : "sleep"} className="h-40" />} title={t[status]} text={t[`${status}Text`]}>
      {status === "pending" ? <Button onClick={reload}>{t.check}</Button> : <ButtonLink href={again}>{t.tryAgain}</ButtonLink>}
      <ButtonLink href="/" variant="plain">
        {t.backToMap}
      </ButtonLink>
    </Message>
  );
}

function Message({ picture, title, text, children }: { picture: ReactNode; title: string; text: string; children: ReactNode }) {
  return (
    <div role="status">
      {picture}
      <h1 className="mt-5 text-3xl">{title}</h1>
      <p className="mt-2 text-lg text-muted">{text}</p>
      <div className="mt-6 flex flex-wrap gap-3">{children}</div>
    </div>
  );
}
