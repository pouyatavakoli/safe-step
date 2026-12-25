"use client";

import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";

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
          <div className="pointer-events-auto flex items-center gap-4 rounded-lg bg-ink px-4 py-3 text-white shadow-lg">
            <span>{message.text}</span>
            {message.action && (
              <button
                type="button"
                className="font-bold text-sun underline"
                onClick={() => {
                  message.action?.run();
                  setMessage(null);
                }}
              >
                {message.action.label}
              </button>
            )}
          </div>
        )}
      </div>
    </ToastContext>
  );
}

/** Shows a short message at the bottom of the page. */
export const useToast = () => useContext(ToastContext);
