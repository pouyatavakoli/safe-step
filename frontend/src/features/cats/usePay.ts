"use client";

import { useRouter } from "next/navigation";
import { useCallback, useSyncExternalStore } from "react";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { api } from "@/lib/api";
import type { Donation } from "@/lib/types";

/** Opens the page where the visitor pays: a path on this site, or an address that starts with https://. */
function useOpenPayment() {
  const router = useRouter();
  return (pay_url: string) => {
    // Browsers read "//other.example" and "/\other.example" as another site, so the first character is not enough.
    if (pay_url.startsWith("/") && new URL(pay_url, window.location.origin).origin === window.location.origin) router.push(pay_url);
    else if (pay_url.startsWith("https://")) window.location.assign(pay_url);
    else throw new Error("The payment address is not safe");
  };
}

/** Starts a donation, then goes to the page where the visitor pays. */
export function usePay() {
  const open = useOpenPayment();
  return async (donation: Record<string, unknown>) => {
    const { pay_url } = await api.post<{ id: number; pay_url: string }>("/donations", donation);
    open(pay_url);
  };
}

/** Goes on with a payment that has started. */
export function useContinuePay() {
  const open = useOpenPayment();
  const toast = useToast();
  const errorText = useErrorText();
  return (pay_url: string) => {
    try {
      open(pay_url);
    } catch (problem) {
      toast(errorText(problem));
    }
  };
}

/** A payment that has started keeps its place for 15 minutes. */
export const heldUntil = (donation: Donation) => new Date(donation.created_at).getTime() + 15 * 60_000;

/** Whether those 15 minutes are over. It changes by itself while the page is open. */
export function useHoldOver(donation: Donation) {
  const end = heldUntil(donation);
  const follow = useCallback(
    (tell: () => void) => {
      const left = end - Date.now();
      if (left <= 0) return () => {};
      // Some browsers call a little early.
      const timer = setTimeout(tell, left + 50);
      // A device that slept has stopped the timer.
      document.addEventListener("visibilitychange", tell);
      return () => {
        clearTimeout(timer);
        document.removeEventListener("visibilitychange", tell);
      };
    },
    [end],
  );
  return useSyncExternalStore(follow, () => Date.now() >= end, () => false);
}

/** Where to go on paying, or null when it is too late or nothing is left to pay. */
export function usePayUrl(donation: Donation) {
  const over = useHoldOver(donation);
  return donation.status === "pending" && donation.deleted_reason === null && !over ? donation.pay_url : null;
}
