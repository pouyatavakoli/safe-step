import { BackButton } from "@/components/BackButton";
import type { Metadata } from "next";
import { aboutMessages } from "@/features/info/aboutMessages";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const { title, lead } = aboutMessages[await getLocale()];
  return { title, description: lead };
}

export default async function AboutPage() {
  const t = aboutMessages[await getLocale()];
  return (
    <main id="main" className="page grid max-w-[760px] gap-8">
      <div>
        <BackButton to="/" />
        <h1 className="text-3xl">{t.title}</h1>
        <p className="mt-2 text-lg text-muted">{t.lead}</p>
      </div>
      <p className="rounded-xl bg-warn-soft px-5 py-4 font-semibold text-warn">{t.caution}</p>
      {t.sections.map(({ title, points }) => (
        <section key={title}>
          <h2 className="text-xl">{title}</h2>
          <ul className="mt-2 list-disc space-y-1.5 ps-5 marker:text-accent">
            {points.map((point) => (
              <li key={point}>{point}</li>
            ))}
          </ul>
        </section>
      ))}
      <section>
        <h2 className="text-xl">{t.mapTitle}</h2>
        <p className="mt-2">{t.map}</p>
      </section>
    </main>
  );
}
