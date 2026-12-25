"use client";

import dynamic from "next/dynamic";
import { Suspense } from "react";
import { useCity } from "@/features/cities/useCity";
import type { MapArea } from "@/lib/types";
import { useApi } from "@/lib/useApi";

// The board is large, and here it is only decoration, so it loads after the page.
const Board = dynamic(() => import("./Board").then((module) => module.Board), { ssr: false });

export function BoardPicture({ city }: { city: string }) {
  const { data } = useApi<MapArea[]>(`/cities/${city}/map`);
  return (
    <div aria-hidden="true" inert className="absolute inset-0 bg-teal">
      <Suspense>{data && <Picture city={city} areas={data} />}</Suspense>
    </div>
  );
}

const Picture = ({ city, areas }: { city: string; areas: MapArea[] }) => <Board city={useCity(city)} areas={areas} label="" />;
