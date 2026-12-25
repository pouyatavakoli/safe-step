/** The same limits as the API, checked early to save a request. The API has the final word. */
export const limits = { name: 60, passwordMin: 8, passwordMax: 72 };

export const isName = (name: string) => {
  const length = [...name.trim()].length;
  return length >= 1 && length <= limits.name;
};

export const isEmail = (email: string) => email.trim().length <= 254 && /^[^\s@]+@[^\s@]+$/.test(email.trim());

/** Limits are in bytes, because the API hashes bytes. A Persian letter takes two. */
export const isPassword = (password: string) => {
  const bytes = new TextEncoder().encode(password).length;
  return bytes >= limits.passwordMin && bytes <= limits.passwordMax;
};

/** Returns a path on this site, or the home page for anything that leads elsewhere. */
export function safeNext(next: string | null | undefined): string {
  if (!next?.startsWith("/")) return "/";
  const here = "http://here.invalid";
  try {
    const url = new URL(next, here);
    return url.origin === here && !url.pathname.startsWith("//") ? url.pathname + url.search + url.hash : "/";
  } catch {
    return "/";
  }
}
