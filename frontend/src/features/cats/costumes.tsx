import type { ReactNode } from "react";
import type { CatBreed } from "@/lib/types";

export type Look = {
  fur: string;
  /** Stripes, inner ears and the tip of the tail. */
  dark: string;
  /** Muzzle, chest and paws. */
  light: string;
  eyes: string;
  /** Drawn around the middle of the head, behind it and in front of it. */
  behindHead?: ReactNode;
  onHead?: ReactNode;
  /** Drawn around the front of the neck. */
  neck: ReactNode;
  /** Drawn around the middle of the back. */
  back?: ReactNode;
  /** Keeps the back piece upright when the cat sits. */
  upright?: boolean;
};

const gold = "#e9b43a";
const teal = "#1c8f92";

const collar = (color: string, hanging: ReactNode) => (
  <>
    <path d="M-5.4-1.2Q0 3.8 5.4-1.2" fill="none" stroke={color} strokeWidth="2.2" strokeLinecap="round" />
    {hanging}
  </>
);

/** Every cat wears something from Iran before the common era. */
export const looks: Record<CatBreed, Look> = {
  lotus: {
    fur: "#fffaf0",
    dark: "#e3cdb0",
    light: "#ffffff",
    eyes: "#2f86b8",
    behindHead: <path d="M-7-2-10.4 1.6-8 2.4-10 5.6-6.6 5.4-6 8 0 6.6 6 8 6.6 5.4 10 5.6 8 2.4 10.4 1.6 7-2Z" fill="#f3e6d2" />,
    onHead: (
      <g transform="translate(5.4 -6.4) rotate(18)">
        <path d="M0 1C-5 .4-5.6-2.6-5-4.4-2.8-4-1.6-3 0-1 1.6-3 2.8-4 5-4.4 5.6-2.6 5 .4 0 1Z" fill="#f49ab6" />
        <path d="M0 1C-2.6-1-2.2-4.6 0-6.4 2.2-4.6 2.6-1 0 1Z" fill="#d9507d" />
      </g>
    ),
    neck: collar(teal, <circle cy="3" r="2" fill={gold} />),
  },
  lion: {
    fur: "#f2b24a",
    dark: "#b8671c",
    light: "#fbe3b0",
    eyes: "#7a3f0e",
    behindHead: (
      <>
        <path d="M0-10.6 2.8-8.8 6-9.4 7.2-6.2 10.2-4.6 9.4-1.4 11 1.4 8.6 3.8 8.4 7 5.2 7.4 3 9.8 0 8.6-3 9.8-5.2 7.4-8.4 7-8.6 3.8-11 1.4-9.4-1.4-10.2-4.6-7.2-6.2-6-9.4-2.8-8.8Z" fill="#b8671c" />
        <circle r="8" fill="#d98a2b" />
      </>
    ),
    neck: collar(teal, <path d="M-3.6.2-2 .9M-.7 1.4h1.6M2.2.9 3.8.2" stroke="#fff" strokeWidth="1.1" />),
  },
  griffin: {
    fur: "#7d93b2",
    dark: "#4b5f80",
    light: "#dbe5f0",
    eyes: "#f0b429",
    onHead: <path d="M-3.4-4.6-3-8.8-1.2-6.4 0-10.4 1.2-6.4 3-8.8 3.4-4.6Z" fill={gold} />,
    neck: collar(gold, null),
    upright: true,
    back: (
      <g className="cat-wing">
        <path d="M-2 2C-3-8 4-15 15-16c-1 3-2.6 4-4.4 4.6 1.6.2 2.4.2 3.6-.2C13-8.6 11-7.4 8.8-7c1.2.5 2 .6 3 .5C9.4-2.4 4 2.6-2 2Z" fill={teal} />
        <path d="M-1 1C-1-6 4-11 11-13.4M1.4 1C2.4-4 6-7.4 10.4-9M4 .2C5.6-2.6 7.4-4.2 9.6-5" fill="none" stroke={gold} strokeWidth="1.3" strokeLinecap="round" />
      </g>
    ),
  },
  immortal: {
    fur: "#c89466",
    dark: "#7c4f2c",
    light: "#f2dcc0",
    eyes: "#3c7a3c",
    onHead: (
      <>
        <path d="M-6.6-3.2Q0-6.4 6.6-3.2L6.3-5.2Q0-8.4-6.3-5.2Z" fill={gold} />
        <path d="M-4.6-4.2l1-1.8M-1.6-5.2l.6-1.8M1.6-5.2l.8-1.6M4.4-4.4l1-1.6" stroke="#8b2f2a" strokeWidth=".9" />
      </>
    ),
    neck: collar("#8b2f2a", <circle cy="2.6" r="1.4" fill={gold} />),
    back: (
      <>
        <path d="M-6-.4Q0-2.4 6-.2L7 6.6Q0 8.6-7 6.6Z" fill="#a33b32" />
        <path d="M-6.6 4.6Q0 6.6 6.7 4.6L7 6.6Q0 8.6-7 6.6Z" fill={gold} />
        <path d="M-3.4 2.2h.01M0 2.8h.01M3.4 2.2h.01" stroke="#fff3d6" strokeWidth="2" strokeLinecap="round" />
      </>
    ),
  },
  scribe: {
    fur: "#9aa0a8",
    dark: "#5f666f",
    light: "#eceff2",
    eyes: "#4d9a62",
    onHead: <path d="M3.4-3.4 9.8-9.4l.9.9-6 6.6Z" fill="#d8b46a" stroke="#8a6a2c" strokeWidth=".5" />,
    neck: collar(
      "#6d4a2c",
      <g transform="translate(0 4)">
        <rect x="-3.2" y="-2.4" width="6.4" height="5" rx="1.2" fill="#c98f5e" />
        <path d="M-2-1h1.2l-.6 1zM.4-1h1.2L1 0zM-1 .8h1.2l-.6 1zM1.2.8h1l-.5 1z" fill="#7a4a24" />
      </g>,
    ),
  },
  ibex: {
    fur: "#efdcb8",
    dark: "#8c5a34",
    light: "#fff7e6",
    eyes: "#5a3416",
    behindHead: (
      <g transform="translate(0 -1) scale(.8)">
        <path d="M-2-6C-3-15-10-18.6-15.4-13.4c-2.6 2.6-2.4 6.4.6 7.6M2-6C3-15 10-18.6 15.4-13.4c2.6 2.6 2.4 6.4-.6 7.6" fill="none" stroke="#6b3d1e" strokeWidth="2.6" strokeLinecap="round" />
        <path d="M-5.4-12.6l-1.6-1.6M-9-14.8l-.8-2M-13-13.8l.2-2.2M5.4-12.6l1.6-1.6M9-14.8l.8-2M13-13.8l-.2-2.2" stroke="#6b3d1e" strokeWidth="1.5" strokeLinecap="round" />
      </g>
    ),
    neck: collar("#6b3d1e", <path d="M-2.6 2.8-1.3 1.6 0 2.8 1.3 1.6 2.6 2.8" fill="none" stroke="#6b3d1e" strokeWidth=".9" />),
  },
  courier: {
    fur: "#3d4552",
    dark: "#252b35",
    light: "#ffffff",
    eyes: "#8fd06a",
    neck: (
      <>
        <path d="M-5.6-1.4Q0 4 5.6-1.4L5 1.6Q0 5.4-5 1.6Z" fill="#d8402f" />
        <path d="M2.8 2.4 7 6.6 4 7 2 3.4Z" fill="#a92c20" />
      </>
    ),
    back: (
      <>
        <path d="M-5.4-.6 4.4-1" stroke="#5a3a1e" strokeWidth="1.4" strokeLinecap="round" />
        <rect x="-4.6" y="0" width="9.4" height="7" rx="1.6" fill="#9a6534" />
        <path d="M-4.6 1.6A1.6 1.6 0 0 1-3 0h6.2a1.6 1.6 0 0 1 1.6 1.6L.1 4.4Z" fill="#7c4e25" />
        <circle cx=".1" cy="4.2" r="1" fill={gold} />
      </>
    ),
  },
  gardener: {
    fur: "#ee9c4e",
    dark: "#b9611b",
    light: "#fff1dc",
    eyes: "#2f7a45",
    onHead: (
      <>
        <path d="M-6.4-3.6Q0-8.4 6.4-3.6" fill="none" stroke="#3f8f52" strokeWidth="1.2" />
        <path d="M-6-3.8q-2.4-1.4-2-3.6 2.4.4 2.6 2.8M-3-5.6q-1.6-2-.4-3.8 2 1.2 1.6 3.4M3-5.6q1.6-2 .4-3.8-2 1.2-1.6 3.4M6-3.8q2.4-1.4 2-3.6-2.4.4-2.6 2.8" fill="#5aa65a" />
        <circle cy="-6.8" r="1.5" fill="#d8402f" />
      </>
    ),
    neck: collar(
      "#3f8f52",
      <g transform="translate(0 4.2)">
        <circle r="2.5" fill="#c8293f" />
        <path d="M-1.2-2.2-1.4-4l1 .8.4-1 .4 1 1-.8-.2 1.8Z" fill="#c8293f" />
      </g>,
    ),
  },
};
