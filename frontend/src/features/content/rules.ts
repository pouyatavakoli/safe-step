export const limits = { title: 200, body: 10_000, reason: 100, details: 500, moderation: 300 };

export const isTitle = (title: string) => {
  const length = [...title.trim()].length;
  return length >= 1 && length <= limits.title;
};

/** Counts like the server: whole characters, without the spaces around the text. */
export const isTooLong = (body: string) => [...body.trim()].length > limits.body;

/** Only web links, because a link can also hold a script. */
export function isPhotoUrl(url: string): boolean {
  try {
    return ["http:", "https:"].includes(new URL(url.trim()).protocol) && url.trim().length <= 500;
  } catch {
    return false;
  }
}
