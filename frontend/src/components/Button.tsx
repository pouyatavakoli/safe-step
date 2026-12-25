import Link from "next/link";
import type { ComponentProps } from "react";

type Look = { variant?: "primary" | "plain" | "danger"; size?: "md" | "sm" };

const variants = {
  primary: "border-transparent bg-accent text-white hover:bg-accent-deep",
  plain: "border-field bg-paper text-ink hover:bg-wash",
  danger: "border-accent bg-paper text-accent hover:bg-accent-soft",
};

const look = ({ variant = "primary", size = "md" }: Look, extra = "") =>
  `inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg border font-semibold transition-colors disabled:opacity-50 ${
    size === "sm" ? "min-h-9 px-3 text-sm" : "min-h-11 px-4"
  } ${variants[variant]} ${extra}`;

export function Button({ variant, size, className, type = "button", ...rest }: ComponentProps<"button"> & Look) {
  return <button type={type} className={look({ variant, size }, className)} {...rest} />;
}

export function ButtonLink({ variant, size, className, ...rest }: ComponentProps<typeof Link> & Look) {
  return <Link className={look({ variant, size }, className)} {...rest} />;
}
