"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "./api";
import { useFreshAnswers } from "./saved";
import type { Page } from "./types";

const pageSize = 20;
/** The address of the first part of a list. */
export const firstPage = (path: string) => `${path}&limit=${pageSize}&offset=0`;
type State<T> = { path: string; items?: T[]; total: number; error?: unknown };

/** Reads a long list 20 at a time. `path` must already have a `?`. */
export function usePages<T extends { id: number }>(path: string) {
  const [state, setState] = useState<State<T>>({ path, total: 0 });
  const [attempt, setAttempt] = useState(0);
  const [loadingMore, setLoadingMore] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    api.get<Page<T>>(firstPage(path), controller.signal).then(
      ({ items, total }) => setState({ path, items, total }),
      (error) => {
        if (!controller.signal.aborted) setState({ path, total: 0, error });
      },
    );
    return () => controller.abort();
  }, [path, attempt]);

  const current: State<T> = state.path === path ? state : { path, total: 0 };

  const reload = useCallback(() => setAttempt((n) => n + 1), []);
  useFreshAnswers(firstPage(path), current.error !== undefined, reload);

  async function loadMore() {
    if (loadingMore || !current.items) return;
    setLoadingMore(true);
    try {
      const next = await api.get<Page<T>>(`${path}&limit=${pageSize}&offset=${current.items.length}`);
      setState((now) => {
        if (now.path !== path || !now.items) return now;
        // Somebody may have posted in the meantime, which moves items to the next page.
        const known = new Set(now.items.map((item) => item.id));
        return { ...now, total: next.total, items: [...now.items, ...next.items.filter((item) => !known.has(item.id))] };
      });
    } finally {
      setLoadingMore(false);
    }
  }

  return {
    items: current.items,
    error: current.error,
    total: current.total,
    hasMore: (current.items?.length ?? 0) < current.total,
    loadMore,
    loadingMore,
    reload,
    update: (change: (items: T[]) => T[]) =>
      setState((now) => {
        if (!now.items) return now;
        const items = change(now.items);
        // Otherwise a deleted item would leave a "Show more" with nothing behind it.
        return { ...now, items, total: now.total + items.length - now.items.length };
      }),
  };
}
