"use client";

import { useLayoutEffect, useRef, type RefObject } from "react";

/**
 * On a slow phone people type before the page is ready, and the browser fills in fields after "back".
 * React does not hear about that text and would remove it. This hands it over once.
 */
export function useEarlyText<T extends HTMLInputElement | HTMLTextAreaElement>(field: RefObject<T | null>, value: unknown, onText: (field: T) => void) {
  const now = useRef({ value, onText });
  useLayoutEffect(() => {
    const element = field.current;
    const { value: known, onText: tell } = now.current;
    if (element && typeof known === "string" && element.value !== known) tell(element);
  }, [field]);
}
