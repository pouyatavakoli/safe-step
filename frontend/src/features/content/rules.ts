export const limits = { title: 200, reason: 100, details: 500, moderation: 300 };

export const isTitle = (title: string) => {
  const length = [...title.trim()].length;
  return length >= 1 && length <= limits.title;
};

/** Only web links, because a link can also hold a script. */
export function isPhotoUrl(url: string): boolean {
  try {
    return ["http:", "https:"].includes(new URL(url.trim()).protocol) && url.trim().length <= 500;
  } catch {
    return false;
  }
}
