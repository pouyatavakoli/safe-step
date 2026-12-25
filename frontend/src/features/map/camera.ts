import type { bounds, Point } from "./geometry";

export type Camera = { zoom: number; x: number; y: number };
export type Size = { width: number; height: number };

export const minZoom = 0.45;
export const maxZoom = 7;

/** Shows a whole area in the middle of the view. */
export function fit(box: ReturnType<typeof bounds>, { width, height }: Size, margin: Size): Camera {
  const zoom = Math.min(width / (box.right - box.left + margin.width), height / (box.bottom - box.top + margin.height));
  return { zoom, x: width / 2 - (zoom * (box.left + box.right)) / 2, y: height / 2 - zoom * ((box.top + box.bottom) / 2 - margin.height / 5) };
}

export const centreOn = ([x, y]: Point, zoom: number, { width, height }: Size): Camera => ({ zoom, x: width / 2 - zoom * x, y: height / 2 - zoom * y });

/** Zooms while the point under the pointer stays where it is. */
export function zoomAt(camera: Camera, factor: number, [x, y]: Point, least = minZoom): Camera {
  const zoom = Math.max(least, Math.min(maxZoom, camera.zoom * factor));
  const ratio = zoom / camera.zoom;
  return { zoom, x: x - (x - camera.x) * ratio, y: y - (y - camera.y) * ratio };
}

export const pan = (camera: Camera, dx: number, dy: number): Camera => ({ ...camera, x: camera.x + dx, y: camera.y + dy });

/** Keeps some of an area in the middle of the view, so nobody gets lost beyond the edge. */
export function keepNear({ zoom, x, y }: Camera, box: ReturnType<typeof bounds>, { width, height }: Size): Camera {
  const within = (value: number, least: number, most: number) => Math.max(least, Math.min(most, value));
  return { zoom, x: within(x, width / 2 - zoom * box.right, width / 2 - zoom * box.left), y: within(y, height / 2 - zoom * box.bottom, height / 2 - zoom * box.top) };
}
