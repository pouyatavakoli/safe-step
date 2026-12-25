"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "./api";
import { useFreshAnswers } from "./saved";

type State<T> = { path: string | null; data?: T; error?: unknown };

/** Reads `path` from the API, and again when it changes. A null path reads nothing. */
export function useApi<T>(path: string | null) {
  const [state, setState] = useState<State<T>>({ path });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    if (path === null) return;
    const controller = new AbortController();
    api.get<T>(path, controller.signal).then(
      (data) => setState({ path, data }),
      (error) => {
        if (!controller.signal.aborted) setState({ path, error });
      },
    );
    return () => controller.abort();
  }, [path, attempt]);

  const current: State<T> = state.path === path ? state : { path };
  const reload = useCallback(() => setAttempt((n) => n + 1), []);
  useFreshAnswers(path, current.error !== undefined, reload);
  return {
    data: current.data,
    error: current.error,
    loading: path !== null && current.data === undefined && current.error === undefined,
    reload,
    setData: useCallback((data: T) => setState({ path, data }), [path]),
  };
}
