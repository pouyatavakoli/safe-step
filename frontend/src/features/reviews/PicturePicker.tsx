"use client";

import { ArrowPathIcon, ExclamationTriangleIcon, PhotoIcon, XMarkIcon } from "@heroicons/react/24/outline";
import { useId, useRef } from "react";
import { Rosette } from "@/components/Rosette";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { reviewMessages } from "./messages";
import { maxPictures, type usePictures } from "./usePictures";

/** Chooses pictures from the device, and shows how each of them is doing. */
export function PicturePicker({ pictures, add, remove, again, leftOut }: ReturnType<typeof usePictures>) {
  const t = useMessages(reviewMessages);
  const format = useFormat();
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  const full = pictures.length >= maxPictures;
  const ready = pictures.filter((one) => one.id !== undefined).length;
  const tool = "grid size-11 place-items-center rounded-lg text-muted hover:bg-wash hover:text-ink";
  return (
    <div role="group" aria-labelledby={`${id}-title`} className="grid gap-2">
      <div>
        <p id={`${id}-title`} className="text-[15px] font-semibold">
          {t.pictures}
        </p>
        <p id={`${id}-hint`} className="text-sm text-muted">
          {t.picturesHint(format.number(maxPictures))}
        </p>
      </div>
      {pictures.length > 0 && (
        <ul className="grid gap-2">
          {pictures.map((one, at) => {
            const n = format.number(at + 1);
            return (
              <li key={one.key} className="flex items-center gap-3 rounded-lg border border-line p-1.5">
                <span className="grid size-14 shrink-0 place-items-center overflow-hidden rounded-md bg-wash">
                  {one.url ? (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img src={one.url} alt={t.picture(n, format.number(pictures.length))} referrerPolicy="no-referrer" className="size-full object-cover" />
                  ) : one.problem ? (
                    <PhotoIcon className="size-6 text-muted" />
                  ) : (
                    <Rosette />
                  )}
                </span>
                {one.problem ? (
                  <span role="alert" className="flex min-w-0 flex-1 items-start gap-1.5 text-sm font-semibold text-accent">
                    <ExclamationTriangleIcon className="mt-0.5 size-4 shrink-0" />
                    {one.problem}
                  </span>
                ) : (
                  <span className="min-w-0 flex-1 text-sm text-muted">{one.id === undefined ? t.preparing : t.ready}</span>
                )}
                <span className="flex shrink-0">
                  {one.problem && (
                    <button type="button" aria-label={t.tryPicture(n)} title={t.tryPicture(n)} onClick={() => again(one)} className={tool}>
                      <ArrowPathIcon className="size-5" />
                    </button>
                  )}
                  <button
                    type="button"
                    aria-label={t.removePicture(n)}
                    title={t.removePicture(n)}
                    onClick={() => {
                      remove(one.key);
                      // The button is gone in a moment, and the focus with it.
                      input.current?.focus();
                    }}
                    className={tool}
                  >
                    <XMarkIcon className="size-5" />
                  </button>
                </span>
              </li>
            );
          })}
        </ul>
      )}
      <p role="status" className="text-sm text-muted empty:hidden">
        {pictures.length > 0 && t.sending(format.number(ready), format.number(pictures.length))}
      </p>
      {leftOut && (
        <p role="alert" className="text-sm font-semibold text-accent">
          {t.tooMany(format.number(maxPictures))}
        </p>
      )}
      <label
        className={`relative inline-flex min-h-11 items-center justify-center gap-2 justify-self-start rounded-lg border border-field bg-paper px-4 font-semibold has-[:focus-visible]:outline-3 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-sun ${full ? "opacity-50" : "cursor-pointer hover:bg-wash"}`}
      >
        <PhotoIcon className="size-5" />
        {t.addPictures}
        {/* Without a list of formats, phones would not offer all of their pictures. */}
        <input
          ref={input}
          type="file"
          accept="image/*"
          multiple
          aria-describedby={`${id}-hint`}
          aria-disabled={full}
          onClick={(event) => full && event.preventDefault()}
          onChange={(event) => {
            add([...(event.target.files ?? [])]);
            // Otherwise the same file could not be chosen again.
            event.target.value = "";
          }}
          className="absolute inset-0 size-full cursor-pointer opacity-0"
        />
      </label>
    </div>
  );
}
