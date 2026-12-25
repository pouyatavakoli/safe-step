/** One letter in the form that searches use, or nothing for a mark. */
function plain(letter: string): string {
  if (/[\s\u200c-]/.test(letter)) return " ";
  if (/[\u064b-\u065f\u0640]/.test(letter)) return "";
  if (/[يى]/.test(letter)) return "ی";
  if (letter === "ك") return "ک";
  if (/[أإآ]/.test(letter)) return "ا";
  return letter.toLowerCase();
}

/** Makes names easy to search: no case, no marks, and one form of the letters that Arabic and Persian keyboards type differently. */
export const searchable = (text: string) => [...text].map(plain).join("").replace(/ +/g, " ").trim();

const words = (query: string) => searchable(query).split(" ").filter(Boolean);

/** Whether every word of the search is somewhere in these texts. */
export function matches(query: string, ...texts: (string | null | undefined)[]): boolean {
  const all = searchable(texts.filter(Boolean).join(" "));
  return words(query).every((word) => all.includes(word));
}

/** Cuts a name into parts, and says which parts the search found. */
export function markParts(text: string, query: string): { text: string; found: boolean }[] {
  const letters = [...text];
  const found = letters.map(() => false);
  // The same text without marks, and where each of its letters came from.
  const from: number[] = [];
  let simple = "";
  letters.forEach((letter, i) => {
    const next = plain(letter);
    if (next) from.push(i);
    simple += next;
  });
  for (const word of words(query)) {
    const start = ` ${simple}`.indexOf(` ${word}`);
    const at = start >= 0 ? start : simple.indexOf(word);
    if (at < 0) continue;
    for (let i = from[at]!; i <= from[at + word.length - 1]!; i++) found[i] = true;
  }
  const parts: { text: string; found: boolean }[] = [];
  letters.forEach((letter, i) => {
    const part = parts.at(-1);
    if (part && part.found === found[i]) part.text += letter;
    else parts.push({ text: letter, found: found[i]! });
  });
  return parts;
}
