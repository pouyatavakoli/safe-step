"use client";

import { ChevronLeftIcon, ChevronRightIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";

export type Step = { /** What is there, for people who cannot see the arrow. */ name: string } & ({ go: () => void } | { href: string });
type Props = { previous: Step | null; next: Step | null; className?: string };

/** The one before and the one after. The arrows follow the reading direction. */
export function Steps({ previous, next, className = "" }: Props) {
  const t = useMessages(shared);
  if (!previous && !next) return null;
  const look = "grid size-11 place-items-center rounded-lg hover:bg-wash disabled:opacity-35 disabled:hover:bg-transparent";
  const draw = (step: Step | null, label: string, Icon: typeof ChevronLeftIcon) => {
    const icon = <Icon className="size-5 rtl:-scale-x-100" />;
    if (!step)
      return (
        <button type="button" disabled aria-label={label} className={look}>
          {icon}
        </button>
      );
    const name = t.stepTo(label, step.name);
    return "href" in step ? (
      <Link href={step.href} aria-label={name} title={step.name} className={look}>
        {icon}
      </Link>
    ) : (
      <button type="button" aria-label={name} title={step.name} onClick={step.go} className={look}>
        {icon}
      </button>
    );
  };
  return (
    <div className={`flex shrink-0 ${className}`}>
      {draw(previous, t.previous, ChevronLeftIcon)}
      {draw(next, t.next, ChevronRightIcon)}
    </div>
  );
}

/** The neighbours of one item in a list that goes round. */
export function around<T>(list: readonly T[], at: number): [previous: T, next: T] | null {
  if (at < 0 || list.length < 2) return null;
  return [list[(at - 1 + list.length) % list.length]!, list[(at + 1) % list.length]!];
}
