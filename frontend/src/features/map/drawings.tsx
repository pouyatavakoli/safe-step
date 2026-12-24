/** Small drawings that stand on the tiles. The point 0,0 is where each one touches the ground. */
const pieces = {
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
      <path className="win" d="M-3.5-4h2v2h-2z" />
    </>
  ),
  flats: (
    <>
      <g className="wall">
        <path d="M-5-17H1V0h-6z" fill="#f4f0e6" />
        <path d="M1-17 5-14.5V0H1z" fill="#c9c3b5" />
      </g>
      <path className="win" d="M-4-15h1.6v2H-4zM-1.4-15H.2v2h-1.6zM-4-11h1.6v2H-4zM-1.4-11H.2v2h-1.6zM-4-7h1.6v2H-4zM-1.4-7H.2v2h-1.6z" />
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
      <path className="win" d="M-2 0v-3a2 2 0 0 1 4 0v3z" />
    </>
  ),
  wheat: (
    <>
      <g className="leaf">
        <path d="M-6 0c0-5-1-7-2-9M-2 0v-10M2 0c0-5 1-7 2-9" stroke="#9c6f1c" strokeWidth="1.6" fill="none" strokeLinecap="round" />
      </g>
    </>
  ),
  milad: (
    <>
      <g className="wall">
        <path d="M-2.4 0-1-40h2L2.4 0Z" fill="#e9edf0" />
        <path d="M0-40h1L2.4 0H0Z" fill="#b8c3cc" />
        <path d="M-7-38h14l-3 8h-8z" fill="#d9e1e6" />
        <path d="M0-38h7l-3 8H0z" fill="#9fb0bc" />
        <path d="M-6-41H6l1 3H-7z" fill="#5c7386" />
        <path d="M-.6-60h1.2v19H-.6z" fill="#b81e45" />
      </g>
      <circle className="beacon" cy="-60" r="2.4" fill="#ff5a5a" />
      <path className="win" d="M-5-36.5h10v1.4H-5z" />
    </>
  ),
  azadi: (
    <>
      <g className="wall">
        <path d="M-15 0C-8-6-7-14-7-24H7C7-14 8-6 15 0H7C5-6 4-12 0-12S-5-6-7 0Z" fill="#fbf7ee" />
        <path d="M0-24h7C7-14 8-6 15 0H7C5-6 4-12 0-12Z" fill="#cfd3d1" />
        <path d="M-7-28H7v4H-7z" fill="#e8ecea" />
        <path d="M-3-12C-3-17 0-17 0-20 0-17 3-17 3-12Z" fill="#2aa5a4" />
      </g>
    </>
  ),
};

export type PieceName = keyof typeof pieces;

/** Draws each piece once. `Piece` then places copies of it, which keeps the board light. */
export function PieceDefinitions() {
  return Object.entries(pieces).map(([name, drawing]) => (
    <g key={name} id={`piece-${name}`}>
      {drawing}
    </g>
  ));
}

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
