/** The cat who sleeps on the map. `awake` opens its eyes. */
export function CatDrawing({ awake }: { awake?: boolean }) {
  return (
    <>
      <ellipse cy="1.4" rx="13" ry="3" fill="#0003" />
      <path d="M-6 1C-9-9 0-13 6-11c7 2 9 12 2 12Z" fill="#e58b35" />
      <path d="M2-11.6 1-7M6-11 4.6-6.4M9.6-8 7.6-4.6" stroke="#b9611b" strokeWidth="1.6" strokeLinecap="round" />
      <path d="M10-1C6 3-1 3-4 0" stroke="#c8731f" strokeWidth="3.4" fill="none" strokeLinecap="round" />
      <path d="M-14.4-11.4-11.6-9h4.2l2.8-2.4.6 6.2C-4-1.6-6.6 0-9.5 0S-15-1.6-15-5.2Z" fill="#f4a24f" />
      <path d="M-13.6-9.6-12-8.2-14-6.8zM-5.4-9.6-7-8.2-5-6.8z" fill="#b9611b" />
      <path d="M-10.2-3h1.4l-.7.9z" fill="#5a2d0c" />
      {awake ? (
        <g fill="#17324d">
          <circle cx="-11.8" cy="-4.8" r="1.3" />
          <circle cx="-7.2" cy="-4.8" r="1.3" />
        </g>
      ) : (
        <path d="M-13-4.6q1.2 1.1 2.4 0M-8.4-4.6q1.2 1.1 2.4 0" stroke="#5a2d0c" strokeWidth=".9" fill="none" strokeLinecap="round" />
      )}
    </>
  );
}
