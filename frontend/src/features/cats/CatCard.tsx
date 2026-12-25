"use client";

import Link from "next/link";
import { FlagIcon, ShareIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { shared } from "@/components/messages";
import { useShare } from "@/components/useShare";
import { useGate } from "@/components/useGate";
import { ReportDialog } from "@/features/content/dialogs";
import { contentMessages } from "@/features/content/messages";
import { useSession } from "@/lib/session";
import { around, Steps } from "@/components/Steps";
import { catOnMap, placePath } from "@/features/cities/cities";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { Dialog } from "@/components/Dialog";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Cat } from "@/lib/types";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { catMessages } from "./messages";
import { catHomeLink } from "./rules";

/** Whose cat it is, when they let us say so. */
export function CatOwner({ cat }: { cat: Cat }) {
  const t = useMessages(careMessages);
  if (!cat.owner) return t.unnamedOwner;
  return (
    <>
      {t.belongsTo}{" "}
      <Link href={`/users/${cat.owner.id}`} className="link inline-flex min-h-6 items-center">
        <bdi>{cat.owner.display_name}</bdi>
      </Link>
    </>
  );
}

/** Opens when somebody taps a cat. The arrows go through all cats of the same list. */
export function CatDialog({ cat, among = [], onCat = () => {}, onClose }: { cat: Cat; among?: readonly Cat[]; onCat?: (cat: Cat) => void; onClose: () => void }) {
  const t = useMessages(careMessages);
  const c = useMessages(catMessages);
  const format = useFormat();
  const post = useMessages(contentMessages);
  const me = useSession();
  const gate = useGate();
  const share = useShare();
  const s = useMessages(shared);
  const [reporting, setReporting] = useState<number | null>(null);
  const nameOf = useFullPlaceName();
  const sides = around(among, among.findIndex((one) => one.id === cat.id));
  const step = (to: Cat) => ({ name: to.name, go: () => onCat(to) });
  return (
    <Dialog title={<bdi aria-live="polite">{cat.name}</bdi>} actions={sides && <Steps previous={step(sides[0])} next={step(sides[1])} />} onClose={onClose}>
      <CatPicture breed={cat.breed} activity={cat.activity} className="h-44 w-full rounded-xl bg-wash p-3" />
      <p className="mt-4 font-semibold">{c.breeds[cat.breed].name}</p>
      <p className="mt-1">{c.breeds[cat.breed].story}</p>
      <p className="mt-3">
        <Link href={placePath(cat)} onClick={onClose} className="link">
          {nameOf(cat)}
        </Link>
      </p>
      <p className="text-muted">
        <CatOwner cat={cat} />
      </p>
      <p className="text-muted">{t.until(format.date(cat.ends_at!))}</p>
      <div className="mt-5 flex flex-wrap gap-2">
        <ButtonLink href={catHomeLink(cat)}>{t.toShop}</ButtonLink>
        <Button variant="plain" onClick={() => void share(catOnMap(cat), t.shareCat(cat.name, nameOf(cat)))}>
          <ShareIcon className="size-5" />
          {s.share}
        </Button>
        {(!me || cat.owner?.id !== me.id) && (
          <Button variant="plain" onClick={() => gate(() => setReporting(cat.id))}>
            <FlagIcon className="size-5" />
            {post.report}
          </Button>
        )}
      </div>
      {reporting !== null && <ReportDialog about="cats" id={reporting} onClose={() => setReporting(null)} />}
    </Dialog>
  );
}
