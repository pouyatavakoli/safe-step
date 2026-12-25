"use client";

import { useEffect, useSyncExternalStore } from "react";

/** Answers that came from the device instead of the network, with the moment they were saved. */
const savedAt = new Map<string, string>();
const listeners = new Set<() => void>();

/** Remembers whether the last answer for this path was a saved one. */
export function noteAnswer(path: string, saved: string | null) {
  if ((savedAt.get(path) ?? null) === saved) return;
  if (saved) savedAt.set(path, saved);
  else savedAt.delete(path);
  listeners.forEach((listener) => listener());
}

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => void listeners.delete(listener);
};

/** When the answer for this path was saved, or null when it is fresh. */
export const useSavedAt = (path: string) => useSyncExternalStore(subscribe, () => savedAt.get(path) ?? null, () => null);

/** Asks again when the connection is back, or when a slow answer has arrived after all. */
export function useFreshAnswers(path: string | null, failed: boolean, reload: () => void) {
  useEffect(() => {
    if (path === null) return;
    const back = () => {
      // Browsers sometimes send "online" while there is still no connection.
      if (navigator.onLine && (failed || savedAt.has(path))) reload();
    };
    const arrived = ({ data }: MessageEvent) => {
      if (data?.type === "fresh" && data.path === `/api${path.split("?")[0]}` && savedAt.has(path)) reload();
    };
    const worker = "serviceWorker" in navigator ? navigator.serviceWorker : undefined;
    window.addEventListener("online", back);
    worker?.addEventListener("message", arrived);
    return () => {
      window.removeEventListener("online", back);
      worker?.removeEventListener("message", arrived);
    };
  }, [path, failed, reload]);
}
