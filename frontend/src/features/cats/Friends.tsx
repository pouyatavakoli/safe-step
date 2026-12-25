"use client";

import Link from "next/link";
import { Avatar } from "@/components/Avatar";
import { ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { Loading, LoadError } from "@/components/Status";
import { placePath } from "@/features/cities/cities";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { useMessages } from "@/lib/i18n/client";
import type { CatFriends } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { careMessages } from "./careMessages";
import { CatPicture } from "./CatArt";
import { CatOwner } from "./CatCard";

/** Every cat on the map now, and the people who gave. */
export function Friends() {
  const t = useMessages(careMessages);
  const nameOf = useFullPlaceName();
  const { data, error, reload } = useApi<CatFriends>("/cats/friends");
  return (
    <main id="main" className="page">
      <h1 className="text-3xl">{t.friends}</h1>
      <p className="mt-1 max-w-[60ch] text-lg text-muted">{t.friendsLead}</p>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : (
        <>
          <h2 className="mt-8 text-xl">{t.nowHere}</h2>
          {data.cats.length ? (
            <ul className="mt-3 grid grid-cols-2 gap-3 sm:gap-4 md:grid-cols-3 lg:grid-cols-4">
              {data.cats.map((cat) => (
                <li key={cat.id} className="card p-3 sm:p-4">
                  <CatPicture breed={cat.breed} activity={cat.activity} className="h-28 w-full" />
                  <strong className="mt-2 block truncate text-lg">
                    <bdi>{cat.name}</bdi>
                  </strong>
                  <Link href={placePath(cat)} className="link">
                    {nameOf(cat)}
                  </Link>
                  <p className="mt-1 text-sm text-muted">
                    <CatOwner cat={cat} />
                  </p>
                </li>
              ))}
            </ul>
          ) : (
            <EmptyState title={t.nobody} />
          )}
          <ButtonLink href="/cats" className="mt-5">
            {t.toShop}
          </ButtonLink>
          {data.people.length > 0 && (
            <section className="mt-10">
              <h2 className="text-xl">{t.people}</h2>
              <p className="text-muted">{t.peopleLead}</p>
              <ul className="mt-3 flex flex-wrap gap-2.5">
                {data.people.map((person) => (
                  <li key={person.id}>
                    <Link href={`/users/${person.id}`} className="flex min-h-11 items-center gap-2.5 rounded-full border border-line bg-paper py-1 pe-4 ps-1.5 hover:border-teal">
                      <Avatar name={person.display_name} />
                      <bdi>{person.display_name}</bdi>
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </>
      )}
    </main>
  );
}
