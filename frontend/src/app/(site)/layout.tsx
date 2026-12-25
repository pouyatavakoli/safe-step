import type { ReactNode } from "react";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { TabBar } from "@/components/TabBar";
import { SiteSearch } from "@/features/search/SiteSearch";

export default function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <SiteHeader>
        <SiteSearch />
      </SiteHeader>
      {children}
      <SiteFooter />
      <TabBar />
    </div>
  );
}
