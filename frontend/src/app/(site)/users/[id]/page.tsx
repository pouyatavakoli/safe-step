import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { shared } from "@/components/messages";
import { Profile } from "@/features/account/Profile";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: shared[await getLocale()].profile };
}

export default async function ProfilePage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^\d{1,15}$/.test(id)) notFound();
  return (
    <main id="main" className="page">
      <Profile id={id} />
    </main>
  );
}
