import { PhoneIcon } from "@heroicons/react/24/outline";
import type { Metadata } from "next";
import { InfoPage } from "@/features/info/InfoPage";
import { infoMessages } from "@/features/info/messages";
import { createFormat } from "@/lib/i18n";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const { title, lead } = infoMessages[await getLocale()].help;
  return { title, description: lead };
}

export default async function HelpPage() {
  const locale = await getLocale();
  const { emergency, emergencyLead, numbers, ...page } = infoMessages[locale].help;
  return (
    <InfoPage {...page}>
      <section className="rounded-xl bg-accent-soft p-5">
        <h2 className="text-xl">{emergency}</h2>
        <p className="mt-1">{emergencyLead}</p>
        <ul className="mt-4 grid grid-cols-2 gap-2.5 max-sm:*:first:col-span-2 sm:grid-cols-6 sm:*:col-span-2 sm:*:nth-[-n+2]:col-span-3">
          {Object.entries(numbers).map(([number, name]) => {
            const shown = createFormat(locale).number(Number(number));
            return (
              <li key={number}>
                <a href={`tel:${number}`} className="flex h-full min-h-14 items-center gap-3 rounded-lg bg-paper px-3.5 py-2 hover:bg-wash">
                  <PhoneIcon className="size-5 shrink-0 text-accent" />
                  <span>
                    <span className="block text-sm text-muted">{name}</span>{" "}
                    <strong className="text-xl">{shown}</strong>
                  </span>
                </a>
              </li>
            );
          })}
        </ul>
      </section>
    </InfoPage>
  );
}
