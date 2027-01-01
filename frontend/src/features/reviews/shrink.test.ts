import { afterEach, describe, expect, it, vi } from "vitest";
import { fitSize, shrinkPicture } from "./shrink";

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("the size of a picture", () => {
  it.each([
    [4000, 3000, 1600, 1200],
    [3000, 4000, 1200, 1600],
    [800, 600, 800, 600],
    [20_000, 3, 1600, 1],
  ])("turns %i × %i into %i × %i", (width, height, ...small) => expect(fitSize(width, height)).toEqual(small));
});

describe("shrinking", () => {
  /** Stands in for a browser that opens a picture of 3200 × 2400 and draws it. */
  const browser = (result: Blob | null = new Blob(["small"], { type: "image/jpeg" })) => {
    const close = vi.fn();
    vi.stubGlobal("createImageBitmap", vi.fn(async () => ({ width: 3200, height: 2400, close })));
    const pen = { fillRect: vi.fn(), drawImage: vi.fn(), fillStyle: "" };
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(pen as never);
    const toBlob = vi.spyOn(HTMLCanvasElement.prototype, "toBlob").mockImplementation((done) => done(result));
    return { pen, toBlob, close };
  };

  it("draws a JPEG of at most 1600 pixels", async () => {
    const { pen, toBlob, close } = browser();
    expect((await shrinkPicture(new Blob(["big"]))).type).toBe("image/jpeg");
    expect(pen.drawImage).toHaveBeenCalledWith(expect.anything(), 0, 0, 1600, 1200);
    expect(toBlob).toHaveBeenCalledWith(expect.any(Function), "image/jpeg", 0.85);
    expect(close).toHaveBeenCalledOnce();
  });

  it("refuses what is no picture, and what stays too big", async () => {
    vi.stubGlobal("createImageBitmap", vi.fn().mockRejectedValue(new Error("no")));
    Object.assign(URL, { createObjectURL: () => "blob:1", revokeObjectURL: vi.fn() });
    HTMLImageElement.prototype.decode = vi.fn().mockRejectedValue(new Error("no"));
    await expect(shrinkPicture(new Blob(["text"]))).rejects.toMatchObject({ why: "notPicture" });
    browser(null);
    await expect(shrinkPicture(new Blob(["big"]))).rejects.toMatchObject({ why: "notPicture" });
    browser({ size: 6 * 1024 * 1024 } as Blob);
    await expect(shrinkPicture(new Blob(["big"]))).rejects.toMatchObject({ why: "tooBig" });
    await expect(shrinkPicture({ size: 61 * 1024 * 1024 } as Blob)).rejects.toMatchObject({ why: "tooBig" });
  });
});
