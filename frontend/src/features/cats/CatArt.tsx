import type { ReactNode } from "react";
import type { CatActivity, CatBreed } from "@/lib/types";
import { looks, type Look } from "./costumes";
import "./cats.css";

type Spot = readonly [x: number, y: number];
type Pose = { head: Spot; neck: Spot; back: Spot; /** Leans the neck and back, in degrees. */ lean?: number; behind: ReactNode; body: ReactNode; front?: ReactNode; asleep?: boolean };

const tail = (path: string, look: Look, origin: string) => (
  <g className="cat-tail" style={{ transformOrigin: origin }}>
    <path d={path} fill="none" stroke={look.fur} strokeWidth="3.6" strokeLinecap="round" />
    <path d={path} fill="none" stroke={look.dark} strokeWidth="3.6" strokeLinecap="round" pathLength="10" strokeDasharray="2 20" strokeDashoffset="-8.6" />
  </g>
);
const leg = (x: number, look: Look, name: string, color = look.fur) => (
  <g className={`cat-leg ${name}`} style={{ transformOrigin: `${x}px -9px` }}>
    <path d={`M${x}-10V-1.6`} stroke={color} strokeWidth="3.4" strokeLinecap="round" />
    <path d={`M${x - 0.6}-1.5h.8`} stroke={look.light} strokeWidth="3" strokeLinecap="round" />
  </g>
);

