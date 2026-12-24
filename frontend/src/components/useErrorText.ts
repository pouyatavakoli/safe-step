"use client";

import { ApiError } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";

/** Turns an error from the API into a sentence in the chosen language. */
export function useErrorText() {
  const t = useMessages(shared);
  const format = useFormat();
  return (error: unknown): string => {
    if (!(error instanceof ApiError)) return t.errors.internal;
    if (error.code === "too_many_attempts" && error.retryAfter) return t.waitMinutes(format.number(Math.ceil(error.retryAfter / 60)));
    return t.errors[error.code];
  };
}
