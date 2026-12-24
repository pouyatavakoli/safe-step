import { Children, cloneElement, isValidElement, memo, type ReactNode, type SVGProps } from "react";
import { landmarkPieces } from "./landmarks";
import type { Time } from "./messages";

/** Small drawings that stand on the tiles. The point 0,0 is where each one touches the ground. */
const smallPieces = {
  tree: (
    <>
      <g className="leaf">
        <path d="M-1-5h2v5h-2z" fill="#6d4a2c" />
        <circle cy="-9" r="5" fill="#2f7a45" />
        <circle cx="-1.5" cy="-10.5" r="3" fill="#5aa65a" />
      </g>
    </>
  ),
  cypress: (
    <>
      <g className="leaf">
        <path d="M0-17C4-10 4-3 2.5 0h-5C-4-3-4-10 0-17Z" fill="#1f6540" />
        <path d="M0-17C-3-10-3-4-2 0h1.5Z" fill="#46905a" />
      </g>
    </>
  ),
  house: (
    <>
      <g className="wall">
        <path d="M-5-6 0-10 5-6V0H-5Z" fill="#fff3dc" />
        <path d="M0-10 5-6V0H0Z" fill="#dfc9a3" />
        <path d="M-6-5.5 0-11 6-5.5 5-4.6 0-9-5-4.6Z" fill="#a13d2c" />
      </g>
      <path className="win" fill="#35536b" d="M-3.5-4h2v2h-2z" />
    </>
  ),
  flats: (
    <>
      <g className="wall">
        <path d="M-5-17H1V0h-6z" fill="#f4f0e6" />
        <path d="M1-17 5-14.5V0H1z" fill="#c9c3b5" />
      </g>
      <path className="win" fill="#35536b" d="M-4-15h1.6v2H-4zM-1.4-15H.2v2h-1.6zM-4-11h1.6v2H-4zM-1.4-11H.2v2h-1.6zM-4-7h1.6v2H-4zM-1.4-7H.2v2h-1.6z" />
    </>
  ),
  hill: (
    <>
      <g className="leaf">
        <path d="M-12 0-3-14 2-8 5-11 13 0Z" fill="#7d8896" />
        <path d="M-3-14 2-8-1 0h-6Z" fill="#a9b4c1" />
        <path d="M-3-14-6.5-8.6-3.6-9.6-2-7.6.4-9.8Z" fill="#fff" />
      </g>
    </>
  ),
  dome: (
    <>
      <g className="wall">
        <path d="M-8 0v-6h16v6z" fill="#e9c98f" />
        <path d="M-6-6C-6-13 0-13 0-17 0-13 6-13 6-6Z" fill="#1fa3a5" />
        <path d="M0-17C0-13 6-13 6-6H2C2-11 0-12 0-17Z" fill="#14797d" />
      </g>
      <path className="win" fill="#35536b" d="M-2 0v-3a2 2 0 0 1 4 0v3z" />
    </>
  ),
  /** A pomegranate tree, a fruit people grew here long before the first palaces. */
  pomegranate: (
    <>
      <g className="leaf">
        <path d="M-1-5h2v5h-2z" fill="#6d4a2c" />
        <circle cy="-9" r="5.2" fill="#4d8f3f" />
        <circle cx="-1.6" cy="-10.6" r="3" fill="#77b356" />
        <path d="M-3.6-7.4a1.3 1.3 0 1 0 .1 0ZM2.4-6.4a1.3 1.3 0 1 0 .1 0ZM1-11.6a1.3 1.3 0 1 0 .1 0Z" fill="#c62a3c" />
      </g>
    </>
  ),
  highrise: (
    <>
      <g className="wall">
        <path d="M-4-26H2V0h-6z" fill="#dfe8ec" />
        <path d="M2-26 5.6-23.6V0H2z" fill="#a8b9c4" />
        <path d="M-2-28.6h3v2.6h-3z" fill="#8fa2ae" />
      </g>
      <path className="win" fill="#35536b" d="M-3-24h4v1.4h-4zM-3-21h4v1.4h-4zM-3-18h4v1.4h-4zM-3-15h4v1.4h-4zM-3-12h4v1.4h-4zM-3-9h4v1.4h-4zM-3-6h4v1.4h-4z" />
    </>
  ),
  /** An old courtyard house with a wind catcher. */
  courtyard: (
    <>
      <g className="wall">
        <path d="M-8 0v-6H8v6z" fill="#e6bd85" />
        <path d="M3 0v-6h5v6z" fill="#c99b60" />
        <path d="M2-6v-8h4.4v8z" fill="#f0cf9e" />
        <path d="M4.4-6v-8h2v8z" fill="#c99b60" />
        <path d="M1.4-14h5.6v-1.4H1.4z" fill="#a8763d" />
        <path d="M3-12.6v4M4.2-12.6v4M5.4-12.6v4" stroke="#7b5226" strokeWidth=".6" />
      </g>
      <path className="win" fill="#35536b" d="M-6 0v-3a1.4 1.4 0 0 1 2.8 0v3zM-1.6 0v-3a1.4 1.4 0 0 1 2.8 0v3z" />
    </>
  ),
  shop: (
    <>
      <g className="wall">
        <path d="M-6 0v-8H6v8z" fill="#fff3dc" />
        <path d="M2.6 0v-8H6v8z" fill="#dfc9a3" />
        <path d="M-7-5.4-6-8.6H6l1 3.2z" fill="#b81e45" />
        <path d="M-4.4-5.4-3.8-8.6h2.2l-.4 3.2zM.6-5.4.4-8.6h2.2l.6 3.2z" fill="#fff" />
      </g>
      <path className="win" fill="#35536b" d="M-4.6-4.4h4.4V-1h-4.4zM1.4-4.4h2.2V0H1.4z" />
    </>
  ),
  factory: (
    <>
      <g className="wall">
        <path d="M-9 0v-8l5 3v-3l5 3v-3l5 3V0z" fill="#d9d3c6" />
        <path d="M1 0v-8l5 3V0z" fill="#b1a995" />
        <path d="M7 0 7.6-17h2.6L10.8 0z" fill="#b8573f" />
        <path d="M9 0v-17h1.2L10.8 0z" fill="#8d3e2c" />
        <path d="M7.5-14.6h2.8v1.6H7.4z" fill="#fff" />
      </g>
      <path className="win" fill="#35536b" d="M-7.4-3.4h2V-1h-2zM-3.6-3.4h2V-1h-2zM.2-3.4h2V-1H.2z" />
      <path d="M8.6-19.6a2 2 0 1 1 2-2.4 2.4 2.4 0 1 1 1.4 3.4z" fill="#fff" opacity=".8" />
    </>
  ),
  train: (
    <>
      <path d="M-15 1.4h30M-15 3h30" stroke="#6b5a45" strokeWidth=".7" />
      <path d="M-13 .6v3M-9 .6v3M-5 .6v3M-1 .6v3M3 .6v3M7 .6v3M11 .6v3" stroke="#8a765c" strokeWidth=".9" />
      <g className="wall">
        <path d="M-12-7H8c3 0 5 3 5 7H-12z" fill="#e9edf0" />
        <path d="M-12-2.8h24.4L13 0H-12z" fill="#d6334f" />
      </g>
      <path className="win" fill="#35536b" d="M-10.6-5.8h3v2.2h-3zM-6.4-5.8h3v2.2h-3zM-2.2-5.8h3v2.2h-3zM2-5.8h3v2.2H2zM6.2-5.8H8c1.4 0 2.4 1 2.8 2.2H6.2z" />
    </>
  ),
  /** A garden pool with goldfish. */
  pool: (
    <>
      <path d="M-8 0-5-4.4H6L8 0 5 3.4H-6z" fill="#e6d3ab" />
      <path d="M-6 0-4-3H5L6.4 0 4.2 2.2h-9z" fill="#2c9cc4" />
      <path d="M-2.4-.2c1-1 2-1 2.8 0l1-.8v1.6l-1-.6c-.8.8-1.8.8-2.8-.2ZM1.6 1.4c.6-.6 1.2-.6 1.7 0l.7-.5v1l-.7-.4c-.5.5-1.1.5-1.7-.1Z" fill="#ff8a3c" />
      <path d="M0-3v-4M0-7c-1.6 0-2.4 1-2.6 2.4M0-7c1.6 0 2.4 1 2.6 2.4" stroke="#d5f3f8" strokeWidth=".7" fill="none" />
    </>
  ),
  pitch: (
    <>
      <g className="leaf">
        <path d="M-10 1-7-6.4H9L11 1z" fill="#4e9b4a" />
        <path d="M-8.6 0-6-5.6H8.2L9.6 0ZM1-5.6V0M-1-2.8a2 1.2 0 1 0 4 0 2 1.2 0 1 0-4 0" stroke="#fff" strokeWidth=".6" fill="none" />
      </g>
      <circle cx="4.4" cy="-1.6" r="1.1" fill="#fff" stroke="#17324d" strokeWidth=".4" />
    </>
  ),
  field: (
    <>
      <g className="leaf">
        <path d="M-10 1-6-6H10L8 1z" fill="#c79a3c" />
        <path d="M-7.4 0-4-5.4M-3.6 0-.8-5.4M.4 0 2.4-5.4M4.4 0 5.8-5.4M7.4 0 8.8-5.4" stroke="#6f9a3c" strokeWidth="1.5" />
      </g>
    </>
  ),
  /** Fallen columns, a sign that somebody lived here long ago. */
  ruin: (
    <>
      <g className="wall">
        <path d="M-9 1V-1h18v2z" fill="#b7a98f" />
        <path d="M-7-1v-11h3V-1zM3-1v-7l3-1.4V-1z" fill="#e3d8c1" />
        <path d="M-5.4-1v-11H-4V-1zM4.8-1v-8l1.2-.4V-1z" fill="#bcae92" />
        <path d="M-9-12c1.4-1.6 5.6-1.6 7 0l-1 1.8h-5z" fill="#cfc2a6" />
        <path d="M-1.6 1v-2.6h4V1z" fill="#d6c9ad" />
      </g>
    </>
  ),
  goat: (
    <>
      <path d="M-5-5.6C-3-7 2-6.6 3.6-6L5-8.6l2 .6 1.4 2.2-1.6.8-1-.2L5-2.6V0H4v-2.4H-3V0h-1v-2.6C-5.6-3-6-4.6-5-5.6Z" fill="#8a6a48" />
      <path d="M5.4-8.4C4-13 0-13-1-10M6.2-8.4C5.4-12 2.6-12.6 1.4-11" stroke="#5b4129" strokeWidth=".8" fill="none" strokeLinecap="round" />
    </>
  ),
};

