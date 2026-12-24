"use client";

import dynamic from "next/dynamic";
import type { MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";

// The board is large, and here it is only decoration, so it loads after the page.
const Board = dynamic(() => import("./Board").then((module) => module.Board), { ssr: false });

export function BoardPicture() {
  const { data } = useApi<MapArea[]>("/cities/tehran/map");
  return (
    <div aria-hidden="true" inert className="absolute inset-0 bg-teal">
      {data && <Board areas={data} label="" />}
    </div>
  );
}
