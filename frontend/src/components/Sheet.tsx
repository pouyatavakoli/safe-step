"use client";

import { useLayoutEffect, useRef, useState, type KeyboardEvent, type PointerEvent, type ReactNode } from "react";
import { useMessages } from "@/lib/i18n/client";
import { shared } from "./messages";

/** The part of the view that the sheet covers when it opens. */
export const halfSheet = 0.56;
const fullSheet = 0.94;

/** Where a sheet comes to rest. `speed` is in heights per second, and up is positive. */
export function restingPlace(covers: number, speed: number): "closed" | "half" | "full" {
  const heading = covers + speed * 0.18;
  if (heading < halfSheet * 0.6) return "closed";
  return heading > (halfSheet + fullSheet) / 2 ? "full" : "half";
}

type Props = { label: string; header: ReactNode; /** Changes with the content, so that a new page starts at its top. */ page?: string; onClose: () => void; children: ReactNode };

/**
 * A panel beside the page on wide screens. On phones it is a sheet that people drag up, down and away.
 * A button does the same for those who cannot drag.
 */
export function Sheet({ label, header, page, onClose, children }: Props) {
  const t = useMessages(shared);
  const sheet = useRef<HTMLElement>(null);
  const [full, setFull] = useState(false);
  const drag = useRef<{ id: number; from: number; y: number; time: number; speed: number; moved: boolean } | null>(null);

  // The button that opened the sheet gets the focus back.
  useLayoutEffect(() => {
    const opener = document.activeElement;
    const element = sheet.current!;
    return () => {
      if (element.contains(document.activeElement) && opener instanceof Element && opener !== document.body && opener.isConnected) (opener as HTMLElement).focus({ preventScroll: true });
    };
  }, []);

  const viewHeight = () => sheet.current!.parentElement!.clientHeight || 1;

  const down = (event: PointerEvent) => {
    if (event.pointerType === "mouse" && event.button !== 0) return;
    drag.current = { id: event.pointerId, from: event.clientY, y: event.clientY, time: event.timeStamp, speed: 0, moved: false };
  };
  const move = (event: PointerEvent) => {
    const now = drag.current;
    const element = sheet.current!;
    if (!now || now.id !== event.pointerId || getComputedStyle(element).position !== "absolute") return;
    const offset = event.clientY - now.from;
    if (!now.moved && Math.abs(offset) < 6) return;
    if (!now.moved) (event.currentTarget as Element).setPointerCapture?.(event.pointerId);
    const passed = Math.max(1, event.timeStamp - now.time);
    drag.current = { ...now, y: event.clientY, time: event.timeStamp, speed: ((now.y - event.clientY) / viewHeight() / passed) * 1000, moved: true };
    // Up from the full height there is nothing more to show.
    const highest = ((full ? fullSheet : halfSheet) - fullSheet) * viewHeight();
    element.style.transition = "none";
    element.style.transform = `translateY(${Math.max(highest, offset)}px)`;
  };
  const up = (event: PointerEvent) => {
    const now = drag.current;
    if (!now || now.id !== event.pointerId) return;
    if (now.moved) {
      const element = sheet.current!;
      const place = restingPlace((full ? fullSheet : halfSheet) - (now.y - now.from) / viewHeight(), event.type === "pointercancel" ? 0 : now.speed);
      const before = element.getBoundingClientRect().top;
      if (place === "closed") return onClose();
      element.style.height = `${(place === "full" ? fullSheet : halfSheet) * 100}%`;
      element.style.transform = "";
      const jump = before - element.getBoundingClientRect().top;
      element.style.transform = `translateY(${jump}px)`;
      requestAnimationFrame(() => {
        element.style.transition = "";
        element.style.transform = "";
        element.style.height = "";
      });
      setFull(place === "full");
      // The click that follows a drag must not press the handle.
      setTimeout(() => (drag.current = null));
    } else drag.current = null;
  };

  return (
    <section
      ref={sheet}
      aria-label={label}
      onKeyDown={(event: KeyboardEvent) => event.key === "Escape" && !(event.target as Element).closest("dialog, [role=menu]") && onClose()}
      className={`sheet z-20 flex min-h-0 flex-col bg-paper md:w-[380px] md:shrink-0 md:border-e md:border-line lg:w-[420px] ${full ? "is-full" : ""}`}
    >
      <div onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up} className="shrink-0 max-md:touch-none max-md:select-none">
        <button
          type="button"
          aria-label={full ? t.showLess : t.showMore}
          onClick={() => !drag.current?.moved && setFull(!full)}
          className="grid h-7 w-full place-items-center after:h-1.5 after:w-11 after:rounded-full after:bg-field after:content-[''] md:hidden"
        />
        {header}
      </div>
      {/* Relative, so that words for screen readers stay inside. Otherwise they make the page taller, and scrolling to something would move the whole sheet. */}
      <div key={page} className="relative min-h-0 flex-1 overflow-auto overscroll-contain px-5 pb-8 pt-4">{children}</div>
    </section>
  );
}
