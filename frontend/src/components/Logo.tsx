import Link from "next/link";

export function Logo({ href = "/", className = "" }: { href?: string; className?: string }) {
  return (
    <Link href={href} aria-label="SafeStep" className={`flex items-center gap-2 font-display text-2xl leading-none ${className}`}>
      <svg viewBox="0 0 32 32" className="size-8 shrink-0" aria-hidden="true">
        <path d="M4 11 15 4l13 6-2 13-12 6L4 22Z" fill="var(--color-teal)" />
        <path d="M4 8 15 1l13 6-2 13-12 6L4 19Z" fill="var(--color-teal-bright)" />
        <circle cx="15.5" cy="13.5" r="6.5" fill="var(--color-token)" />
        <path d="M13 16.5v-3h3v-3h3" fill="none" stroke="var(--color-accent)" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
      <span className="logo-text">SafeStep</span>
    </Link>
  );
}
