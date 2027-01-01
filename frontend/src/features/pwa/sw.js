/* The service worker: it stands between the site and the network. /sw.js adds the version on top.
 *
 * What it saves on the device:
 * - "files": files that never change, because their name does.
 * - "pages": the page for lost connections, and the chosen language.
 * - "data": lists that belong to no city.
 * - "city-<slug>": the map of a city that somebody opened, with its scores, neighbourhoods and cats.
 * Pictures of reviews are never saved: some belong to one person, and a removed one must be gone everywhere.
 * Pages are saved without cookies. Answers are saved only from the public addresses below, and without the
 * visitor's own votes and name. So nothing about an account, an admin, a login or a payment is ever saved. */

const files = "files";
const pages = "pages";
const data = "data";
const cityCache = (slug) => `city-${slug}`;
/** Cities that somebody removed. An answer that was still on its way must not bring them back. */
const removed = new Set();
const stayAway = async (cacheName) => removed.has(cacheName) && (await caches.delete(cacheName));
const languages = ["en", "fa"];
const offlinePage = "/offline";
/** A slow network gets this long before a saved answer steps in. */
const patience = 4000;

const isFile = (url) => url.origin === self.location.origin && url.pathname.startsWith("/_next/static/");
const pageKey = (path, language) => `${path}?language=${language}`;
const needsKey = (key) => `/needs${key}`;
const sharedData = new Set(["/api/cities", "/api/aspects", "/api/cats/friends"]);
const cityData = /^\/api\/cities\/([a-z0-9-]+)\/(?:map|cats|neighborhoods\/[a-z0-9-]+(\/contents)?)$/;

/** Where an answer may be saved. Null for everything that is not public, or not worth it. */
function cacheOf(url) {
  if (url.origin !== self.location.origin) return null;
  if (sharedData.has(url.pathname)) return data;
  const [, slug, posts] = cityData.exec(url.pathname) ?? [];
  if (!slug) return null;
  // Of long lists only the start, and no searches or filters.
  if (posts && (url.searchParams.get("query") || url.searchParams.get("aspect") || url.searchParams.get("offset") !== "0")) return null;
  return cityCache(slug);
}

/** Saves files that are not there yet. One copy is always right. */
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

