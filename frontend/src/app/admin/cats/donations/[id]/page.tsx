import { DonationAdmin } from "@/features/admin/DonationAdmin";

export default async function DonationAdminPage({ params }: PageProps<"/admin/cats/donations/[id]">) {
  return <DonationAdmin id={(await params).id} />;
}
