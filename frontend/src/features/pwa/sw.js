/* The service worker: it stands between the site and the network.
 * It saves files that never change and the page for lost connections. Answers of the API pass by untouched,
 * so nothing about an account, an admin, a login or a payment is ever saved. /sw.js adds the version on top. */

const files = "files";
const pages = "pages";
const languages = ["en", "fa"];
const offlinePage = "/offline";

const isFile = (url) => url.origin === self.location.origin && url.pathname.startsWith("/_next/static/");
const pageKey = (path, language) => `${path}?language=${language}`;
const needsKey = (path) => `/needs${path}`;

/** Saves files that are not there yet. Their names change with their content, so one copy is always right. */
async function keepFiles(paths) {
  const cache = await caches.open(files);
  await Promise.all(
    paths.map(async (path) => {
      if (await cache.match(path)) return;
      const answer = await fetch(path);
      if (answer.ok) await cache.put(path, answer);
    }),
  );
}

/** Saves a page as a guest sees it, without cookies, so no account can end up in the copy. */
async function keepPage(path, language, extraFiles = []) {
  const answer = await fetch(path, { credentials: "omit", cache: "no-store", headers: { "Accept-Language": language } });
  if (!answer.ok || answer.redirected) throw new Error(`Cannot save ${path}`);
  const html = await answer.clone().text();
  const needs = [...new Set([...(html.match(/\/_next\/static\/[^"'\\\s<>)]+/g) ?? []), ...extraFiles])];
  await keepFiles(needs);
  const cache = await caches.open(pages);
  await cache.put(needsKey(pageKey(path, language)), new Response(JSON.stringify(needs)));
  await cache.put(pageKey(path, language), answer);
}

/** Removes files of older versions that no saved page needs. */
async function clean() {
  const saved = await caches.open(pages);
  const lists = (await saved.keys()).filter((request) => new URL(request.url).pathname.startsWith("/needs/"));
  const needed = new Set((await Promise.all(lists.map(async (request) => (await saved.match(request)).json()))).flat());
  const cache = await caches.open(files);
  for (const request of await cache.keys()) if (!needed.has(new URL(request.url).pathname)) await cache.delete(request);
}

async function language() {
  const saved = await (await caches.open(pages)).match("/language");
  return saved ? saved.text() : languages[0];
}

async function openPage(event) {
  try {
    return (await event.preloadResponse) ?? (await fetch(event.request));
  } catch {
    const cache = await caches.open(pages);
    return (await cache.match(pageKey(offlinePage, await language()))) ?? Response.error();
  }
}

async function openFile(request) {
  const cache = await caches.open(files);
  const saved = await cache.match(request);
  if (saved) return saved;
  const answer = await fetch(request);
  if (answer.ok) await cache.put(request, answer.clone());
  return answer;
}

self.addEventListener("install", (event) => {
  event.waitUntil(Promise.all(languages.map((one) => keepPage(offlinePage, one))));
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    (async () => {
      await self.registration.navigationPreload?.enable();
      await clean();
      await self.clients.claim();
    })(),
  );
});

self.addEventListener("fetch", (event) => {
  const { request } = event;
  if (request.method !== "GET") return;
  if (request.mode === "navigate") event.respondWith(openPage(event));
  else if (isFile(new URL(request.url))) event.respondWith(openFile(request));
});

self.addEventListener("message", (event) => {
  const { type, value } = event.data ?? {};
  if (type === "update") self.skipWaiting();
  if (type === "language" && languages.includes(value)) event.waitUntil(caches.open(pages).then((cache) => cache.put("/language", new Response(value))));
  if (type === "files" && Array.isArray(value)) event.waitUntil(keepFiles(value.filter((path) => isFile(new URL(path, self.location.origin)))));
});
