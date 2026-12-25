"use client";

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent, type PointerEvent } from "react";
import { centreOn, fit, keepNear, maxZoom, minZoom, pan, zoomAt, type Camera, type Size } from "./camera";
import { speedMeter, wheelFactor, wheelMeaning, type WheelMeaning } from "./gestures";
import type { bounds, Point } from "./geometry";

/** The part of the board drawn outside each side of the view, so that a drag shows a finished picture. Small screens can afford more. */
const spareFor = (size: Size | null) => (size && size.width * size.height < 500_000 ? 0.5 : 0.25);
const narrow = 600;
/** The buttons at the bottom cover this much of the map. A low screen has no room to spare. */
const buttonsRoom = (size: Size) => (size.height > 520 ? 48 : 0);
const flight = { duration: 480, easing: "cubic-bezier(0.2, 0.8, 0.3, 1)" };

const wantsStillness = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;
/** A tap this soon after another, and this near to it, is a double tap. In milliseconds and pixels. */
const doubleTap = { time: 300, distance: 30 };

type Options = {
  interactive: boolean;
  /** Shown when no place is chosen. */
  home: ReturnType<typeof bounds>;
  /** The same for a narrow screen, where the whole would be too small to read. */
  narrowHome?: ReturnType<typeof bounds>;
  margin: Size;
  /** The whole board. The visitor cannot move away from it. */
  limits: ReturnType<typeof bounds>;
  /** The chosen place, and how close to go. */
  target: Point | null;
  targetZoom: number;
  /** The part of the view, from the bottom, that something else covers. From 0 to 1. */
  covered: number;
};

/** The CSS transform that makes a picture drawn for `drawn` look the way `live` does. */
export function shift(live: Camera, drawn: Camera): string {
  const zoom = live.zoom / drawn.zoom;
  return `translate3d(${live.x - drawn.x * zoom}px, ${live.y - drawn.y * zoom}px, 0) scale(${zoom})`;
}

/**
 * Moves the board. While fingers move, the graphics chip slides and stretches the picture that is already
 * drawn. React draws a sharp one when they stop. Drawing thousands of shapes for every frame is too slow for phones.
 */
