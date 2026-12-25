import type { CSSProperties } from "react";
import "./niloofar.css";

/** From the back to the front: how far each petal turns, and its colour. */
const petals: [turn: number, shade: string][] = [
  [-84, "deep"], [84, "deep"], [-58, "deep"], [58, "deep"], [-70, "mid"], [70, "mid"], [-32, "mid"], [32, "mid"], [-46, "light"], [46, "light"], [-17, "light"], [17, "light"], [0, "tip"],
];
const shades: Record<string, string> = {
  deep: "color-mix(in srgb, var(--color-accent) 62%, white)",
  mid: "color-mix(in srgb, var(--color-accent) 42%, white)",
  light: "color-mix(in srgb, var(--color-accent) 24%, white)",
  tip: "color-mix(in srgb, var(--color-accent) 12%, white)",
};

/** The niloofar, a lotus on the water. */
export function Niloofar({ className = "h-20 w-24" }: { className?: string }) {
  return (
    <svg viewBox="0 0 120 96" className={`niloofar ${className}`} aria-hidden="true">
      <ellipse className="ring" cx="60" cy="80" rx="52" ry="11" fill="none" stroke="var(--color-teal-bright)" strokeWidth="1.5" />
      <ellipse cx="60" cy="80" rx="34" ry="7" fill="var(--color-teal-bright)" />
      <ellipse cx="60" cy="78.5" rx="30" ry="5" fill="var(--color-teal)" />
      {petals.map(([turn, shade]) => (
        <path key={turn} className="petal" style={{ "--turn": `${turn}deg` } as CSSProperties} d="M60 76C47 62 49 38 60 20C71 38 73 62 60 76Z" fill={shades[shade]} stroke="var(--color-accent)" strokeWidth="1" strokeLinejoin="round" />
      ))}
      <path d="M44 74C50 81 70 81 76 74C70 77 50 77 44 74Z" fill="var(--color-sun)" stroke="var(--color-accent)" strokeWidth=".8" />
    </svg>
  );
}
