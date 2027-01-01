"use client";

import { useCallback, useEffect, useRef, useState } from "react";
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
  // The newest answer wins, and a failure keeps what is on the screen.
  const quiet = useRef<AbortController>(null);
  const refresh = useCallback(() => {
    if (path === null) return;
    quiet.current?.abort();
    const controller = new AbortController();
    quiet.current = controller;
    api.get<T>(path, controller.signal).then(
      (data) => setState((now) => (now.path === path ? { path, data } : now)),
      () => {},
    );
  }, [path]);
  return {
    data: current.data,
    error: current.error,
    loading: path !== null && current.data === undefined && current.error === undefined,
    reload,
    /** Reads again in the background, for numbers that changed a little. */
    refresh,
    setData: useCallback((data: T) => setState({ path, data }), [path]),
  };
}