const pieces = { ...smallPieces, ...landmarkPieces };

export type LandmarkName = keyof typeof landmarkPieces;
export type PieceName = keyof typeof pieces;

/** The colour of windows. At night they glow. */
const glass = { day: "#35536b", night: "#ffd45e" };

const darker = (colour: string) => `#${(colour.length === 4 ? [...colour.slice(1)].map((c) => c + c) : colour.slice(1).match(/../g)!).map((pair) => Math.round(parseInt(pair, 16) * 0.58).toString(16).padStart(2, "0")).join("")}`;
const isHex = (value: unknown): value is string => typeof value === "string" && /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(value);

/**
 * Repaints a drawing for the time of day. Style sheets do not reach inside `<use>` copies,
 * and a filter on hundreds of copies is slow on phones, so the colours themselves change.
 */
function paint(node: ReactNode, time: Time): ReactNode {
  if (Array.isArray(node)) return Children.map(node, (child) => paint(child as ReactNode, time));
  if (!isValidElement<SVGProps<SVGElement>>(node)) return node;
  const { className, fill, stroke, children } = node.props;
  if (className === "beacon") return time === "night" ? node : null;
  if (className === "win") return cloneElement(node, { fill: glass[time] });
  if (time === "day") return cloneElement(node, undefined, paint(children, time));
  return cloneElement(node, { ...(isHex(fill) && { fill: darker(fill) }), ...(isHex(stroke) && { stroke: darker(stroke) }) }, paint(children, time));
}

/** Draws each piece once. `Piece` then places copies of it, which keeps the board light. */
export const PieceDefinitions = memo(function PieceDefinitions({ time }: { time: Time }) {
  return Object.entries(pieces).map(([name, drawing]) => (
    <g key={name} id={`piece-${name}`}>
      {paint(drawing, time)}
    </g>
  ));
});

export function Piece({ name, x, y, scale }: { name: PieceName; x: number; y: number; scale: number }) {
  return <use href={`#piece-${name}`} transform={`translate(${x.toFixed(1)} ${y.toFixed(1)}) scale(${scale.toFixed(2)})`} />;
}

export function Taxi() {
  return (
    <>
      <ellipse cy="1" rx="13" ry="3" fill="#0003" />
      <path d="M-12-2v-4l3-1 3-5H5l4 5 3 1v4Z" fill="#f2b632" />
      <path d="M-5-10.6-7-7H-.5v-3.6zM.8-10.6V-7H7L4.4-10.6z" fill="#17324d" />
      <path d="M-2.5-14.5h5v2.6h-5z" fill="#fff" />
      <circle cx="-7" cy="-1.4" r="2.6" fill="#17324d" />
      <circle cx="7" cy="-1.4" r="2.6" fill="#17324d" />
    </>
  );
}
