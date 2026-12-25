"use client";

import { usePathname } from "next/navigation";
import { useEffect } from "react";
import { visit } from "@/lib/trail";

/** Remembers which pages somebody saw, for the back buttons. */
export function Trail() {
  const path = usePathname();
  useEffect(() => visit(path), [path]);
  return null;
}