/* The cat stands on the point 0,0 and looks left. */
const poses: Record<CatActivity, (look: Look) => Pose> = {
  sleep: (look) => ({
    head: [-9, -6],
    neck: [-6.5, -1.6],
    back: [5, -11.4],
    asleep: true,
    behind: null,
    body: (
      <g className="cat-breath">
        <path d="M-9 0C-11-9-2-13.4 5-12.6 14-11.6 17-4 13 0Z" fill={look.fur} />
        <path d="M3-12.6 2.2-8.6M7-12 5.8-8.2M10.6-10.2 9-7" stroke={look.dark} strokeWidth="1.7" strokeLinecap="round" />
        <path d="M4-1C4-6.4 11-7.4 13.4-3.4" fill="none" stroke={look.dark} strokeWidth=".9" opacity=".5" />
      </g>
    ),
    front: (
      <>
        <path d="M13.4-2.6C9 1.4 1 1 -3-1" fill="none" stroke={look.fur} strokeWidth="3.6" strokeLinecap="round" />
        <path d="M0-.1-3-1" stroke={look.dark} strokeWidth="3.6" strokeLinecap="round" />
      </>
    ),
  }),
  walk: (look) => ({
    head: [-11, -18],
    neck: [-8.4, -12.6],
    back: [2, -16.6],
    behind: (
      <>
        {tail("M10-13.5C17-13 15-21 18.5-25", look, "10px -13px")}
        {leg(-4, look, "is-far", look.dark)}
        {leg(9.4, look, "is-near", look.dark)}
      </>
    ),
    body: (
      <>
        <path d="M-10.4-12C-10.4-17-5-17.4 1-17s11.4.2 11.4 5.4C12.4-7 8-6.6 1-7S-10-6.4-10.4-12Z" fill={look.fur} />
        <path d="M-1.4-17-1-13.4M2.6-17l.4 3.6M6.6-16.8l.2 3.4" stroke={look.dark} strokeWidth="1.7" strokeLinecap="round" />
        <path d="M-8-7.6Q0-5.8 8-7.4" stroke={look.light} strokeWidth="1.6" fill="none" strokeLinecap="round" />
        {leg(-7, look, "is-near")}
        {leg(6.4, look, "is-far")}
      </>
    ),
  }),
  groom: (look) => ({
    head: [-2.4, -20],
    neck: [-1.6, -13.8],
    back: [5.6, -10],
    lean: 42,
    behind: tail("M7-1.8C14-1 17-3.6 17.4-7.4", look, "7px -2px"),
    body: (
      <>
        <path d="M-7 0C-9-9-6-17 0-17 7-17 12-8 10 0Z" fill={look.fur} />
        <path d="M6.2-13.4 3.8-11M8.8-9.6 6-7.8" stroke={look.dark} strokeWidth="1.7" strokeLinecap="round" />
        <path d="M-6 0C-7-7-5-13.6-1.6-13.6 1-13.6 1.6-7 1 0Z" fill={look.light} />
        <path d="M2.4 0C2-6.6 9.6-7.6 10 0Z" fill={look.fur} stroke={look.dark} strokeOpacity=".35" strokeWidth=".7" />
        <path d="M-5.4-1.5h3" stroke={look.light} strokeWidth="3" strokeLinecap="round" />
      </>
    ),
    front: (
      <g className="cat-paw" style={{ transformOrigin: "-4px -9px" }}>
        <path d="M-4-9-9.4-13.4-8.2-16.8" fill="none" stroke={look.fur} strokeWidth="3.4" strokeLinecap="round" strokeLinejoin="round" />
        <path d="M-8.4-16.4-8.2-17" stroke={look.light} strokeWidth="3.2" strokeLinecap="round" />
      </g>
    ),
  }),
  play: (look) => ({
    head: [-8.4, -10],
    neck: [-5.6, -5.2],
    back: [3.6, -13],
    lean: -24,
    behind: (
      <>
        {tail("M10-14C15-17 11-23 15.4-26", look, "10px -14px")}
        <path d="M10.6-10V-1.6" stroke={look.dark} strokeWidth="3.6" strokeLinecap="round" />
      </>
    ),
    body: (
      <>
        <path d="M-9-3C-9-9-2-11 3-14.6c4-3 10.4-2 10.4 3.4C13.4-6 8-5.6 3-3.4-1-1.6-8 1.4-9-3Z" fill={look.fur} />
        <path d="M1.2-13.2 3-9.8M4.6-15.4 6.2-12M8.4-16.2 9.2-12.8" stroke={look.dark} strokeWidth="1.7" strokeLinecap="round" />
        <path d="M8-9V-1.6" stroke={look.fur} strokeWidth="3.8" strokeLinecap="round" />
        <path d="M7.4-1.5h.8M-6-1.6h-6.4" stroke={look.light} strokeWidth="3.2" strokeLinecap="round" />
      </>
    ),
    front: (
      <>
        <g className="cat-bat" style={{ transformOrigin: "-6px -4px" }}>
          <path d="M-6-3.4-13.4-4.6" stroke={look.fur} strokeWidth="3.4" strokeLinecap="round" />
          <path d="M-13-4.5h-.6" stroke={look.light} strokeWidth="3.4" strokeLinecap="round" />
        </g>
        <g className="cat-ball">
          <circle cx="-20" cy="-3.4" r="3.4" fill="#c8293f" />
          <path d="M-21.6-6.4l-.4-2.4 1.3 1 .7-1.4.7 1.4 1.3-1-.4 2.4Z" fill="#a31d33" />
          <path d="M-21.6-4.6q.6-1.4 1.8-1.4" fill="none" stroke="#f08a97" strokeWidth=".9" strokeLinecap="round" />
        </g>
      </>
    ),
  }),
  guard: (look) => ({
    head: [0, -21.6],
    neck: [0, -15.4],
    back: [6, -10],
    lean: 62,
    behind: (
      <>
        {tail("M5-2C13 0 16-3 14.6-8.6", look, "5px -2px")}
        <g>
          <path d="M-10.4 0V-30" stroke="#7a5228" strokeWidth="1.3" strokeLinecap="round" />
          <path d="M-10.4-36-12.2-31-10.4-29-8.6-31Z" fill="#c3ccd6" />
          <circle cx="-10.4" cy="-.6" r="1.5" fill={"#e9b43a"} />
        </g>
      </>
    ),
    body: (
      <>
        <path d="M-7.4 0C-8.6-9-6-18 0-18S8.6-9 7.4 0Z" fill={look.fur} />
        <path d="M-7.6-7.4-5-6.8M-7.2-11-4.8-10.2M7.6-7.4 5-6.8M7.2-11 4.8-10.2" stroke={look.dark} strokeWidth="1.6" strokeLinecap="round" />
        <path d="M-4 0C-5-7-3-14 0-14S5-7 4 0Z" fill={look.light} />
        <path d="M0-7V-1" stroke={look.dark} strokeOpacity=".4" strokeWidth=".8" />
        <path d="M-3.4-1.5h.8M2.6-1.5h.8" stroke={look.light} strokeWidth="3.2" strokeLinecap="round" />
      </>
    ),
    front: (
      <g>
        <circle cx="-8.8" cy="-8.6" r="4.6" fill="#8a5a2e" />
        <circle cx="-8.8" cy="-8.6" r="3.2" fill="none" stroke="#e9b43a" strokeWidth=".9" />
        <circle cx="-8.8" cy="-8.6" r="1.3" fill="#e9b43a" />
      </g>
    ),
  }),
};

