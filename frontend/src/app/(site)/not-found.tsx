import { Lost } from "@/features/info/Lost";
import { getLocale } from "@/lib/i18n/server";

export { generateMetadata } from "../not-found";

export default async function NotFound() {
  return <Lost locale={await getLocale()} />;
}
