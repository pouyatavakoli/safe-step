"use client";

import { useEffect, useRef, useState } from "react";
import { useErrorText } from "@/components/useErrorText";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { ReviewImage } from "@/lib/types";
import { reviewMessages } from "./messages";
import { PictureError, shrinkPicture } from "./shrink";

export const maxPictures = 5;

/** A picture of a review that somebody writes. It has an `id` once the server has it, and a `problem` when it did not work. */
export type Picture = { key: string; /** What to show. */ url?: string; id?: number; problem?: string; file?: File };

/** The pictures of a review that somebody writes. Each is made smaller and sent at once, by itself, so one that fails leaves the others alone. */
export function usePictures(first: readonly ReviewImage[]) {
  const t = useMessages(reviewMessages);
  const errorText = useErrorText();
  const [pictures, setPictures] = useState<Picture[]>(() => first.map(({ id, url }) => ({ key: `old-${id}`, id, url })));
  const [leftOut, setLeftOut] = useState(false);
  const made = useRef(new Map<string, string>());
  const running = useRef(new Map<string, AbortController>());
  const count = useRef(0);

  useEffect(() => {
    const [addresses, requests] = [made.current, running.current];
    return () => {
      addresses.forEach((address) => URL.revokeObjectURL(address));
      requests.forEach((request) => request.abort());
    };
  }, []);

  const change = (key: string, next: Partial<Picture>) => setPictures((all) => all.map((one) => (one.key === key ? { ...one, ...next } : one)));

  const explain = (error: unknown) => {
    if (error instanceof PictureError) return t[error.why];
    if (!(error instanceof ApiError)) return errorText(error);
    return { invalid: t.notPicture, too_large: t.tooBig, conflict: t.tooManyWaiting, network: t.offline }[error.code as string] ?? errorText(error);
  };

  async function send(key: string, file: File) {
    const request = new AbortController();
    running.current.set(key, request);
    try {
      const small = await shrinkPicture(file);
      if (request.signal.aborted) return;
      if (!made.current.has(key)) {
        const url = URL.createObjectURL(small);
        made.current.set(key, url);
        change(key, { url });
      }
      const { id } = await api.upload<ReviewImage>("/images", small, request.signal);
      change(key, { id });
    } catch (error) {
      if (!request.signal.aborted) change(key, { problem: explain(error) });
    } finally {
      running.current.delete(key);
    }
  }

  function add(files: readonly File[]) {
    const room = Math.max(0, maxPictures - pictures.length);
    const taken = files.slice(0, room).map((file) => ({ key: `new-${++count.current}`, file }));
    setLeftOut(files.length > room);
    setPictures([...pictures, ...taken]);
    for (const { key, file } of taken) void send(key, file);
  }

  function remove(key: string) {
    running.current.get(key)?.abort();
    const url = made.current.get(key);
    if (url) URL.revokeObjectURL(url);
    made.current.delete(key);
    setLeftOut(false);
    setPictures((all) => all.filter((one) => one.key !== key));
  }

  function again({ key, file }: Picture) {
    if (!file) return;
    change(key, { problem: undefined });
    void send(key, file);
  }

  const ids = pictures.flatMap(({ id }) => id ?? []);
  return {
    pictures,
    ids,
    /** Some are not there yet. */
    sending: pictures.some(({ id, problem }) => id === undefined && !problem),
    failed: pictures.some(({ problem }) => problem),
    changed: pictures.length !== first.length || pictures.some(({ id }, at) => id !== first[at]?.id),
    leftOut,
    add,
    remove,
    again,
  };
}
