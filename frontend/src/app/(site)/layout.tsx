import type { ReactNode } from "react";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { TabBar } from "@/components/TabBar";
import { PlaceSearch } from "@/features/map/PlaceSearch";

export default function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <SiteHeader>
        <PlaceSearch />
      </SiteHeader>
      {children}
      <SiteFooter />
      <TabBar />
    </div>
  );
}
