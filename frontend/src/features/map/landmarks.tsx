/** Seven round walls, one above the other, as Herodotus describes Ecbatana: from the lowest and widest to the golden top. */
const sevenWalls: [top: string, side: string][] = [["#fbf7ee", "#cfc8b8"], ["#3a3f47", "#23272d"], ["#c4304c", "#8f1c35"], ["#2f7fb8", "#1f5a87"], ["#e9803c", "#b85a1f"], ["#d5dde2", "#9fb0bc"], ["#f2c23e", "#b8862f"]];

/** Buildings and places that people know, drawn like the other pieces. The point 0,0 is where each one touches the ground. */
export const landmarkPieces = {
  milad: (
    <>
      <g className="wall">
        <path d="M-7 0-3-5h6L7 0Z" fill="#cfd8dd" />
        <path d="M-2.4-4-1-40h2L2.4-4Z" fill="#e9edf0" />
        <path d="M0-40h1L2.4-4H0Z" fill="#b8c3cc" />
        <path d="M-7-38h14l-3 8h-8z" fill="#d9e1e6" />
        <path d="M0-38h7l-3 8H0z" fill="#9fb0bc" />
        <path d="M-6-41H6l1 3H-7z" fill="#5c7386" />
        <path d="M-.6-60h1.2v19H-.6z" fill="#b81e45" />
      </g>
      <circle className="beacon" cy="-60" r="2.4" fill="#ff5a5a" />
      <path className="win" fill="#35536b" d="M-5-36.5h10v1.4H-5zM-4.4-34.4h8.8v1.2h-8.8z" />
    </>
  ),
  azadi: (
    <>
      <ellipse className="leaf" cy="1" rx="22" ry="5" fill="#6fae55" />
      <g className="wall">
        <path d="M-15 0C-8-6-7-14-7-24H7C7-14 8-6 15 0H7C5-6 4-12 0-12S-5-6-7 0Z" fill="#fbf7ee" />
        <path d="M0-24h7C7-14 8-6 15 0H7C5-6 4-12 0-12Z" fill="#cfd3d1" />
        <path d="M-7-28H7v4H-7z" fill="#e8ecea" />
        <path d="M-5-28v4M-2.5-28v4M2.5-28v4M5-28v4" stroke="#aab4b6" strokeWidth=".6" />
        <path d="M-3-12C-3-17 0-17 0-20 0-17 3-17 3-12Z" fill="#2aa5a4" />
        <path d="M-10.6-4C-6.6-9-6-15-6-23M10.6-4C6.6-9 6-15 6-23" stroke="#c3cac9" strokeWidth=".7" fill="none" />
      </g>
    </>
  ),
  golestan: (
    <>
      <g className="wall">
        <path d="M-17 0v-11h34V0Z" fill="#f3d9a0" />
        <path d="M-6-11h12v-3H-6Z" fill="#e2bd74" />
        <path d="M-13-11h7v-13h-7ZM6-11h7v-13H6Z" fill="#f7e4b8" />
        <path d="M-9.5-11H-6v-13h-3.5ZM9.5-11H13v-13H9.5Z" fill="#dcb469" />
        <path d="M-14-24h9l-1.4-3h-6.2ZM5-24h9l-1.4-3H6.4Z" fill="#1f8f9c" />
        <path d="M-9.5-27v-4M9.5-27v-4" stroke="#b8862f" strokeWidth="1" />
        <path d="M-17-9.4h34M-17-2h34" stroke="#1f8f9c" strokeWidth="1.2" />
        <path d="M-4 0v-6.5a4 4 0 0 1 8 0V0Z" fill="#1f8f9c" />
      </g>
      <path className="win" fill="#35536b" d="M-12-21h5v6h-5zM7-21h5v6H7zM-15-7.5h3v4h-3zM-10-7.5h3v4h-3zM7-7.5h3v4H7zM12-7.5h3v4h-3zM-2.4 0v-6a2.4 2.4 0 0 1 4.8 0v6z" />
    </>
  ),
  bazaar: (
    <>
      <g className="wall">
        <path d="M-18-8a5 5 0 0 1 10 0ZM8-8a5 5 0 0 1 10 0Z" fill="#e0a868" />
        <path d="M-19 0v-8H19v8Z" fill="#d38c4f" />
        <path d="M-8 0v-19H8V0Z" fill="#efc489" />
        <path d="M2 0v-19h6V0Z" fill="#d7a462" />
        <path d="M-5.4 0v-9C-5.4-13 0-14 0-17 0-14 5.4-13 5.4-9v9Z" fill="#1c6f85" />
        <path d="M-3.6 0v-8.4C-3.6-11.4 0-12 0-14.4 0-12 3.6-11.4 3.6-8.4V0Z" fill="#4b2a1a" />
        <path d="M-8-19H8l-1-2H-7Z" fill="#1c6f85" />
      </g>
      <path className="win" fill="#35536b" d="M-16 0v-4a1.8 1.8 0 0 1 3.6 0v4zM12.4 0v-4a1.8 1.8 0 0 1 3.6 0v4zM-1 0v-5h2v5z" />
      <path d="M-9 1.6h18l-1.4 1.6H-7.6z" fill="#b81e45" />
    </>
  ),
  museum: (
    <>
      <g className="wall">
        <path d="M-15 0v-20h30V0Z" fill="#c7794a" />
        <path d="M7 0v-20h8V0Z" fill="#a65d35" />
        <path d="M-7 0v-9C-7-15-3-17 0-18 3-17 7-15 7-9v9Z" fill="#5b2f1d" />
        <path d="M-12.6-17v14M-10-17v14M10-17v14M12.6-17v14" stroke="#e2a274" strokeWidth=".9" />
        <path d="M-15-21.6h30V-20h-30Z" fill="#e2a274" />
      </g>
      <path className="win" fill="#35536b" d="M-2 0v-4.6h4V0z" />
    </>
  ),
  theatre: (
    <>
      <g className="wall">
        <ellipse cy="-1" rx="16" ry="4.6" fill="#e6dccb" />
        <path d="M-12-1.6V-13h24v11.4a12 3.4 0 0 1-24 0Z" fill="#efe2c8" />
        <path d="M3 1.7V-13h9v11.4C12 0 8 1.4 3 1.7Z" fill="#cdb893" />
        <path d="M-11-1v-11M-7.4 1v-13M-3.4 1.6v-13.6M.6 1.8V-12M4.6 1.6V-12M8.4 1V-12M11.4-1v-11" stroke="#a88f63" strokeWidth=".9" />
        <ellipse cy="-14" rx="14" ry="3.8" fill="#f8efdd" />
        <ellipse cy="-15" rx="9" ry="2.2" fill="#1f8f9c" />
      </g>
      <path className="win" fill="#35536b" d="M-5.6-4h2V.8h-2zM-1.6-4h2V1h-2zM2.4-4h2V.8h-2z" />
    </>
  ),
  bridge: (
    <>
      <g className="wall">
        <path d="M-9 1-12-6M-9 1-6-6M8 0 5-8M8 0l3.6-7" stroke="#8a4a3a" strokeWidth="1.8" strokeLinecap="round" />
        <path d="M-24-3C-12-9 8-13 25-8v3C9-9.6-11-6-24 0Z" fill="#c65a42" />
        <path d="M-24-3C-12-9 8-13 25-8v1C9-12-11-8-24-2Z" fill="#f0a184" />
        <path d="M-22-6.6C-11-12 8-16 23.6-11.4" stroke="#7a2f22" strokeWidth=".7" fill="none" />
        <path d="M-18-4.6v-3.6M-12-6.8v-3.6M-5-8.8v-3.6M2-10v-3.6M9-10.4V-14M16-9.8v-3.6M22-8.6V-12" stroke="#7a2f22" strokeWidth=".6" />
      </g>
      <path className="leaf" d="M-27 2a5 5 0 0 1 9-3 4 4 0 0 1 5 3ZM13 2a5 5 0 0 1 8-3 4 4 0 0 1 6 3Z" fill="#3c8a4d" />
    </>
  ),
  tower: (
    <>
      <g className="wall">
        <path d="M-8 0-7-19H7L8 0Z" fill="#cf9257" />
        <path d="M1 0v-19h6L8 0Z" fill="#a96f3b" />
        <path d="M-5.4 0-4.8-19M-2.4 0-2-19M.8 0v-19M3.8 0 3.4-19M6.2 0 5.6-19" stroke="#8a5529" strokeWidth=".7" />
        <path d="M-8-19H8l.6-2.6H-8.6Z" fill="#e4b27b" />
        <path d="M-1.8 0v-5L0-7.4 1.8-5v5Z" fill="#4b2a1a" />
      </g>
    </>
  ),
  spring: (
    <>
      <g className="leaf">
        <path d="M-17 0-13-9-7-13-1-10 5-15l7 6 5 9Z" fill="#a08c70" />
        <path d="M5-15l7 6 5 9H6L3-7Z" fill="#7f6c54" />
        <path d="M-10-3v-5.6h9V-3Z" fill="#c9b794" />
        <path d="M-8-3.6v-3.2M-6-3.6v-3.2M-4-3.6v-3.2" stroke="#7f6c54" strokeWidth="1" />
      </g>
      <path d="M-19 1C-13-3 11-3 17 1 12 5.4-13 5.4-19 1Z" fill="#2aa5c4" />
      <path d="M-10 1.6q2.5-1.4 5 0t5 0 5 0" stroke="#d5f3f8" strokeWidth=".8" fill="none" />
    </>
  ),
  mound: (
    <>
      <g className="leaf">
        <path d="M-17 0C-12-10-5-13 0-12S12-9 17 0Z" fill="#c39a62" />
        <path d="M2-12C8-11.4 13-8 17 0H6C7-5 5-9 2-12Z" fill="#a07b48" />
        <path d="M-12-5.4C-5-8 5-8 12-5" stroke="#a07b48" strokeWidth=".8" fill="none" />
      </g>
      <g className="wall">
        <path d="M-8 1C-11-2-9.6-6-7-6.6V-9h4v2.4C-.4-6 .8-2-2 1Z" fill="#6b7078" />
        <path d="M-4 1C-1.6-1.6-2-5-4-6.6V-9h1v2.4C-.4-6 .8-2-2 1Z" fill="#4a4f57" />
        <path d="M-3-8 1.6-9.6 1-7.4-1.6-6Z" fill="#6b7078" />
        <path d="M-9.4-3.6h8.8" stroke="#e8edf0" strokeWidth=".7" />
      </g>
    </>
  ),
  cablecar: (
    <>
      <path d="M-26-10 0-24 24-36" stroke="#33475b" strokeWidth=".8" fill="none" />
      <g className="wall">
        <path d="M-2.6 0-.8-25H.8L2.6 0Z" fill="#8b98a5" />
        <path d="M-4-25h8v1.6h-8z" fill="#33475b" />
      </g>
      <g className="cabin">
        <path d="M-14-16.4v3.4" stroke="#33475b" strokeWidth=".9" />
        <rect x="-18" y="-13" width="8" height="7.4" rx="2" fill="#d6334f" />
        <path className="win" fill="#35536b" d="M-16.8-11.6h5.6v3h-5.6z" />
      </g>
    </>
  ),
  lake: (
    <>
      <path d="M-26 0C-24-8-8-10 2-8S25-6 26 0 8 9-4 8-27 6-26 0Z" fill="#e8d09b" />
      <path d="M-23 0C-21-6-8-8 2-6S22-5 23 0 8 7-4 6-24 5-23 0Z" fill="#2f9fc4" />
      <path d="M-14-1q2.5-1.6 5 0t5 0M2 3q2.5-1.6 5 0t5 0" stroke="#c9eef7" strokeWidth=".9" fill="none" />
      <path d="M4-2.4h8l-1.6 2.6H5.6ZM7.6-3v-7l4.6 6.4Z" fill="#fff" />
      <path d="M7-3v-6L3.6-3.6Z" fill="#d6334f" />
      <path d="M-13 2.6c0-2 3-2.4 4-.6 2 .4 2 2 .4 2.4h-3.6c-.8-.2-1-1-.8-1.8ZM-9.4 2.4c-1.6-2.6.8-4 1.6-2.8" fill="#fff" stroke="#fff" strokeWidth=".6" />
    </>
  ),
  stadium: (
    <>
      <g className="wall">
        <path d="M-24-6V-1C-24 5-13 9 0 9S24 5 24-1v-5Z" fill="#b9c2c8" />
        <ellipse cy="-6" rx="24" ry="9.6" fill="#e6ebee" />
        <ellipse cy="-5.6" rx="19" ry="6.8" fill="#4a86b8" />
        <ellipse cy="-5" rx="14.4" ry="4.8" fill="#c7673f" />
      </g>
      <g className="leaf">
        <ellipse cy="-4.8" rx="11.4" ry="3.6" fill="#55a24d" />
        <path d="M0-8.4v7.2M-2-4.8a2 1 0 1 0 4 0 2 1 0 1 0-4 0" stroke="#fff" strokeWidth=".5" fill="none" />
      </g>
      <path d="M-20-9v-9M20-9v-9" stroke="#6b7a86" strokeWidth="1" />
      <path className="win" fill="#35536b" d="M-22.4-20h4.8v2.6h-4.8zM17.6-20h4.8v2.6h-4.8z" />
    </>
  ),
  palace: (
    <>
      <g className="wall">
        <path d="M-15 0v-10h30V0Z" fill="#fbf7ee" />
        <path d="M6 0v-10h9V0Z" fill="#dcd6c8" />
        <path d="M-6-10 0-15.6 6-10Z" fill="#e9e2d2" />
        <path d="M-15-10h30l-2-3H-13Z" fill="#5d9a86" />
        <path d="M-6-10 0-15.6 6-10Z" fill="#fff" />
        <path d="M-5 0v-9M-1.7 0v-9M1.7 0v-9M5 0v-9" stroke="#cfc8b8" strokeWidth="1.3" />
        <path d="M-16 0h32v1.6h-32Z" fill="#cfc8b8" />
      </g>
      <path className="win" fill="#35536b" d="M-13-7.4h2.4v4H-13zM-9.4-7.4H-7v4h-2.4zM7-7.4h2.4v4H7zM10.6-7.4H13v4h-2.4z" />
    </>
  ),
  plane: (
    <>
      <path d="M-24 3H26l-4 4h-46Z" fill="#5d6b78" />
      <path d="M-18 5h5M-8 5h5M2 5h5M12 5h5" stroke="#fff" strokeWidth=".8" />
      <g className="plane">
        <path d="M-15-5-18-12h3.4l4 5H9C13-7 16-5.4 16-3.6S13-1 9-1H-10C-13-1-15-3-15-5Z" fill="#fff" />
        <path d="M-10-1H9C13-1 16-2 16-3.6L-14-3.4C-13.4-2-12-1-10-1Z" fill="#c9d4dc" />
        <path d="M-15-5-18-12h3.4l3 4.4Z" fill="#1f8f9c" />
        <path d="M3-3.4-6 4h4L9-3.4Z" fill="#9fb0bc" />
        <path d="M-7-5h1.4M-4-5h1.4M-1-5H.4M2-5h1.4M5-5h1.4" stroke="#17324d" strokeWidth="1.2" />
      </g>
    </>
  ),
  station: (
    <>
      <g className="wall">
        <path d="M-19 0v-10h38V0Z" fill="#ecdcbc" />
        <path d="M-6 0v-15H6V0Z" fill="#f8edd5" />
        <path d="M2 0v-15h4V0Z" fill="#d6c094" />
        <path d="M-19-10h13v-1.6h-13ZM6-10h13v-1.6H6Z" fill="#b98d4f" />
        <circle cy="-11" r="2.4" fill="#fff" stroke="#17324d" strokeWidth=".7" />
        <path d="M0-12.4V-11h1.2" stroke="#17324d" strokeWidth=".6" fill="none" />
      </g>
      <path className="win" fill="#35536b" d="M-16-7.4h2.4V-2H-16zM-11.6-7.4h2.4V-2h-2.4zM9.2-7.4h2.4V-2H9.2zM13.6-7.4H16V-2h-2.4zM-2 0v-6h4v6z" />
    </>
  ),
  gate: (
    <>
      <g className="wall">
        <path d="M-15 0-13-9C-8-9-3-14-1.4-19L0-17l1.4-2C3-14 8-9 13-9L15 0H11L9.6-5C5-6 2-9 0-13-2-9-5-6-9.6-5L-11 0Z" fill="#f7f6f1" />
        <path d="M0-17l1.4-2C3-14 8-9 13-9L15 0H11L9.6-5C5-6 2-9 0-13Z" fill="#c7cdd0" />
        <path d="M-5 0-4-6.4h2L-2.4 0ZM5 0 4-6.4H2L2.4 0Z" fill="#dfe3e4" />
      </g>
      <path className="leaf" d="M-20 1a4 4 0 0 1 6-3 3 3 0 0 1 3 3ZM11 1a4 4 0 0 1 6-3 3 3 0 0 1 3 3Z" fill="#3c8a4d" />
    </>
  ),
  sevenwalls: (
    <>
      <path className="leaf" d="M-29 2C-24-5-12-7 0-7S24-5 29 2C20 8-20 8-29 2Z" fill="#c39a62" />
      <g className="wall">
        {sevenWalls.map(([top, side], i) => {
          const [r, y] = [24 - i * 3.3, -2 - i * 4];
          return (
            <g key={top}>
              <path d={`M${-r} ${y}v4a${r} ${r * 0.27} 0 0 0 ${2 * r} 0v-4Z`} fill={side} />
              <path d={`M${-r} ${y}v2.6a${r} ${r * 0.27} 0 0 0 ${2 * r} 0v-2.6Z`} fill={top} />
              <ellipse cy={y} rx={r} ry={r * 0.27} fill={side} />
              <path d={`M${-r} ${y - 0.4}a${r} ${r * 0.27} 0 0 0 ${2 * r} 0`} stroke={top} strokeWidth="1.5" strokeDasharray="1.8 1.2" fill="none" />
            </g>
          );
        })}
        <path d="M-2.4-26.4v-5h4.8v5Z" fill="#fbf7ee" />
        <path d="M-3.4-31.4 0-34.4l3.4 3Z" fill="#b8862f" />
      </g>
    </>
  ),
  stonelion: (
    <>
      <g className="wall">
        <path d="M-17 2v-5h34v5Z" fill="#d9cdb4" />
        <path d="M8 2v-5h9v5Z" fill="#b8a98a" />
        <path d="M-14-3C-15-8-13-12-8-12.6L3-13C4-17.4 8-19 11.6-17.6 15-16.4 15.8-12.8 14-10.4L12.6-8.6C12.4-6 13-4.6 14.4-3H7.6L6-6.4C2-5.6-3-5.6-6-6.2L-7-3Z" fill="#c7a878" />
        <path d="M3-13C4-17.4 8-19 11.6-17.6 9-16.8 7.4-14.6 7.6-11.4 7.7-9 6.8-7.4 6-6.4 2-5.6-3-5.6-6-6.2-2-7.4 2-9 3-13Z" fill="#a3834f" />
        <path d="M-14-4.4C-18-5-18.4-9-15.6-9.6" stroke="#a3834f" strokeWidth="1.5" strokeLinecap="round" fill="none" />
        <path d="M11.4-14.2h1.2M13.4-11.6q-1.4.8-2.8.2" stroke="#4b3a1f" strokeWidth=".9" strokeLinecap="round" fill="none" />
      </g>
    </>
  ),
  inscription: (
    <>
      <g className="leaf">
        <path d="M-24 1-20-15-10-23 0-20 9-26 19-17 24 1Z" fill="#a4968a" />
        <path d="M9-26 19-17 24 1H13L15-12Z" fill="#7f7268" />
      </g>
      <g className="wall">
        <path d="M-17-15.6-5-17v11.6l-12 1.2ZM-3-15.4 9-16.6V-5l-12 1.2Z" fill="#ddd0bd" />
        {[0, 2, 4, 6, 8].map((down) => (
          <path key={down} d={`M-15.8 ${-13.6 + down}l9.6-1.1M-1.8 ${-13.4 + down}l9.6-1.1`} stroke="#5f4d3c" strokeWidth=".9" strokeDasharray="1.6 .7 .7 .8" />
        ))}
      </g>
      <path d="M17-15C18.6-11 17-6 19 1h-5C14-5 15.6-10 15-13.4Z" fill="#8fd6e6" />
      <path d="M9 2.4C12-.6 21-.6 25 2.4 21 5 13 5 9 2.4Z" fill="#2aa5c4" />
    </>
  ),
  avicenna: (
    <>
      <g className="wall">
        <path d="M-17 0v-6h34V0Z" fill="#dcd3c2" />
        <path d="M8 0v-6h9V0Z" fill="#b9ae99" />
        <path d="M-8-6h16v-2.4H-8Z" fill="#efe8da" />
        <path d="M-6.6-8.4-5.6-28M-3.4-8.4-2.8-28M0-8.4V-28M3.4-8.4 2.8-28M6.6-8.4 5.6-28" stroke="#cfc4ae" strokeWidth="1.7" />
        <path d="M4.2-8.4 3.4-28M7.2-8.4 6.2-28" stroke="#9c907a" strokeWidth=".7" />
        <path d="M-6.8-28H6.8v-2.4H-6.8Z" fill="#efe8da" />
        <path d="M-5.8-30.4 0-46 5.8-30.4Z" fill="#e3d9c6" />
        <path d="M0-46 5.8-30.4H1.4Z" fill="#b3a78f" />
      </g>
      <path className="win" fill="#35536b" d="M-14-4.6h3V0h-3zM-9-4.6h3V0h-3zM-2-4.6h4V0h-4zM10-4.6h3V0h-3z" />
    </>
  ),
  babataher: (
    <>
      <path className="leaf" d="M-22 2C-14-4 14-4 22 2 14 7-14 7-22 2Z" fill="#7fbb62" />
      <g className="wall">
        <path d="M-15 1v-3h30v3Z" fill="#d5dadb" />
        <path d="M-12-2-8-15-4-27H4L8-15 12-2H7.4L5-13H-5L-7.4-2Z" fill="#f4f4ef" />
        <path d="M4-27 8-15 12-2H7.4L4.4-14 1.6-27Z" fill="#c3cbce" />
        <path d="M-3.4-2-2.4-17h4.8L3.4-2Z" fill="#e6eaea" />
        <path d="M-5-27h10l-1.6-2.8h-6.8Z" fill="#c3cbce" />
        <path d="M-6-13-4.4-20H4.4L6-13Z" fill="#1f8f9c" />
        <path d="M-4.6-15.4H4.6M-4-18H4" stroke="#bfe9ea" strokeWidth=".7" strokeDasharray="1.2 .9" />
      </g>
      <path className="win" fill="#35536b" d="M-1.6-2v-5a1.6 1.6 0 0 1 3.2 0v5z" />
    </>
  ),
  alavian: (
    <>
      <g className="wall">
        <path d="M-12 1v-19h24V1Z" fill="#cf8f58" />
        <path d="M7 1v-19h5V1Z" fill="#a4683a" />
        <path d="M-12-18h24v-2.2h-24Z" fill="#e6b482" />
        <path d="M-6 1v-9C-6-12.4-2.6-13.4 0-15.6 2.6-13.4 6-12.4 6-8v9Z" fill="#a4683a" />
        <path d="M-4 1v-8.6C-4-10.6-1.6-11.4 0-13 1.6-11.4 4-10.6 4-7.6V1Z" fill="#4b2a1a" />
        <path d="m-9-14 .8 1.4 1.5-.2-.8 1.3.8 1.3-1.5-.2L-9-9l-.8-1.4-1.5.2.8-1.3-.8-1.3 1.5.2ZM9-14l.8 1.4 1.5-.2-.8 1.3.8 1.3-1.5-.2L9-9l-.8-1.4-1.5.2.8-1.3-.8-1.3 1.5.2Z" fill="#f3d2a8" />
        <path d="M-11-5.6h4M-11-3h4M7.4-5.6h3.8M7.4-3h3.8" stroke="#f3d2a8" strokeWidth=".7" strokeDasharray="1 .6" />
      </g>
    </>
  ),
  shrine: (
    <>
      <g className="wall">
        <path d="M-14 0v-8h28V0Z" fill="#c98a57" />
        <path d="M6 0v-8h8V0Z" fill="#a4683a" />
        <path d="M-8-8v-7H8v7Z" fill="#dba06c" />
        <path d="M3-8v-7h5v7Z" fill="#b57944" />
        <path d="M-7-15C-7.4-20-3.6-23 0-26 3.6-23 7.4-20 7-15Z" fill="#dba06c" />
        <path d="M0-26C3.6-23 7.4-20 7-15H2.4C3.4-19 2.4-23 0-26Z" fill="#b57944" />
        <path d="M-5.6-15v-5M-3-15v-7.6M3-15v-7.6" stroke="#a4683a" strokeWidth=".5" />
      </g>
      <path className="win" fill="#35536b" d="M-11.6 0v-4a1.7 1.7 0 0 1 3.4 0v4zM-1.8 0v-4.4a1.8 1.8 0 0 1 3.6 0V0zM-2-10.6h4v2.4h-4z" />
    </>
  ),
  plaza: (
    <>
      <ellipse className="leaf" cy="2" rx="25" ry="7" fill="#8cc46a" />
      <ellipse cy="2.6" rx="8" ry="2.4" fill="#2aa5c4" />
      <path d="M0 2.4C-3-2-3-3-1-3M0 2.4C3-2 3-3 1-3M0 2.4V-4" stroke="#d5f3f8" strokeWidth=".9" fill="none" />
      <g className="wall">
        <path d="M-22-3v-9h17v9ZM5-3v-9h17v9Z" fill="#e8cfa2" />
        <path d="M-9-3v-9h4v9ZM18-3v-9h4v9Z" fill="#c9a86f" />
        <path d="M-22-12h17v-1.4h-17ZM5-12h17v-1.4H5Z" fill="#b98d4f" />
        <path d="M-17.6-13.4c-.6-4 1.6-5.6 4.1-8 2.5 2.4 4.7 4 4.1 8ZM9.4-13.4c-.6-4 1.6-5.6 4.1-8 2.5 2.4 4.7 4 4.1 8Z" fill="#b9c6cf" />
        <path d="M-13.5-21.4c2.5 2.4 4.7 4 4.1 8h-2.8c.6-3 .2-5.6-1.3-8ZM13.5-21.4c2.5 2.4 4.7 4 4.1 8h-2.8c.6-3 .2-5.6-1.3-8Z" fill="#8496a3" />
        <path d="M-13.5-21.4v-3M13.5-21.4v-3" stroke="#b8862f" strokeWidth=".9" />
      </g>
      <path className="win" fill="#35536b" d="M-20-10h2.2v4H-20zM-16-10h2.2v4H-16zM-12-10h2.2v4H-12zM7-10h2.2v4H7zM11-10h2.2v4H11zM15-10h2.2v4H15z" />
    </>
  ),
};
