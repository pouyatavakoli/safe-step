"use client";

import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { CloseButton } from "./CloseButton";

type Message = { text: ReactNode; action?: { label: string; run: () => void } };
const ToastContext = createContext<(message: Message | string) => void>(() => {});

export function ToastProvider({ children }: { children: ReactNode }) {
  const [message, setMessage] = useState<Message | null>(null);
  const show = useCallback((next: Message | string) => setMessage(typeof next === "string" ? { text: next } : next), []);

  useEffect(() => {
    if (!message) return;
    const timer = setTimeout(() => setMessage(null), message.action ? 8000 : 4000);
    return () => clearTimeout(timer);
  }, [message]);

  return (
    <ToastContext value={show}>
      {children}
      <div role="status" className="pointer-events-none fixed inset-x-4 bottom-[calc(var(--bar)+24px)] z-50 flex justify-center">
        {message && (
          <div className="pointer-events-auto flex items-center gap-2 rounded-lg bg-ink py-1 pe-1 ps-4 text-white shadow-lg">
            <span className="py-2">{message.text}</span>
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
            <CloseButton onClick={() => setMessage(null)} className="hover:bg-white/15" />
          </div>
        )}
      </div>
    </ToastContext>
  );
}

/** Shows a short message at the bottom of the page. */
export const useToast = () => useContext(ToastContext);
