import type { Metadata } from "next";
import { DonationAdmin } from "@/features/admin/DonationAdmin";
import { donationMessages } from "@/features/cats/donationMessages";
import { getLocale } from "@/lib/i18n/server";

type Props = PageProps<"/admin/cats/donations/[id]">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  return { title: donationMessages[await getLocale()].donation((await params).id) };
}

export default async function DonationAdminPage({ params }: Props) {
  return <DonationAdmin id={(await params).id} />;
}
