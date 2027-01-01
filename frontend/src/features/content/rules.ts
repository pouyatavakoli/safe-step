export const limits = { body: 10_000, reason: 100, details: 500, moderation: 300 };

/** Counts like the server: whole characters, without the spaces around the text. */
export const isTooLong = (body: string) => [...body.trim()].length > limits.body;
