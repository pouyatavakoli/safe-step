import "@fontsource/lalezar";
import "@fontsource-variable/vazirmatn";
import "./globals.css";
import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = { title: "SafeStep" };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="font-sans">
        <header className="flex h-16 items-center border-b border-line bg-paper px-5">
          <Link href="/" className="font-display text-2xl">
            SafeStep
          </Link>
        </header>
        {children}
      </body>
    </html>
  );
}
