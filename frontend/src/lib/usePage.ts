"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "./api";
import { useFreshAnswers } from "./saved";
import type { Page } from "./types";
import { useFilter } from "./useFilter";

const pageSize = 20;
const addressOf = (path: string, page: number) => `${path}&limit=${pageSize}&offset=${page * pageSize}`;
type State<T> = { path: string; page: number; items?: T[]; total: number; error?: unknown };

/** Reads one page of 20 of a long list. The number of the page lives in the address. `path` must already have a `?`. */
export function usePage<T>(path: string) {
  const [typed, setTyped] = useFilter("page", "1");
  // Another search or filter is another list, which starts at its first page. Until the address follows, its number is old.
  const [list, setList] = useState(path);
  const [old, setOld] = useState<string | null>(null);
  if (list !== path) {
    setList(path);
    setOld(typed);
  } else if (old !== null && old !== typed) setOld(null);
  const isOld = list !== path || old === typed;
  const page = !isOld && /^[1-9]\d{0,5}$/.test(typed) ? Number(typed) - 1 : 0;
  const [state, setState] = useState<State<T>>({ path, page, total: 0 });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    if (isOld && typed !== "1") setTyped("1");
  }, [isOld, typed, setTyped]);

  useEffect(() => {
    const controller = new AbortController();
    api.get<Page<T>>(addressOf(path, page), controller.signal).then(
      ({ items, total }) => {
        if (controller.signal.aborted) return;
        // The list got shorter and this page is gone, so the last one that is left takes its place.
        if (!items.length && page > 0) setTyped(String(Math.min(page, Math.max(1, Math.ceil(total / pageSize)))));
        else setState({ path, page, items, total });
      },
      (error) => {
        if (!controller.signal.aborted) setState({ path, page, total: 0, error });
      },
    );
    return () => controller.abort();
  }, [path, page, attempt, setTyped]);

  // The old page stays until the next one is here, but never under another search.
  const current: State<T> = state.path === path ? state : { path, page, total: 0 };
  const reload = useCallback(() => setAttempt((n) => n + 1), []);
  useFreshAnswers(addressOf(path, page), current.error !== undefined, reload);

  return {
    items: current.items,
    total: current.total,
    error: current.error,
    /** Counts from 0, as `Pager` does. */
    page,
    pages: Math.max(1, Math.ceil(current.total / pageSize)),
    /** The items are still those of the page before. */
    turning: current.items !== undefined && current.page !== page,
    setPage: useCallback((next: number) => setTyped(String(next + 1)), [setTyped]),
    reload,
  };
}
