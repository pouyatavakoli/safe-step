"use client";

import { useEffect, useState } from "react";

/** Keeps the token from an emailed link in memory only, and removes it from the address bar and history. */
export function useLinkToken(fromLink: string) {
  const [token] = useState(fromLink);
  useEffect(() => {
    if (window.location.search) window.history.replaceState(null, "", window.location.pathname);
  }, []);
  return token;
}
