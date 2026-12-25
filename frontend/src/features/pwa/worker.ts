"use client";

const hourly = 3_600_000;
export const canSave = () => process.env.NODE_ENV === "production" && "serviceWorker" in navigator && "caches" in window;

/** Sends something to the service worker once it runs. Resolves when it is done, with false when it could not. */
export async function tellWorker(type: "language" | "city" | "remove", value: unknown): Promise<boolean> {
  if (!canSave()) return false;
  const { active } = await navigator.serviceWorker.ready;
  return new Promise((done) => {
    const { port1, port2 } = new MessageChannel();
    port1.onmessage = ({ data }) => done(data?.ok === true);
    active?.postMessage({ type, value }, [port2]);
  });
}

/** The files that this page has loaded, so that a saved page finds them too. */
export const loadedFiles = () => performance.getEntriesByType("resource").flatMap(({ name }) => (new URL(name).pathname.startsWith("/_next/static/") ? [new URL(name).pathname] : []));

/** Starts the service worker. `onUpdate` gets a function that switches to a new version, as soon as there is one. */
export function startWorker(onUpdate: (use: () => void) => void): () => void {
  if (!("serviceWorker" in navigator)) return () => {};
  const { serviceWorker } = navigator;
  if (!canSave()) {
    // A worker from an earlier production run at this address would answer with old files during development.
    void serviceWorker.getRegistrations().then((all) => all.forEach((one) => void one.unregister()));
    return () => {};
  }

  let stopped = false;
  let registration: ServiceWorkerRegistration | undefined;
  let asked = false;
  const offer = (worker: ServiceWorker) => {
    if (stopped) return;
    onUpdate(() => {
      asked = true;
      worker.postMessage({ type: "update" });
    });
  };
  // Only the tab where somebody pressed the button changes under their hands.
  const changed = () => asked && window.location.reload();
  serviceWorker.addEventListener("controllerchange", changed);

  void serviceWorker
    .register("/sw.js", { updateViaCache: "none" })
    .then((found) => {
      registration = found;
      if (found.waiting && serviceWorker.controller) offer(found.waiting);
      found.addEventListener("updatefound", () => {
        const next = found.installing;
        // The very first worker is not an update.
        next?.addEventListener("statechange", () => next.state === "installed" && serviceWorker.controller && offer(next));
      });
    })
    // Some browsers refuse in private windows. The site works without it.
    .catch(() => {});

  // People keep a map open for days, so look for a new version when they come back.
  let checked = Date.now();
  const look = () => {
    if (document.visibilityState !== "visible" || Date.now() - checked < hourly) return;
    checked = Date.now();
    void registration?.update().catch(() => {});
  };
  document.addEventListener("visibilitychange", look);
  return () => {
    stopped = true;
    serviceWorker.removeEventListener("controllerchange", changed);
    document.removeEventListener("visibilitychange", look);
  };
}
