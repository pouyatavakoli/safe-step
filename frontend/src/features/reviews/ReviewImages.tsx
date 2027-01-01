"use client";

import { PhotoIcon } from "@heroicons/react/24/outline";
import { useCallback, useState, useSyncExternalStore } from "react";
import { Dialog } from "@/components/Dialog";
import { around, Steps } from "@/components/Steps";
import { shared } from "@/components/messages";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useFreshAnswers } from "@/lib/saved";
import type { ReviewImage } from "@/lib/types";
import { reviewMessages } from "./messages";

/** Old reviews have pictures on other sites. Those may be gone, so their address helps. */
const isOutside = (url: string) => /^https?:\/\//.test(url);

/** The pictures of a review. Each opens in full, and steps to the others. */
export function ReviewImages({ images }: { images: readonly ReviewImage[] }) {
  const t = useMessages(reviewMessages);
  const format = useFormat();
  const [opened, setOpened] = useState<number | null>(null);
  if (!images.length) return null;
  const nameOf = (at: number) => t.picture(format.number(at + 1), format.number(images.length));
  const sides = opened === null ? null : around(images, opened);
  const step = (to: ReviewImage) => ({ name: nameOf(images.indexOf(to)), go: () => setOpened(images.indexOf(to)) });
  const shown = opened === null ? undefined : images[opened];
  return (
    <>
      <ul className={`my-2 grid max-w-xl gap-1.5 ${images.length === 1 ? "grid-cols-1" : images.length === 2 ? "grid-cols-2" : "grid-cols-3"}`}>
        {images.map((image, at) => (
          <li key={image.id} className={images.length === 1 ? "h-56" : "aspect-square"}>
            <Picture image={image} name={nameOf(at)} openName={t.openPicture(format.number(at + 1), format.number(images.length))} onOpen={() => setOpened(at)} />
          </li>
        ))}
      </ul>
      {shown && opened !== null && (
        <Dialog wide title={nameOf(opened)} actions={sides && <Steps previous={step(sides[0])} next={step(sides[1])} />} onClose={() => setOpened(null)}>
          <FullPicture key={shown.id} image={shown} name={nameOf(opened)} />
        </Dialog>
      )}
    </>
  );
}

type PictureProps = { image: ReviewImage; name: string };

/** Knows when a picture cannot load, also when that happened before React started, and tries again with a new connection. */
function usePicture({ url }: ReviewImage) {
  const [failed, setFailed] = useState(false);
  useFreshAnswers(url, failed, useCallback(() => setFailed(false), []));
  const fail = () => setFailed(true);
  const check = (element: HTMLImageElement | null) => {
    if (element?.complete && element.naturalWidth === 0) fail();
  };
  return { failed, props: { ref: check, src: url, referrerPolicy: "no-referrer", onError: fail } as const };
}

function Picture({ image, name, openName, onOpen }: PictureProps & { openName: string; onOpen: () => void }) {
  const { failed, props } = usePicture(image);
  if (failed) return <Missing image={image} />;
  return (
    <button type="button" aria-label={openName} onClick={onOpen} className="block size-full overflow-hidden rounded-lg bg-line">
      {/* The image optimiser cannot read pictures that belong to an account. */}
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img {...props} alt={name} loading="lazy" className="size-full object-cover" />
    </button>
  );
}

function FullPicture({ image, name }: PictureProps) {
  const { failed, props } = usePicture(image);
  if (failed) return <Missing image={image} />;
  // eslint-disable-next-line @next/next/no-img-element
  return <img {...props} alt={name} className="mx-auto max-h-[calc(100dvh-150px)] max-w-full rounded-lg bg-line object-contain" />;
}

const watchConnection = (tell: () => void) => {
  window.addEventListener("online", tell);
  window.addEventListener("offline", tell);
  return () => {
    window.removeEventListener("online", tell);
    window.removeEventListener("offline", tell);
  };
};

function Missing({ image }: { image: ReviewImage }) {
  const t = useMessages(reviewMessages);
  const s = useMessages(shared);
  const online = useSyncExternalStore(watchConnection, () => navigator.onLine, () => true);
  return (
    <div className="flex size-full min-h-24 flex-col items-center justify-center gap-1 overflow-auto rounded-lg bg-wash p-2 text-center text-[13px] leading-snug text-muted">
      <PhotoIcon className="size-6 shrink-0" />
      <p>{online ? t.missing : s.needsConnection}</p>
      {isOutside(image.url) && (
        <a href={image.url} target="_blank" rel="noopener noreferrer nofollow ugc" className="link inline-flex min-h-11 items-center">
          {t.openAddress}
        </a>
      )}
    </div>
  );
}