/** Saves a page as a guest sees it, with the list of files it needs. */
async function keepPage(cacheName, path, language, moreFiles = []) {
  const answer = await fetch(path, { credentials: "omit", cache: "no-store", headers: { "Accept-Language": language } });
  if (!answer.ok || answer.redirected) throw new Error(`Cannot save ${path}`);
  const html = await answer.clone().text();
  const needs = [...new Set([...(html.match(/\/_next\/static\/[^"'\\\s<>)]+/g) ?? []), ...moreFiles])];
  await keepFiles(needs);
  const cache = await caches.open(cacheName);
  const key = pageKey(path, language);
  await cache.put(needsKey(key), new Response(JSON.stringify(needs)));
  await cache.put(key, answer);
}

/** Saves an answer without what belongs to the visitor, and with the moment it arrived. */
async function keepAnswer(cacheName, url, answer) {
  // Other pages ask for cities too. Only one that somebody opened is worth the room.
  if (cacheName !== data && !(await caches.has(cacheName))) return;
  const body = JSON.parse(await answer.text(), (key, value) => {
    if (key === "my_vote") return 0;
    // Writers see their own name on a review that is unnamed for everybody else.
    return value?.anonymous === true && "author" in value ? { ...value, author: null } : value;
  });
  const headers = { "Content-Type": "application/json", "X-Saved-At": new Date().toISOString() };
  await (await caches.open(cacheName)).put(url.pathname + url.search, new Response(JSON.stringify(body), { headers }));
  await stayAway(cacheName);
}

/** Makes a city work without a connection. */
async function keepCity({ slug, language, files: used }) {
  if (!/^[a-z0-9-]+$/.test(slug) || !languages.includes(language)) throw new Error("No such city");
  const path = `/${slug}`;
  removed.delete(cityCache(slug));
  await keepPage(cityCache(slug), path, language, used.filter((file) => isFile(new URL(file, self.location.origin))));
  await Promise.all(
    [`/api/cities/${slug}/map`, `/api/cities/${slug}/cats`, ...sharedData].map(async (address) => {
      const url = new URL(address, self.location.origin);
      const answer = await fetch(url);
      if (answer.ok) await keepAnswer(cacheOf(url), url, answer);
    }),
  );
  await stayAway(cityCache(slug));
  await (await caches.open(pages)).put("/last-city", new Response(slug));
}

/** Raise this when the answers of the API change, so that a new version never reads what an older one saved. */
const shape = "2";

/** Removes answers that an older version of the site saved in another form. The cities stay, and fill again when somebody opens them. */
async function dropOldAnswers() {
  if ((await setting("/shape", "1")) === shape) return;
  for (const name of await caches.keys()) {
    if (name !== data && !name.startsWith("city-")) continue;
    const cache = await caches.open(name);
    for (const request of await cache.keys()) if (new URL(request.url).pathname.startsWith("/api/")) await cache.delete(request);
    // It is not complete any more.
    await cache.delete("/whole");
  }
  await (await caches.open(pages)).put("/shape", new Response(shape));
}

/** Removes files of older versions that no saved page needs. */
async function clean() {
  const needed = new Set();
  for (const name of await caches.keys()) {
    if (name !== pages && !name.startsWith("city-")) continue;
    const cache = await caches.open(name);
    for (const request of await cache.keys()) if (new URL(request.url).pathname.startsWith("/needs/")) for (const file of await (await cache.match(request)).json()) needed.add(file);
  }
  const cache = await caches.open(files);
  for (const request of await cache.keys()) if (!needed.has(new URL(request.url).pathname)) await cache.delete(request);
}

async function setting(name, otherwise) {
  const saved = await (await caches.open(pages)).match(name);
  return saved ? saved.text() : otherwise;
}

/** The saved map of a city, in the chosen language if there is one. */
async function savedCity(slug, language) {
  if (!slug || !(await caches.has(cityCache(slug)))) return undefined;
  const cache = await caches.open(cityCache(slug));
  for (const one of [language, ...languages]) {
    const page = await cache.match(pageKey(`/${slug}`, one));
    if (page) return page;
  }
}

async function openPage(event) {
  try {
    return (await event.preloadResponse) ?? (await fetch(event.request));
  } catch {
    const language = await setting("/language", languages[0]);
    const path = new URL(event.request.url).pathname;
    if (path === "/") {
      const last = await setting("/last-city", "");
      if (await savedCity(last, language)) return Response.redirect(`/${last}`);
    }
    return (await savedCity(path.slice(1), language)) ?? (await (await caches.open(pages)).match(pageKey(offlinePage, language))) ?? Response.error();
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

async function tellPages(message) {
  for (const client of await self.clients.matchAll()) client.postMessage(message);
}

/** The newest answer. A saved one steps in when there is no connection, or a very slow one. */
async function openAnswer(event, url, cacheName) {
  const address = url.pathname + url.search;
  const saved = (await caches.has(cacheName)) ? await (await caches.open(cacheName)).match(address) : undefined;
  let tooLate = false;
  const fresh = fetch(event.request).then((answer) => {
    // The page gets its answer first. Saving can wait.
    if (answer.ok) event.waitUntil(keepAnswer(cacheName, url, answer.clone()).then(() => tooLate && tellPages({ type: "fresh", path: url.pathname })));
    // A place that has been locked since should not stay on the device.
    else if (answer.status === 404 && saved) event.waitUntil(caches.open(cacheName).then((cache) => cache.delete(address)));
    return answer;
  });
  if (!saved) return fresh;
  const waiting = new Promise((done) => setTimeout(done, patience)).then(() => {
    tooLate = true;
    return saved;
  });
  event.waitUntil(fresh.catch(() => {}));
  return Promise.race([fresh.then((answer) => (answer.status >= 500 ? saved : answer)), waiting]).catch(() => saved);
}

self.addEventListener("install", (event) => {
  event.waitUntil(Promise.all(languages.map((one) => keepPage(pages, offlinePage, one))));
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    (async () => {
      await self.registration.navigationPreload?.enable();
      await dropOldAnswers();
      await clean();
      await self.clients.claim();
    })(),
  );
});

self.addEventListener("fetch", (event) => {
  const { request } = event;
  if (request.method !== "GET") return;
  if (request.mode === "navigate") return event.respondWith(openPage(event));
  const url = new URL(request.url);
  if (isFile(url)) return event.respondWith(openFile(request));
  const cacheName = cacheOf(url);
  if (cacheName) event.respondWith(openAnswer(event, url, cacheName));
});

const orders = {
  update: () => self.skipWaiting(),
  language: async (value) => {
    if (languages.includes(value)) await (await caches.open(pages)).put("/language", new Response(value));
  },
  city: keepCity,
  remove: async (slug) => {
    removed.add(cityCache(slug));
    await caches.delete(cityCache(slug));
  },
};

self.addEventListener("message", (event) => {
  const { type, value } = event.data ?? {};
  if (!Object.hasOwn(orders, type)) return;
  const [port] = event.ports;
  event.waitUntil(
    Promise.resolve(orders[type](value)).then(
      () => port?.postMessage({ ok: true }),
      () => port?.postMessage({ ok: false }),
    ),
  );
});
