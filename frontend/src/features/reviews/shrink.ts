/** The longest side of a picture that we send. Phones make far larger ones, which only cost data. */
const longest = 1600;
const quality = 0.85;
/** The server takes no more. */
const mostBytes = 5 * 1024 * 1024;
/** Opening a larger file could stop a phone. */
const mostToOpen = 60 * 1024 * 1024;

export type PictureProblem = "notPicture" | "tooBig";
export class PictureError extends Error {
  constructor(readonly why: PictureProblem) {
    super(why);
  }
}

/** Width and height that keep the shape of a picture and stay within the limit. Small pictures stay as they are. */
export function fitSize(width: number, height: number): [width: number, height: number] {
  const part = Math.min(1, longest / Math.max(width, height));
  return [Math.max(1, Math.round(width * part)), Math.max(1, Math.round(height * part))];
}

type Opened = { source: CanvasImageSource; width: number; height: number; close: () => void };

async function open(file: Blob): Promise<Opened> {
  try {
    const source = await createImageBitmap(file, { imageOrientation: "from-image" });
    return { source, width: source.width, height: source.height, close: () => source.close() };
  } catch {
    // Some browsers can show more kinds of pictures than they can open this way.
    const address = URL.createObjectURL(file);
    const close = () => URL.revokeObjectURL(address);
    const source = new Image();
    source.src = address;
    try {
      await source.decode();
      return { source, width: source.naturalWidth, height: source.naturalHeight, close };
    } catch {
      close();
      throw new PictureError("notPicture");
    }
  }
}

/** Makes a smaller JPEG of any picture that this browser can read. */
export async function shrinkPicture(file: Blob): Promise<Blob> {
  if (file.size > mostToOpen) throw new PictureError("tooBig");
  const picture = await open(file);
  try {
    if (!picture.width || !picture.height) throw new PictureError("notPicture");
    const canvas = document.createElement("canvas");
    [canvas.width, canvas.height] = fitSize(picture.width, picture.height);
    const pen = canvas.getContext("2d");
    if (!pen) throw new PictureError("notPicture");
    // A JPEG has no see-through parts. Without this they would be black.
    pen.fillStyle = "#fff";
    pen.fillRect(0, 0, canvas.width, canvas.height);
    pen.drawImage(picture.source, 0, 0, canvas.width, canvas.height);
    const small = await new Promise<Blob | null>((done) => canvas.toBlob(done, "image/jpeg", quality));
    if (!small) throw new PictureError("notPicture");
    if (small.size > mostBytes) throw new PictureError("tooBig");
    return small;
  } finally {
    picture.close();
  }
}
