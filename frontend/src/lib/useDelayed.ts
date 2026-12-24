"use client";

import { useEffect, useState } from "react";

/** Follows a value after it stops changing, so a search does not send a request for every letter. */
export function useDelayed<T>(value: T, delay = 250): T {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), delay);
    return () => clearTimeout(timer);
  }, [value, delay]);
  return settled;
}
