"use client";

import { createContext, useCallback, useContext, useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { CloseButton } from "./CloseButton";

type Message = { text: ReactNode; action?: { label: string; run: () => void } };
const ToastContext = createContext<(message: Message | string) => void>(() => {});

export function ToastProvider({ children }: { children: ReactNode }) {
  const [message, setMessage] = useState<Message | null>(null);
  const show = useCallback((next: Message | string) => setMessage(typeof next === "string" ? { text: next } : next), []);

  // Above everything, also above a window that is open. Older browsers cannot do this, and show it on the page.
  const layer = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const element = layer.current;
    if (!message || !element?.showPopover) return;
    element.popover = "manual";
    element.showPopover();
    return () => element.hidePopover();
  }, [message]);

  useEffect(() => {
    if (!message) return;
    const timer = setTimeout(() => setMessage(null), message.action ? 8000 : 4000);
    return () => clearTimeout(timer);
  }, [message]);

  return (
    <ToastContext value={show}>
      {children}
      <div role="status">
        <div ref={layer} className="pointer-events-none fixed inset-x-4 bottom-[calc(var(--bar)+24px)] top-auto z-50 m-0 flex w-auto justify-center overflow-visible border-0 bg-transparent p-0">
          {message && (
            <div className="pointer-events-auto flex items-center gap-2 rounded-lg bg-ink py-1 pe-1 ps-4 text-white shadow-lg [body:has(dialog[open])_&]:pe-4">
              <span className="min-w-0 py-2 [overflow-wrap:anywhere]">{message.text}</span>
              {message.action && (
                <button
                  type="button"
                  className="min-h-11 px-2 font-bold text-sun underline"
                  onClick={() => {
                    message.action?.run();
                    setMessage(null);
                  }}
                >
                  {message.action.label}
                </button>
              )}
              {/* Behind an open window nothing can be pressed, so there the message only goes away by itself. */}
              <CloseButton onClick={() => setMessage(null)} className="hover:bg-white/15 [body:has(dialog[open])_&]:hidden" />
            </div>
          )}
        </div>
      </div>
    </ToastContext>
  );
}

/** Shows a short message at the bottom of the page. */
export const useToast = () => useContext(ToastContext);
