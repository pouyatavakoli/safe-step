import type { ReactNode } from "react";

/** A problem with a whole form or page. It is read out when it appears. */
export function FormError({ children }: { children?: ReactNode }) {
  if (!children) return null;
  return (
    <div role="alert" className="rounded-lg bg-accent-soft px-4 py-3 text-[15px] text-accent-deep">
      {children}
    </div>
  );
}
