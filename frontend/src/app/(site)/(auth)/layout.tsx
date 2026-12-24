import type { ReactNode } from "react";
import { BoardPicture } from "@/features/map/BoardPicture";

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="grid flex-1 md:grid-cols-2">
      <main id="main" className="flex items-center bg-paper px-6 py-10">
        <div className="mx-auto w-full max-w-[400px]">{children}</div>
      </main>
      <div className="relative overflow-hidden max-md:hidden">
        <BoardPicture />
      </div>
    </div>
  );
}
