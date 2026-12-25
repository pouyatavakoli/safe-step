import { describe, expect, it } from "vitest";
import { createFormat, pickLocale } from ".";

describe("language choice", () => {
  it("uses the saved choice first", () => expect(pickLocale("fa", "en-GB")).toBe("fa"));
  it("then the browser's favourite that we have", () => {
    expect(pickLocale(undefined, "fr-FR, fa-IR;q=0.9, en;q=0.8")).toBe("fa");
    expect(pickLocale(undefined, "fa;q=0.2, en;q=0.8")).toBe("en");
  });
  it("then English", () => {
    expect(pickLocale("xx", null)).toBe("en");
    expect(pickLocale("toString", "de")).toBe("en");
  });
});

describe("formats", () => {
  it("writes English numbers and dates", () => {
    const format = createFormat("en");
    expect(format.number(1234)).toBe("1,234");
    expect(format.date("2026-12-24T10:00:00Z")).toBe("24/12/2026");
  });

  it("writes Persian digits and the Persian calendar", () => {
    const format = createFormat("fa");
    expect(format.score(4.25)).toMatch(/^۴٫[۲۳]$/);
    expect(format.date("2026-12-24T10:00:00Z")).toContain("۱۴۰۵");
  });

  it("writes the number of a thing without commas", () => expect(createFormat("fa").id(1542)).toBe("۱۵۴۲"));
  it("shows a dash for a missing score", () => expect(createFormat("en").score(null)).toBe("–"));
});
