"use client";

import { use } from "react";
import type { CityMap } from "@/features/map/city";
import { loadCity } from "./cities";

/** The shapes of a city. The nearest Suspense waits for them. */
export const useCity = (slug: string): CityMap => use(loadCity(slug));
