import { describe, expect, it } from "vitest";
import { markParts, matches, searchable } from "./text";

const marked = (text: string, query: string) => markParts(text, query).map(({ text, found }) => (found ? `[${text}]` : text)).join("");

describe("search in names", () => {
  it("treats the letters of Arabic and Persian keyboards alike", () => {
    expect(searchable("  كيان‌شهر ")).toBe(searchable("کیان شهر"));
  });

  it("wants every word, in any order", () => {
    expect(matches("bazaar anar", "Anar", "Bazaar", null)).toBe(true);
    expect(matches("bazaar milo", "Anar", "Bazaar")).toBe(false);
    expect(matches("", "Anar")).toBe(true);
  });

  it("marks what it found, at the start of a word when it can", () => {
    expect(marked("Tajrish", "TAJ")).toBe("[Taj]rish");
    expect(marked("Bagh-e Shah", "sh")).toBe("Bagh-e [Sh]ah");
    expect(marked("Bagh-e Shah", "shah bagh")).toBe("[Bagh]-e [Shah]");
    expect(marked("کیان‌شهر", "كيان")).toBe("[کیان]‌شهر");
    expect(marked("قُلهک", "قله")).toBe("[قُله]ک");
    expect(marked("Tajrish", "zzz")).toBe("Tajrish");
  });
});
