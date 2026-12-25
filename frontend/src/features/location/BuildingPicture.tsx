/** A tile that is still being built, with a cat that keeps an eye on it. */
export function BuildingPicture({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 240 132" className={className} aria-hidden="true">
      <rect width="240" height="132" rx="12" fill="var(--color-teal)" />
      <path d="M36 88 120 60l84 28-84 32Z" fill="var(--locked-side)" transform="translate(0 9)" />
      <path d="M36 88 120 60l84 28-84 32Z" fill="#2f9698" />
      <path d="M36 88 120 60l22 7.4-84 28.6Z" fill="var(--meadow)" />
      <path d="M58 96 142 67.4l20 6.6-84 29.4Z" fill="var(--wheat)" />
      {/* A house that is finished, and one that is not. */}
      <path d="M78 66v18l12 5 12-5V66l-12-9Z" fill="#fff8e5" />
      <path d="M90 57 76 68l2 2 12-9 12 9 2-2Z" fill="var(--brick)" />
      <path d="M87 78h6v10l-3 1-3-1Z" fill="var(--color-ink)" />
      <g stroke="#fff8e5" strokeWidth="2" strokeLinecap="round">
        <path d="M124 86V58M148 92V60M124 74l24 5M124 62l24 4M124 86l24-13" />
      </g>
      {/* The crane. */}
      <g stroke="#f2b632" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" fill="none">
        <path d="M182 92V22M182 26h-58M182 26h20M182 22l-30 4" />
      </g>
      <path d="M196 24h10v10h-10Z" fill="var(--color-ink)" />
      <path d="M136 27v14" stroke="#fff" strokeWidth="1.4" />
      <path d="M127 41h18v9h-18Z" fill="var(--color-accent)" />
    </svg>
  );
}
