"use client";

import { ArrowsPointingInIcon, MinusIcon, PlusIcon } from "@heroicons/react/24/outline";
import type { ReactNode } from "react";
import { useMessages } from "@/lib/i18n/client";
import { mapMessages } from "./messages";

export const mapButton = "grid size-11 place-items-center rounded-lg hover:bg-wash active:bg-line aria-disabled:cursor-default aria-disabled:bg-transparent aria-disabled:opacity-40";

export type CameraButtons = { zoomIn: () => void; zoomOut: () => void; home: () => void; /** True when the map cannot go closer, or further away. */ closest: boolean; furthest: boolean };

export function ZoomButtons({ camera, className = "", children }: { camera: CameraButtons; className?: string; /** More buttons, before the others. */ children?: ReactNode }) {
  const t = useMessages(mapMessages);
  return (
    <div className={`flex rounded-xl border border-line bg-paper p-1 ${className}`}>
      {children}
      <button type="button" aria-label={t.zoomIn} aria-disabled={camera.closest} onClick={camera.zoomIn} className={mapButton}>
        <PlusIcon className="size-5" />
      </button>
      <button type="button" aria-label={t.zoomOut} aria-disabled={camera.furthest} onClick={camera.zoomOut} className={mapButton}>
        <MinusIcon className="size-5" />
      </button>
      <button type="button" aria-label={t.home} onClick={camera.home} className={mapButton}>
        <ArrowsPointingInIcon className="size-5" />
      </button>
    </div>
  );
}
