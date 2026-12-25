import { BackButton } from "@/components/BackButton";
import type { Metadata } from "next";
import { aboutMessages } from "@/features/info/aboutMessages";
import { ButtonLink } from "@/components/Button";
import { Credit, creditMessages } from "@/features/info/Credit";
import { contributors, repository } from "@/features/info/links";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  const { title, lead } = aboutMessages[await getLocale()];
  return { title, description: lead };
}

export default async function AboutPage() {
  const locale = await getLocale();
  const [t, open] = [aboutMessages[locale], creditMessages[locale]];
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
      <section className="card">
        <h2 className="text-xl">{open.title}</h2>
        <p className="mt-2">{open.lead}</p>
        <Credit locale={locale} className="mt-1" />
        <div className="mt-3 flex flex-wrap gap-2">
          <ButtonLink href={repository} target="_blank" rel="noreferrer">
            {open.code}
          </ButtonLink>
          <ButtonLink href={contributors} target="_blank" rel="noreferrer" variant="plain">
            {open.people}
          </ButtonLink>
        </div>
      </section>
    </main>
  );
}
