"use client";

import { useRouter } from "next/navigation";
import { api } from "@/lib/api";

/** Starts a donation, then goes to the page where the visitor pays. */
export function usePay() {
  const router = useRouter();
  return async (donation: Record<string, unknown>) => {
    const { pay_url } = await api.post<{ id: number; pay_url: string }>("/donations", donation);
    if (pay_url.startsWith("/")) router.push(pay_url);
    else if (pay_url.startsWith("https://")) window.location.assign(pay_url);
    else throw new Error("The payment address is not safe");
  };
}
