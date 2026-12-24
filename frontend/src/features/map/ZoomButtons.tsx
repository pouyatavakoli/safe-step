"use client";

import { ArrowsPointingInIcon, MinusIcon, PlusIcon } from "@heroicons/react/24/outline";
import { useMessages } from "@/lib/i18n/client";
import { mapMessages } from "./messages";

const button = "grid size-11 place-items-center rounded-lg hover:bg-wash";

export function ZoomButtons({ camera, className = "" }: { camera: { zoomIn: () => void; zoomOut: () => void; home: () => void }; className?: string }) {
  const t = useMessages(mapMessages);
  return (
    <div className={`flex rounded-xl border border-line bg-paper p-1 ${className}`}>
      <button type="button" aria-label={t.zoomIn} onClick={camera.zoomIn} className={button}>
        <PlusIcon className="size-5" />
      </button>
      <button type="button" aria-label={t.zoomOut} onClick={camera.zoomOut} className={button}>
        <MinusIcon className="size-5" />
      </button>
      <button type="button" aria-label={t.home} onClick={camera.home} className={button}>
        <ArrowsPointingInIcon className="size-5" />
      </button>
    </div>
  );
}
