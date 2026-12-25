/** What the fingers mean when the browser only reports a wheel. */
export type WheelMeaning = "pinch" | "step" | "slide";

type WheelLike = Pick<WheelEvent, "ctrlKey" | "deltaMode" | "deltaX" | "deltaY"> & { wheelDeltaY?: number };

/**
 * Browsers report a pinch on a trackpad as a wheel with ctrlKey. The steps of a mouse wheel are large
 * and even. Everything else is two fingers sliding on a trackpad.
 */
export function wheelMeaning(event: WheelLike): WheelMeaning {
  const even = event.deltaX === 0 && Math.abs(event.deltaY) >= 50 && (event.wheelDeltaY ?? 120) % 120 === 0;
  if (event.deltaMode !== 0 || even) return "step";
  return event.ctrlKey ? "pinch" : "slide";
}

/** How much one wheel event zooms. For a pinch, browsers send 100 times the logarithm of what the fingers did. */
export function wheelFactor(event: WheelLike): number {
  if (wheelMeaning(event) === "pinch") return Math.exp(-event.deltaY / 100);
  return event.deltaY < 0 ? 1.35 : 1 / 1.35;
}

/** Remembers the last moves of a drag, to know how fast the finger left the screen. */
export function speedMeter() {
  let moves: { dx: number; dy: number; at: number }[] = [];
  return {
    reset: () => {
      moves = [];
    },
    /** Counts moves and not only time, because a slow phone reports few of them. */
    add: (dx: number, dy: number, at: number) => {
      moves = [...moves.slice(-4), { dx, dy, at }];
    },
    /** In pixels per millisecond. A finger that rested before it left has no speed. */
    speed: (now: number): [number, number] => {
      const [first, ...rest] = moves;
      const last = rest.at(-1);
      if (!first || !last) return [0, 0];
      const pace = (last.at - first.at) / rest.length;
      if (now - last.at > Math.max(60, pace * 2)) return [0, 0];
      const time = Math.max(8, last.at - first.at);
      return [rest.reduce((sum, move) => sum + move.dx, 0) / time, rest.reduce((sum, move) => sum + move.dy, 0) / time];
    },
  };
}
