"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";

/** A search or a filter that lives in the address, so a page can be shared and the back button keeps it. */
export function useFilter<T extends string = string>(key: string, fallback: NoInfer<T>) {
  const inAddress = (useSearchParams()?.get(key) ?? fallback) as T;
  const [value, setValue] = useState(inAddress);
  // The address follows a moment later. These are the values that came from here, not from a link.
  const written = useRef(new Set<T>());
  const last = useRef(inAddress);

  useEffect(() => {
    if (written.current.has(inAddress)) {
      if (inAddress === last.current) written.current.clear();
      return;
    }
    written.current.clear();
    setValue(inAddress);
  }, [inAddress]);

  const change = useCallback(
    (next: T) => {
      setValue(next);
      written.current.add(next);
      last.current = next;
      const address = new URL(window.location.href);
      if (next === fallback) address.searchParams.delete(key);
      else address.searchParams.set(key, next);
      window.history.replaceState(null, "", address.pathname + address.search);
    },
    [key, fallback],
  );
  return [value, change] as const;
}
