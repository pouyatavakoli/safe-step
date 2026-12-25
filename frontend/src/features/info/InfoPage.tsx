import { BackButton } from "@/components/BackButton";
import type { ReactNode } from "react";

export type Section = { title: string; text?: string; points?: string[] };

/** A page of text: a title, a short introduction and sections. */
export function InfoPage({ title, lead, sections, children }: { title: string; lead: string; sections: readonly Section[]; children?: ReactNode }) {
  return (
    <main id="main" className="page grid max-w-[760px] gap-8">
      <div>
        <BackButton to="/" />
        <h1 className="text-3xl">{title}</h1>
        <p className="mt-2 text-lg text-muted">{lead}</p>
      </div>
      {children}
      {sections.map((section) => (
        <section key={section.title}>
          <h2 className="text-xl">{section.title}</h2>
          {section.text && <p className="mt-2">{section.text}</p>}
          {section.points && (
            <ul className="mt-2 list-disc space-y-1.5 ps-5 marker:text-accent">
              {section.points.map((point) => (
                <li key={point}>{point}</li>
              ))}
            </ul>
          )}
        </section>
      ))}
    </main>
  );
}
