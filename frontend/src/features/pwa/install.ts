"use client";

import { useSyncExternalStore } from "react";

/** What Chrome and Edge send when the site can be installed. */
type InstallEvent = Event & { prompt: () => Promise<{ outcome: "accepted" | "dismissed" }> };
type State = { /** How this browser installs: with its own window, by hand, or not at all. */ way: "prompt" | "steps" | null; closed: boolean; showsSteps: boolean };

const key = "install-closed";
const quietFor = 30 * 86_400_000;
const nothing: State = { way: null, closed: true, showsSteps: false };
let state = nothing;
let waiting: InstallEvent | null = null;
const listeners = new Set<() => void>();

function change(next: Partial<State>) {
  state = { ...state, ...next };
  listeners.forEach((listener) => listener());
}

const isApp = () => window.matchMedia("(display-mode: standalone)").matches || ("standalone" in navigator && navigator.standalone === true);
/** iPhones and iPads have no install window. New iPads call themselves a Mac, but have a touch screen. */
const isApple = () => /iPhone|iPad|iPod/.test(navigator.userAgent) || (/Mac/.test(navigator.userAgent) && navigator.maxTouchPoints > 1);

function closedLately() {
  try {
    return Date.now() - Number(localStorage.getItem(key)) < quietFor;
  } catch {
    return false;
  }
}

/** Starts to listen. Returns how to stop. */
export function watchInstall(onInstalled: () => void) {
  change({ way: isApple() && !isApp() ? "steps" : null, closed: closedLately() });
  const ready = (event: Event) => {
    // The browser's own banner would come at a moment we cannot choose.
    event.preventDefault();
    waiting = event as InstallEvent;
    change({ way: "prompt" });
  };
  const done = () => {
    waiting = null;
    change({ way: null });
    onInstalled();
  };
  window.addEventListener("beforeinstallprompt", ready);
  window.addEventListener("appinstalled", done);
  return () => {
    window.removeEventListener("beforeinstallprompt", ready);
    window.removeEventListener("appinstalled", done);
  };
}

export async function install() {
  if (state.way === "steps") return change({ showsSteps: true });
  const event = waiting;
  if (!event) return;
  // Browsers allow each of these events to be used once.
  waiting = null;
  change({ way: null });
  await event.prompt();
}

export const hideSteps = () => change({ showsSteps: false });

/** Hides the invitation for 30 days. The menu still has it. */
export function closeInvitation() {
  change({ closed: true });
  try {
    localStorage.setItem(key, String(Date.now()));
  } catch {
    // Without storage it comes back on the next visit.
  }
}

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => void listeners.delete(listener);
};
export const useInstall = () => useSyncExternalStore(subscribe, () => state, () => nothing);
