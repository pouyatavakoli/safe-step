"use client";

import Link from "next/link";
import { useCallback, useEffect, useRef, type ReactNode } from "react";
import { ShareIcon } from "@heroicons/react/24/outline";
import { Button, ButtonLink } from "@/components/Button";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useShare } from "@/components/useShare";
import { catOnMap } from "@/features/cities/cities";
import { usePlaceName } from "@/features/map/usePlaceName";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Donation } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { CatScene } from "./CatScene";
import { donationMessages } from "./donationMessages";
import { catMessages } from "./messages";
import { catLink, giveLink, timeLink } from "./rules";
import { heldUntil, useContinuePay, useHoldOver, usePayUrl } from "./usePay";

/** Where the payment provider sends people back to. */
export function Result({ id }: { id: string }) {
  const { data: donation, error, reload, setData } = useApi<Donation>(`/donations/${id}`);
  return (
    <main id="main" className="page max-w-[640px]">
      {error ? <LoadError error={error} retry={reload} /> : !donation ? <Loading /> : <Outcome donation={donation} update={setData} />}
    </main>
  );
}

/** Asks about a waiting payment every few seconds while somebody looks. Returns a function that asks at once. */
function useChecks(donation: Donation, update: (donation: Donation) => void) {
  const { id, status } = donation;
  const waiting = !useHoldOver(donation) && status === "pending" && donation.deleted_reason === null;
  const end = heldUntil(donation);
  const page = useRef<AbortController>(null);
  const running = useRef<Promise<void>>(null);

  useEffect(() => {
    const controller = new AbortController();
    page.current = controller;
    return () => controller.abort();
  }, []);

  const check = useCallback(() => {
    // One request at a time, so that an older answer never replaces a newer one.
    running.current ??= api
      .get<Donation>(`/donations/${id}`, page.current?.signal)
      .then(update)
      .finally(() => (running.current = null));
    return running.current;
  }, [id, update]);

  useEffect(() => {
    if (!waiting) return;
    let timer: ReturnType<typeof setInterval> | undefined;
    // When a check fails, the next one may work.
    const ask = () => void (Date.now() < end && check().catch(() => {}));
    const start = () => {
      clearInterval(timer);
      if (!document.hidden) timer = setInterval(ask, 5000);
    };
    const turn = () => {
      start();
      if (!document.hidden) ask();
    };
    start();
    document.addEventListener("visibilitychange", turn);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", turn);
    };
  }, [waiting, end, check]);

  const toast = useToast();
  const errorText = useErrorText();
  return () =>
    void check().catch((problem) => {
      if (!page.current?.signal.aborted) toast(errorText(problem));
    });
}

function Outcome({ donation, update }: { donation: Donation; update: (donation: Donation) => void }) {
  const t = useMessages(catMessages);
  const format = useFormat();
  const nameOf = usePlaceName();
  const care = useMessages(careMessages);
  const share = useShare();
  const s = useMessages(shared);
  const d = useMessages(donationMessages);
  const check = useChecks(donation, update);
  const payUrl = usePayUrl(donation);
  const continuePay = useContinuePay();
  const { cat, status, anonymous } = donation;
  const longer = donation.kind === "extend";
  const again = donation.kind === "gift" ? giveLink(donation.amount, anonymous) : !cat ? "/cats" : longer ? timeLink(cat, donation.days!) : catLink({ ...cat, anonymous }, donation.days!);

  if (donation.deleted_reason !== null) {
    return (
      <Message picture={<CatPicture breed="scribe" activity="sleep" className="h-40" />} title={t.deleted} text={d.deletedWhy(donation.deleted_reason)}>
        <ButtonLink href="/account?tab=cats">{care.mine}</ButtonLink>
      </Message>
    );
  }
  if (status === "paid" && cat) {
    const place = nameOf(cat);
    const days = donation.days === 7 ? null : format.number(donation.days!);
    const about = care.shareCat(cat.name, place);
    const words = anonymous ? about : (longer ? care.shareLonger : care.shareGiven)(cat.name, place, days);
    return (
      <Message
        picture={<CatScene place={cat} breed={cat.breed} activity={cat.activity} tag={cat.name} label={t.preview(cat.name, place)} />}
        title={longer ? care.longer(cat.name) : t.paidCat(cat.name)}
        text={`${longer ? care.longerText(format.date(cat.ends_at!)) : t.paidCatText(place, format.date(cat.ends_at!))}${anonymous ? ` ${t.thanksUnnamed}` : ""}`}
      >
        <ButtonLink href={catOnMap(cat)}>{t.seeOnMap}</ButtonLink>
        <Button variant="plain" onClick={() => void share(catOnMap(cat), about, words)}>
          <ShareIcon className="size-5" />
          {s.share}
        </Button>
        <ButtonLink href="/cats" variant="plain">
          {t.another}
        </ButtonLink>
        <Mine />
      </Message>
    );
  }
  if (status === "paid") {
    return (
      <Message picture={<CatPicture breed="gardener" activity="play" className="h-40" />} title={t.paidGift} text={`${t.paidGiftText} ${anonymous ? t.thanksUnnamed : t.thanksNamed}`}>
        <Button onClick={() => void share("/cats", t.give, anonymous ? t.give : care.shareGift)}>
          <ShareIcon className="size-5" />
          {s.share}
        </Button>
        {!anonymous && (
          <ButtonLink href="/cats/friends" variant="plain">
            {t.everyone}
          </ButtonLink>
        )}
        <ButtonLink href="/" variant="plain">
          {t.backToMap}
        </ButtonLink>
        <Mine />
      </Message>
    );
  }
  if (status === "pending") {
    const kept = donation.kind === "cat" ? ` ${t.kept(format.time(heldUntil(donation)))}` : "";
    return (
      <Message picture={<CatPicture breed={cat?.breed ?? "scribe"} activity="guard" className="h-40" />} title={t.pending} text={payUrl ? t.pendingText + kept : t.noNews}>
        {payUrl && <Button onClick={() => continuePay(payUrl)}>{t.pay}</Button>}
        <Button variant={payUrl ? "plain" : "primary"} onClick={check}>
          {t.check}
        </Button>
        {payUrl ? (
          <ButtonLink href="/" variant="plain">
            {t.backToMap}
          </ButtonLink>
        ) : (
          <ButtonLink href={again} variant="plain">
            {t.tryAgain}
          </ButtonLink>
        )}
      </Message>
    );
  }
  return (
    <Message picture={<CatPicture breed={cat?.breed ?? "scribe"} activity="sleep" className="h-40" />} title={t[status]} text={status === "failed" ? t.failedText[donation.kind] : t.cancelledText}>
      <ButtonLink href={again}>{t.tryAgain}</ButtonLink>
      <ButtonLink href="/" variant="plain">
        {t.backToMap}
      </ButtonLink>
    </Message>
  );
}

/** On a line of its own, below the buttons. */
function Mine() {
  const t = useMessages(careMessages);
  return (
    <p className="basis-full">
      <Link href="/account?tab=cats" className="link inline-flex min-h-11 items-center">
        {t.mine}
      </Link>
    </p>
  );
}

function Message({ picture, title, text, children }: { picture: ReactNode; title: string; text: string; children: ReactNode }) {
  return (
    <div role="status">
      {picture}
      <h1 className="mt-5 text-3xl">{title}</h1>
      <p className="mt-2 text-lg text-muted [overflow-wrap:anywhere]">{text}</p>
      <div className="mt-6 flex flex-wrap gap-3">{children}</div>
    </div>
  );
}
