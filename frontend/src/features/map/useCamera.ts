"use client";

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type PointerEvent } from "react";
import { centreOn, fit, keepNear, pan, zoomAt, type Camera, type Size } from "./camera";
import type { bounds, Point } from "./geometry";

/** The part of the board drawn outside each side of the view, so that a drag shows a finished picture. Small screens can afford more. */
const spareFor = (size: Size | null) => (size && size.width * size.height < 500_000 ? 0.5 : 0.25);
const flight = { duration: 480, easing: "cubic-bezier(0.2, 0.8, 0.3, 1)" };

type Options = {
  interactive: boolean;
  /** Shown when no place is chosen. */
  home: ReturnType<typeof bounds>;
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
export function useCamera({ interactive, home, limits, margin, target, targetZoom, covered }: Options) {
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
  const pad = interactive ? spare : 0;

  const paint = useCallback(() => {
    if (layer.current && live.current && last.current) layer.current.style.transform = shift(live.current, last.current);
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

  const jump = useCallback((next: Camera) => {
    live.current = next;
    setDrawn(next);
  }, []);

  const fly = useCallback(
    (next: Camera) => {
      const from = live.current;
      const element = layer.current;
      const still = !element?.animate || window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      if (!from || !last.current || still) return jump(next);
      if (next.zoom < from.zoom) {
        // Going back: the new picture covers more, so draw it first and then shrink into it.
        comeFrom.current = from;
        return jump(next);
      }
      // Going closer: stretch the old picture, then draw a sharp one.
      flying.current?.cancel();
      const flightNow = element.animate([{ transform: shift(from, last.current) }, { transform: shift(next, last.current) }], { ...flight, fill: "forwards" });
      flying.current = flightNow;
      live.current = next;
      flightNow.onfinish = () => setDrawn(next);
    },
    [jump],
  );

  useEffect(() => {
    const box = layer.current!.parentElement!;
    const observer = new ResizeObserver(([entry]) => entry && setSize({ width: entry.contentRect.width, height: entry.contentRect.height }));
    observer.observe(box);
    return () => observer.disconnect();
  }, []);

  const goal = useMemo((): Camera | null => {
    if (!size?.width || !size.height) return null;
    return target ? centreOn(target, targetZoom, { width: size.width, height: size.height * (1 - covered) }) : fit(home, size, margin);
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
      if (flying.current) {
        flying.current.cancel();
        flying.current = null;
      }
      free.current = true;
      live.current = size ? keepNear(change(live.current), limits, size) : change(live.current);
      paint();
      const [now, before] = [live.current, last.current];
      const zoom = now.zoom / before.zoom;
      const far = size && (Math.abs(now.x - before.x * zoom) > size.width * spare || Math.abs(now.y - before.y * zoom) > size.height * spare);
      if (zoom < 0.5 || (far && Math.abs(zoom - 1) < 0.01)) setDrawn(now);
    },
    [paint, size, spare, limits],
  );
  const settle = useCallback(() => live.current && setDrawn(live.current), []);

  // The wheel listener must be able to stop the page from scrolling, which React's own listener cannot.
  useEffect(() => {
    if (!interactive) return;
    const element = layer.current!;
    let still: ReturnType<typeof setTimeout>;
    const wheel = (event: WheelEvent) => {
      event.preventDefault();
      const box = element.parentElement!.getBoundingClientRect();
      clearTimeout(still);
      still = setTimeout(settle, 140);
      move((current) => zoomAt(current, Math.exp(-event.deltaY * 0.0014), [event.clientX - box.left, event.clientY - box.top]));
    };
    element.addEventListener("wheel", wheel, { passive: false });
    return () => {
      clearTimeout(still);
      element.removeEventListener("wheel", wheel);
    };
  }, [interactive, move, settle]);

  /* Dragging with one pointer, pinching with two. */
  const pointers = useRef(new Map<number, Point>());
  const travelled = useRef(0);
  const pointerDown = (event: PointerEvent) => {
    if (pointers.current.size === 0) travelled.current = 0;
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
    move((current) => {
      if (!other) return pan(current, dx, dy);
      const factor = Math.hypot(now[0] - other[0], now[1] - other[1]) / Math.max(1, Math.hypot(before[0] - other[0], before[1] - other[1]));
      const middle: Point = [(now[0] + other[0]) / 2 - box.left, (now[1] + other[1]) / 2 - box.top];
      return pan(zoomAt(current, factor, middle), dx / 2, dy / 2);
    });
  };
  const pointerUp = (event: PointerEvent) => {
    if (!pointers.current.delete(event.pointerId) || pointers.current.size) return;
    layer.current?.classList.remove("is-moving");
    if (travelled.current >= 5) settle();
  };

  return {
    /** A ref for the drawing that moves. Its parent is the view. */
    attach,
    size,
    /** Where the board was last drawn. */
    drawn,
    pad,
    handlers: interactive ? { onPointerDown: pointerDown, onPointerMove: pointerMove, onPointerUp: pointerUp, onPointerCancel: pointerUp } : {},
    /** True when the last touch moved the board, so it was not a tap. */
    wasDragged: () => travelled.current >= 5,
    zoomBy: (factor: number) => {
      if (!size || !live.current) return;
      free.current = true;
      fly(zoomAt(live.current, factor, [size.width / 2, (size.height * (1 - covered)) / 2]));
    },
    goHome: () => {
      free.current = false;
      if (size) fly(fit(home, size, margin));
    },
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