function Head({ look, asleep }: { look: Look; asleep?: boolean }) {
  return (
    <g className="cat-head">
      {look.behindHead}
      <path d="M-6.8-8.4-3.2-5.6h6.4L6.8-8.4Q8.2-3 7.4.6C6.8 4.4 3.8 6.4 0 6.4S-6.8 4.4-7.4.6-6.8-8.4-6.8-8.4Z" fill={look.fur} />
      <path d="M-6-6.4-4.2-5-6.6-3zM6-6.4 4.2-5 6.6-3z" fill={look.dark} />
      <path d="M-1.6-5.4-1.3-3.4M0-5.6V-3M1.6-5.4 1.3-3.4" stroke={look.dark} strokeWidth=".9" strokeLinecap="round" />
      <path d="M-4 3.2C-4 1.2-1.6 1.4 0 1.6 1.6 1.4 4 1.2 4 3.2S2 5.8 0 5.8-4 5.2-4 3.2Z" fill={look.light} />
      {asleep ? (
        <path d="M-5 .4q1.5 1.4 3 0M2 .4q1.5 1.4 3 0" stroke="#3a2a1c" strokeWidth="1" fill="none" strokeLinecap="round" />
      ) : (
        <g className="cat-eyes">
          <ellipse cx="-3.4" cy="-.3" rx="1.7" ry="1.9" fill={look.eyes} />
          <ellipse cx="3.4" cy="-.3" rx="1.7" ry="1.9" fill={look.eyes} />
          <ellipse cx="-3.4" cy="-.3" rx=".8" ry="1.6" fill="#17202b" />
          <ellipse cx="3.4" cy="-.3" rx=".8" ry="1.6" fill="#17202b" />
          <path d="M-3-1.1h.01M3.8-1.1h.01" stroke="#fff" strokeWidth=".9" strokeLinecap="round" />
        </g>
      )}
      <path d="M-1 2h2L0 3.2Z" fill="#d0626c" />
      <path d="M0 3.2q-.8 1.4-2 .9M0 3.2q.8 1.4 2 .9" stroke="#3a2a1c" strokeWidth=".6" fill="none" strokeLinecap="round" />
      <path d="M-4.6 2.6-9 1.8M-4.6 3.6-8.8 4.2M4.6 2.6 9 1.8M4.6 3.6 8.8 4.2" stroke="#3a2a1c" strokeOpacity=".35" strokeWidth=".45" strokeLinecap="round" />
      {look.onHead}
    </g>
  );
}

/** One cat, drawn around the point where it stands. Put it inside an SVG. */
export function CatArt({ breed, activity }: { breed: CatBreed; activity: CatActivity }) {
  const look = looks[breed];
  const { head, neck, back, lean = 0, behind, body, front, asleep } = poses[activity](look);
  return (
    <g className={`cat-art is-${activity}`}>
      <ellipse cx="1" cy=".8" rx={activity === "guard" ? 11 : 14} ry="2.6" fill="#0b233833" />
      {behind}
      {body}
      {look.back && <g transform={`translate(${back[0]} ${back[1]}) rotate(${look.upright ? lean * 0.15 : lean})`}>{look.back}</g>}
      {asleep && front}
      <g transform={`translate(${neck[0]} ${neck[1]})`}>{look.neck}</g>
      <g transform={`translate(${head[0]} ${head[1]})`}>
        <Head look={look} asleep={asleep} />
      </g>
      {!asleep && front}
      {asleep && (
        <g className="cat-dream" fill="none" strokeLinejoin="round" strokeLinecap="round">
          {["M-2 -18.4h3l-3 3.4h3", "M2.4 -24.4h4l-4 4.4h4"].map((letter) => (
            <g key={letter}>
              <path d={letter} stroke="#17324d" strokeWidth="2.6" />
              <path d={letter} stroke="#fff" strokeWidth="1.1" />
            </g>
          ))}
        </g>
      )}
    </g>
  );
}

/** A cat on its own, for pages. */
export function CatPicture({ breed, activity, className = "" }: { breed: CatBreed; activity: CatActivity; className?: string }) {
  return (
    <svg viewBox="-28 -39 52 43" className={className} aria-hidden="true">
      <CatArt breed={breed} activity={activity} />
    </svg>
  );
}
