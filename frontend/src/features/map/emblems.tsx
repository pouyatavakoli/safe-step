import type { ReactNode } from "react";

const turn = (count: number, draw: (angle: number) => ReactNode) => Array.from({ length: count }, (_, i) => draw((360 / count) * i));

/**
 * Carvings from Iran before the common era, for the backs of tiles that are still locked.
 * Each fits a circle with a radius of 12 around 0,0, and takes the colour of its parent.
 */
export const emblems = {
  /** The twelve-petal lotus that lines the stairs of Persepolis. */
  lotus: (
    <>
      <circle r="11.4" fill="none" stroke="currentColor" strokeWidth=".9" />
      {turn(12, (angle) => (
        <path key={angle} d="M0-3.4C-2.6-6-2.2-9.4 0-10.2 2.2-9.4 2.6-6 0-3.4Z" transform={`rotate(${angle})`} />
      ))}
      <circle r="2.2" />
    </>
  ),
  /** The winged disc, carved over the doors of Achaemenid palaces. */
  wings: (
    <>
      <path d="M-3-3.2H-12l1 2.1H-3ZM-3-.6h-7.6l1 2.1H-3ZM-3 2h-5.4l1.2 2.1H-3ZM3-3.2h9l-1 2.1H3ZM3-.6h7.6l-1 2.1H3ZM3 2h5.4L7.2 4.1H3Z" />
      <path d="M-1.6 4h3.2l1.8 5.4h-6.8Z" />
      <path d="M-2.6 4.2C-3 7-5 6.6-5.4 9M2.6 4.2C3 7 5 6.6 5.4 9" fill="none" stroke="currentColor" strokeWidth="1" strokeLinecap="round" />
      <circle r="3.6" cy="-.4" fill="none" stroke="currentColor" strokeWidth="1.6" />
      <circle r="1.3" cy="-.4" />
    </>
  ),
  /** The ibex with giant horns, painted on beakers in Susa about 6,000 years ago. */
  ibex: (
    <>
      <path d="M5.4-1.6C9-12-6-14.6-8.6-4.4M4.2-2.4C6-9.6-4.4-11-6-4" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
      <path d="M4-3.4 7.4-2.8 9.8-.4 7.4.6 5.8.2C5 3 5.4 4 6 9.6H4.6L3.4 4.4C1 2-2 2-4.6 4.4L-5.4 9.6h-1.4L-7 3.6C-7.4 1-9.6 2-10 .6-7-1.4-4.4-.6-2 .8 1 1.6 3.4-.6 4-3.4Z" />
    </>
  ),
  /** A striding lion, like those in the glazed bricks of Susa. */
  lion: (
    <>
      <path d="M-7-2.4C-4-4 1-3.6 3-4.4 3.6-8 9-8.4 10-5.4l1.8 1.6-.6 2.2-2.4.4C8.4 1 6.4 1.4 5.8 2.6L7.4 8.6H4.6L2.8 3.6-3.4 3-3 8.6h-2.8L-6.6 4.6-8.4 8.6h-2.6L-8.8 2Z" />
      <path d="M-7.4-1.4C-11.4-1-12-5-9.6-6.4" fill="none" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
      <circle cx="-9.2" cy="-6.8" r="1.4" />
      <path d="M3.4-4.2C5-2.6 5.4-.6 5-.2M5.6-7.2C7-5 7-2 6.4-.4" fill="none" stroke="var(--carved, #0003)" strokeWidth=".7" />
    </>
  ),
  /** The winged bull with a human head, who guards the Gate of All Nations. */
  bull: (
    <>
      <path d="M4.4-11.4h4v2.6l.8 1.6-.8.8v2.8L6.8-1.4 4.4-2.4Z" />
      <path d="M-8.6-1C-4-2 1-1.2 4.4-3L7-1 6.4 3l.8 6.4H4.8L3.6 4-3.6 3.6-4 9.4h-2.4L-7 4.4-8 9.4h-2.2l.4-6.6Z" />
      <path d="M4.6-2.4C2-9-4-11.4-10.4-11c.4 3 2 4.6 4 5.6-1 .2-1.8.2-2.6 0C-7-3-3-1.6 1-1Z" />
      <path d="M2.4-3.4C-.6-7.2-4-9-8-9.6M1.2-2.6C-1.4-4.8-3.6-5.6-6-6" fill="none" stroke="var(--carved, #0003)" strokeWidth=".7" />
      <path d="M-9-.4C-12 0-11.4 3.4-11.8 5" fill="none" stroke="currentColor" strokeWidth="1.1" strokeLinecap="round" />
    </>
  ),
  /** The griffin capital of Persepolis: two heads, back to back. */
  griffin: (
    <>
      <path d="M-2-2.4C-3-7.4-5.4-9.4-8-9c-2.4.2-4 2-4 4.4l2.4-1.2C-9-3-8 .8-6 3.4H6C8 .8 9-3 9.6-5.8L12-4.6C12-7 10.4-8.8 8-9 5.4-9.4 3-7.4 2-2.4Z" />
      <path d="M-7.6-9-8.6-12-5.6-9.4M7.6-9 8.6-12 5.6-9.4Z" />
      <path d="M-4.4 4.4h8.8v1.6h-8.8ZM-3 7h6v4.8h-6Z" />
      <circle cx="-8.4" cy="-6.6" r=".7" fill="var(--carved, #0003)" />
      <circle cx="8.4" cy="-6.6" r=".7" fill="var(--carved, #0003)" />
    </>
  ),
  /** A fluted column from the hall of a hundred columns. */
  column: (
    <>
      <path d="M-7.4-11.6c2-.6 3.4 0 4 1.6h6.8c.6-1.6 2-2.2 4-1.6-.8.8-.8 1.6-.6 2.6L5.4-7h-10.8L-6.8-9C-6.6-10-6.6-10.8-7.4-11.6Z" />
      <path d="M-3.6-6h7.2l-1 2.2h-5.2ZM-2.6-3h1.2V7.4h-1.2ZM-.6-3H.6V7.4H-.6ZM1.4-3h1.2V7.4H1.4Z" />
      <path d="M-3.4 8.2h6.8L5 11.6H-5Z" />
    </>
  ),
  /** A royal chariot, with the twelve spokes seen on the Persepolis stairs. */
  chariot: (
    <>
      <g transform="translate(-2.4 2.4)">
        <circle r="7.6" fill="none" stroke="currentColor" strokeWidth="1.5" />
        <circle r="1.6" />
        {turn(12, (angle) => (
          <path key={angle} d="M0-1.4V-7" transform={`rotate(${angle})`} stroke="currentColor" strokeWidth=".8" />
        ))}
      </g>
      <path d="M-9.4-9.4C-6-7.4-1-7.4 2.4-10.4L4.6-4.4C2-7-6-7.4-9-3.6Z" />
      <path d="M4-3.6C7-2.6 8-1 12-1.6" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
    </>
  ),
  /** One of the royal guards, with a spear and a quiver. */
  guard: (
    <>
      <path d="M-2.6-11.4h4.4v2.6l1 1.2-1 .6v1.2h-4.4Z" />
      <path d="M-3.6-4.8h6.8L5-1 3.4 0 4 9.6H-4.4L-3.6 0l-1.6-.8Z" />
      <path d="M-4 10.4h4l.4 1.4h-4.6ZM1 10.4h3l1.4 1.4H1Z" />
      <path d="M7-12V11.8" stroke="currentColor" strokeWidth="1" strokeLinecap="round" />
      <path d="M7-12 8.4-8.6H5.6Z" />
      <path d="M4-1.6 7-1" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
      <path d="M-5.4-6.8-7.4-6-5.4 1.4-3.8.8Z" />
      <path d="M-2.8 2.4C-.6 3.6 1.4 3.4 3.4 2.6M-3 5C-.6 6.2 1.6 6 3.6 5.2" fill="none" stroke="var(--carved, #0003)" strokeWidth=".7" />
    </>
  ),
  /** The cypress, planted in stone between the figures of Persepolis. */
  sarv: (
    <>
      <path d="M0-12C5-6 5.6 2 3.6 8h-7.2C-5.6 2-5-6 0-12Z" />
      <path d="M-1 8h2v3.8h-2Z" />
      <path d="M0-8.4-2.4-5M0-8.4 2.4-5M0-4-3.6.4M0-4 3.6.4M0 .6-3.6 5M0 .6 3.6 5M0-9V7.4" fill="none" stroke="var(--carved, #0003)" strokeWidth=".7" />
    </>
  ),
};

export type EmblemName = keyof typeof emblems;
export const emblemNames = Object.keys(emblems) as EmblemName[];

export function EmblemDefinitions() {
  return emblemNames.map((name) => (
    <g key={name} id={`emblem-${name}`} fill="currentColor">
      {emblems[name]}
    </g>
  ));
}
