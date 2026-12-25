import "./rosette.css";

const petal = "M29.86 22.74L27.62 13.01A4.50 4.50 0 0 1 36.38 13.01L34.14 22.74A9.5 9.5 0 0 0 29.86 22.74Z";

/** The carved rosette of Persepolis: twelve petals in a ring. The petals fade one after another, so the eye sees it turn. */
export function Rosette({ className = "size-14" }: { className?: string }) {
  return (
    <svg viewBox="0 0 64 64" className={`rosette ${className}`} fill="currentColor" aria-hidden="true">
      {Array.from({ length: 12 }, (_, i) => (
        <path key={i} d={petal} opacity={1 - i * 0.065} transform={`rotate(${i * -30} 32 32)`} />
      ))}
      <g fill="none" stroke="currentColor" strokeWidth="2.4">
        <circle cx="32" cy="32" r="5" />
        <circle cx="32" cy="32" r="29.5" />
      </g>
    </svg>
  );
}