export function useCamera({ interactive, home: wideHome, narrowHome = wideHome, limits, margin, target, targetZoom, covered }: Options) {
  const layer = useRef<HTMLDivElement>(null);
  const attach = useCallback((element: HTMLDivElement | null) => {
    layer.current = element;
  }, []);
  const [size, setSize] = useState<Size | null>(null);
  const [drawn, setDrawn] = useState<Camera | null>(null);
  const live = useRef<Camera | null>(null);
  const last = useRef<Camera | null>(null);
  const comeFrom = useRef<Camera | null>(null);
  const flying = useRef<Animation | null>(null);
  /** True after the visitor moved the board. It then stays where it is when the window changes. */
  const free = useRef(false);
  const spare = spareFor(size);
  const home = interactive && size && size.width < narrow ? narrowHome : wideHome;
  const fitHome = (view: Size) => fit(home, { width: view.width, height: view.height - (interactive ? buttonsRoom(view) : 0) }, view.width < narrow ? { ...margin, width: margin.width / 2 } : margin);
  const pad = interactive ? spare : 0;
  /** A large city on a small phone starts further away than the usual limit. */
  const least = size ? Math.min(minZoom, fitHome(size).zoom * 0.9) : minZoom;

  const paint = useCallback(() => {
    if (!layer.current || !live.current || !last.current) return;
    const before = layer.current.style.transform;
    const now = shift(live.current, last.current);
    layer.current.style.transform = now;
    // Set only when it changes, because the browser then looks at every shape again.
    const [still, wasStill] = [shift(last.current, last.current) === now, !layer.current.classList.contains("is-shifted")];
    if (before && still !== wasStill) layer.current.classList.toggle("is-shifted", !still);
  }, []);

  // Runs right after React drew the board for a new camera, before the browser shows it.
  useLayoutEffect(() => {
    last.current = drawn;
    flying.current?.cancel();
    flying.current = null;
    paint();
    const from = comeFrom.current;
    comeFrom.current = null;
    if (from && drawn) flying.current = layer.current!.animate([{ transform: shift(from, drawn) }, { transform: shift(drawn, drawn) }], flight);
  }, [drawn, paint]);

  /** The step-by-step movement that runs now, such as a glide after a flick. */
  const running = useRef(0);
  const stop = useCallback(() => {
    cancelAnimationFrame(running.current);
    running.current = 0;
  }, []);
  useEffect(() => stop, [stop]);

  /** Ends a flight where it is now, so that a finger can take over without a jump. */
  const land = useCallback(() => {
    if (!flying.current) return;
    const element = layer.current!;
    const now = getComputedStyle(element).transform;
    flying.current.cancel();
    flying.current = null;
    if (!last.current || !now.startsWith("matrix")) return;
    const { a: zoom, e: x, f: y } = new DOMMatrixReadOnly(now);
    live.current = { zoom: last.current.zoom * zoom, x: x + last.current.x * zoom, y: y + last.current.y * zoom };
  }, []);

  const jump = useCallback((next: Camera) => {
    live.current = next;
    setDrawn(next);
  }, []);

  const fly = useCallback(
    (next: Camera) => {
      stop();
      land();
      const from = live.current;
      const element = layer.current;
      const still = !element?.animate || wantsStillness();
      if (!from || !last.current || still) return jump(next);
      if (next.zoom < from.zoom) {
        // Going back: the new picture covers more, so draw it first and then shrink into it.
        comeFrom.current = from;
        return jump(next);
      }
      // Going closer: stretch the old picture, then draw a sharp one.
      const flightNow = element.animate([{ transform: shift(from, last.current) }, { transform: shift(next, last.current) }], { ...flight, fill: "forwards" });
      flying.current = flightNow;
      live.current = next;
      flightNow.onfinish = () => setDrawn(next);
    },
    [jump, land, stop],
  );

  useEffect(() => {
    const box = layer.current!.parentElement!;
    const observer = new ResizeObserver(([entry]) => entry && setSize({ width: entry.contentRect.width, height: entry.contentRect.height }));
    observer.observe(box);
    return () => observer.disconnect();
  }, []);

  const goal = useMemo((): Camera | null => {
    if (!size?.width || !size.height) return null;
    return target ? centreOn(target, targetZoom, { width: size.width, height: size.height * (1 - covered) }) : fitHome(size);
    // The parts are listed one by one, because the objects are new on every render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [size, target?.[0], target?.[1], targetZoom, covered, home.left, home.right, home.top, home.bottom, margin.width, margin.height]);

  const sizeBefore = useRef(size);
  useEffect(() => {
    if (!goal) return;
    const resized = sizeBefore.current !== size;
    sizeBefore.current = size;
    if (resized && live.current && free.current) return;
    free.current = false;
    if (resized) jump(goal);
    else fly(goal);
  }, [goal, size, jump, fly]);

  /** Moves at once, without drawing. `settle` draws. */
  const move = useCallback(
    (change: (camera: Camera) => Camera) => {
      if (!live.current || !last.current) return;
      land();
      free.current = true;
      live.current = size ? keepNear(change(live.current), limits, size) : change(live.current);
      paint();
      const [now, before] = [live.current, last.current];
      const zoom = now.zoom / before.zoom;
      const far = size && (Math.abs(now.x - before.x * zoom) > size.width * spare || Math.abs(now.y - before.y * zoom) > size.height * spare);
      if (zoom < 0.5 || (far && Math.abs(zoom - 1) < 0.01)) setDrawn(now);
    },
    [paint, size, spare, limits, land],
  );
  const settle = useCallback(() => live.current && setDrawn(live.current), []);

  /** Runs `step` for every frame until it returns false, then draws. */
  const run = useCallback(
    (step: (passed: number) => boolean) => {
      stop();
      let before = performance.now();
      const frame = (now: number) => {
        const passed = Math.min(40, Math.max(1, now - before));
        before = now;
        if (step(passed)) running.current = requestAnimationFrame(frame);
        else {
          running.current = 0;
          settle();
        }
      };
      running.current = requestAnimationFrame(frame);
    },
    [settle, stop],
  );

  /** Zooms softly around a point. A second call during the first one goes on from there. */
  const goalZoom = useRef(0);
  const glide = useCallback(
    (factor: number, point: Point) => {
      if (!live.current) return;
      const start = running.current && goalZoom.current ? goalZoom.current : live.current.zoom;
      const goal = Math.max(least, Math.min(maxZoom, start * factor));
      if (wantsStillness()) {
        move((camera) => zoomAt(camera, goal / camera.zoom, point, least));
        return settle();
      }
      goalZoom.current = goal;
      run((passed) => {
        const left = Math.log(goal / live.current!.zoom);
        const done = Math.abs(left) < 0.004;
        move((camera) => zoomAt(camera, done ? goal / camera.zoom : Math.exp(left * (1 - Math.exp(-passed / 75))), point, least));
        if (done) goalZoom.current = 0;
        return !done;
      });
    },
    [least, move, run, settle],
  );

  const pointers = useRef(new Map<number, Point>());

  // The wheel listener must be able to stop the page from scrolling, which React's own listener cannot.
  useEffect(() => {
    if (!interactive) return;
    const element = layer.current!;
    const at = (event: { clientX: number; clientY: number }): Point => {
      const box = element.parentElement!.getBoundingClientRect();
      return [event.clientX - box.left, event.clientY - box.top];
    };
    let still: ReturnType<typeof setTimeout>;
    // One swipe keeps one meaning, although some of its events may look like another one.
    let meaning: { is: WheelMeaning; until: number } | null = null;
    const rest = () => {
      clearTimeout(still);
      still = setTimeout(settle, 140);
    };
    const wheel = (event: WheelEvent) => {
      event.preventDefault();
      const is = meaning && event.timeStamp < meaning.until && !event.ctrlKey ? meaning.is : wheelMeaning(event);
      meaning = { is, until: event.timeStamp + 180 };
      if (is === "step") return glide(wheelFactor(event), at(event));
      stop();
      rest();
      move((camera) => (is === "pinch" ? zoomAt(camera, wheelFactor(event), at(event), least) : pan(camera, -event.deltaX, -event.deltaY)));
    };
    // Safari on a Mac reports a trackpad pinch in its own way. On an iPhone the pointers already do the work.
    let scale = 1;
    const gesture = (event: Event) => {
      event.preventDefault();
      const now = event as Event & { scale: number; clientX: number; clientY: number };
      if (event.type === "gesturestart") scale = 1;
      if (pointers.current.size || !now.scale) return;
      const factor = now.scale / scale;
      scale = now.scale;
      stop();
      rest();
      move((camera) => zoomAt(camera, factor, at(now), least));
    };
    const gestures = ["gesturestart", "gesturechange", "gestureend"];
    element.addEventListener("wheel", wheel, { passive: false });
    gestures.forEach((name) => element.addEventListener(name, gesture, { passive: false }));
    return () => {
      clearTimeout(still);
      element.removeEventListener("wheel", wheel);
      gestures.forEach((name) => element.removeEventListener(name, gesture));
    };
  }, [interactive, move, settle, glide, stop, least]);

  /* Dragging with one pointer, pinching with two. */
  const travelled = useRef(0);
  const [meter] = useState(speedMeter);
  const lastTap = useRef({ at: 0, x: 0, y: 0 });
  const pointerDown = (event: PointerEvent) => {
    if (pointers.current.size === 0) travelled.current = 0;
    // A finger stops a map that still glides.
    if (running.current) {
      stop();
      settle();
    }
    meter.reset();
    pointers.current.set(event.pointerId, [event.clientX, event.clientY]);
  };
  const pointerMove = (event: PointerEvent) => {
    const before = pointers.current.get(event.pointerId);
    if (!before) return;
    const now: Point = [event.clientX, event.clientY];
    const [dx, dy] = [now[0] - before[0], now[1] - before[1]];
    travelled.current += Math.hypot(dx, dy);
    if (travelled.current < 5) return;
    layer.current?.setPointerCapture?.(event.pointerId);
    layer.current?.classList.add("is-moving");
    const other = [...pointers.current].find(([id]) => id !== event.pointerId)?.[1];
    pointers.current.set(event.pointerId, now);
    const box = layer.current!.parentElement!.getBoundingClientRect();
    if (!other) meter.add(dx, dy, event.timeStamp);
    move((current) => {
      if (!other) return pan(current, dx, dy);
      const factor = Math.hypot(now[0] - other[0], now[1] - other[1]) / Math.max(1, Math.hypot(before[0] - other[0], before[1] - other[1]));
      const middle: Point = [(now[0] + other[0]) / 2 - box.left, (now[1] + other[1]) / 2 - box.top];
      return pan(zoomAt(current, factor, middle, least), dx / 2, dy / 2);
    });
  };
  const pointerUp = (event: PointerEvent) => {
    if (!pointers.current.delete(event.pointerId)) return;
    if (pointers.current.size) return meter.reset();
    layer.current?.classList.remove("is-moving");
    if (travelled.current < 5) return event.type === "pointerup" ? tap(event) : undefined;
    let [x, y] = event.type === "pointerup" ? meter.speed(event.timeStamp) : [0, 0];
    if (Math.hypot(x, y) < 0.35 || wantsStillness()) return settle();
    // The map slides on after a flick and slows down.
    run((passed) => {
      move((camera) => pan(camera, x * passed, y * passed));
      const slower = Math.exp(-passed / 230);
      [x, y] = [x * slower, y * slower];
      return Math.hypot(x, y) > 0.03;
    });
  };
  /** A double tap goes closer. On an open place the first tap already did. */
  const tap = (event: PointerEvent) => {
    const { at, x, y } = lastTap.current;
    const second = event.timeStamp - at < doubleTap.time && Math.hypot(event.clientX - x, event.clientY - y) < doubleTap.distance;
    lastTap.current = { at: second ? 0 : event.timeStamp, x: event.clientX, y: event.clientY };
    if (!second || (event.target as Element).closest?.(".tile.is-open, button, [role=button]")) return;
    const box = layer.current!.parentElement!.getBoundingClientRect();
    glide(2, [event.clientX - box.left, event.clientY - box.top]);
  };
  const zoomBy = (factor: number) => {
    if (size) glide(factor, [size.width / 2, (size.height * (1 - covered)) / 2]);
  };
  const goHome = () => {
    if (!size) return;
    fly(fitHome(size));
    free.current = false;
  };
  const keyDown = (event: KeyboardEvent) => {
    if (event.ctrlKey || event.metaKey || event.altKey) return;
    const act = { "+": () => zoomBy(1.5), "=": () => zoomBy(1.5), "-": () => zoomBy(1 / 1.5), "0": goHome }[event.key];
    if (!act) return;
    event.preventDefault();
    act();
  };

  return {
    /** A ref for the drawing that moves. Its parent is the view. */
    attach,
    size,
    /** Where the board was last drawn. */
    drawn,
    pad,
    handlers: interactive ? { onPointerDown: pointerDown, onPointerMove: pointerMove, onPointerUp: pointerUp, onPointerCancel: pointerUp, onKeyDown: keyDown } : {},
    /** True when the last touch moved the board, so it was not a tap. */
    wasDragged: () => travelled.current >= 5,
    zoomBy,
    goHome,
    closest: drawn !== null && drawn.zoom >= maxZoom * 0.99,
    furthest: drawn !== null && drawn.zoom <= least * 1.01,
    /** Brings a point into view, for the keyboard. */
    reveal: ([x, y]: Point) => {
      if (!live.current || !size) return;
      const { zoom, x: left, y: top } = live.current;
      const [atX, atY] = [left + x * zoom, top + y * zoom];
      if (atX < 40 || atY < 40 || atX > size.width - 40 || atY > size.height - 80) {
        free.current = true;
        jump(centreOn([x, y], zoom, size));
      }
    },
  };
}
