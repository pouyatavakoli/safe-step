"use client";

import Link from "next/link";
import { Suspense, useState } from "react";
import { Avatar } from "@/components/Avatar";
import { ButtonLink } from "@/components/Button";
import { EmptyState } from "@/components/EmptyState";
import { FormError } from "@/components/FormError";
import { StatList } from "@/components/Stats";
import { Loading, LoadError } from "@/components/Status";
import { Tabs } from "@/components/Tabs";
import { shared } from "@/components/messages";
import { EmailStatus } from "@/features/auth/EmailStatus";
import { careMessages } from "@/features/cats/careMessages";
import { MyCats } from "@/features/cats/MyCats";
import { contentMessages } from "@/features/content/messages";
import { Posts } from "@/features/content/PostList";
import { PlaceShape } from "@/features/map/PlaceShape";
import { loneTile } from "@/features/map/tiles";
import { placePath } from "@/features/cities/cities";
import { useCity } from "@/features/cities/useCity";
import { useFullPlaceName } from "@/features/map/usePlaceName";
import { InstallCard } from "@/features/pwa/InstallCard";
import { isAdmin } from "@/lib/access";
import { useFormat, useMessages } from "@/lib/i18n/client";
import type { Content, Me, PlaceRef, Rating } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { usePages } from "@/lib/usePages";
import { ApplyCard } from "./ApplyCard";
import { CityPicker } from "./CityPicker";
import { accountMessages } from "./messages";

type RatedPlace = PlaceRef & { rating: Rating; /** People can only rate open neighbourhoods. */ open: boolean };

const sections = ["posts", "replies", "ratings", "cats"] as const;

export function Dashboard({ me, first }: { me: Me; /** The tab to open. */ first?: string }) {
  const t = useMessages(accountMessages);
  const care = useMessages(careMessages);
  const s = useMessages(shared);
  const { reasons } = useMessages(contentMessages);
  const format = useFormat();
  const [tab, setTab] = useState(sections.find((one) => one === first) ?? "posts");
  // It stays while people answer, and is gone on the next visit.
  const [askCities] = useState(!me.cities.length);
  const posts = usePages<Content>(`/users/${me.id}/contents?`);
  const ratings = useApi<RatedPlace[]>("/me/ratings");

  return (
    <main id="main" className="page">
      {me.ban && (
        <div className="mb-6">
          <FormError>
            <p>{me.ban.ends_at ? t.bannedUntil(format.date(me.ban.ends_at)) : t.banned}</p>
            {me.ban.reason && (
              <p className="[overflow-wrap:anywhere]">
                {/* It may be one of the known reasons for a report. */}
                {t.banReason} <bdi dir="auto">{reasons[me.ban.reason] ?? me.ban.reason}</bdi>
              </p>
            )}
            <Link href="/rules" className="link inline-flex min-h-6 items-center">
              {s.rules}
            </Link>
          </FormError>
        </div>
      )}
      <header className="flex flex-wrap items-center gap-5">
        <Avatar name={me.display_name} large />
        <div className="grid min-w-0 justify-items-start gap-1">
          <h1 className="text-3xl [overflow-wrap:anywhere]">{me.display_name}</h1>
          <p className="text-muted">{me.email}</p>
          <EmailStatus />
        </div>
        <div className="flex flex-wrap gap-2 md:ms-auto">
          <ButtonLink href="/account/settings">{t.settings}</ButtonLink>
          <ButtonLink href={`/users/${me.id}`} variant="plain">
            {t.profile}
          </ButtonLink>
        </div>
      </header>

      <div className="my-6">
        <StatList
          items={[
            [t.karma, format.number(me.post_karma + me.comment_karma)],
            [t.trust, format.number(me.trust_score)],
            [t.contributions, format.number(me.contribution_count)],
            [t.ratings, ratings.data ? format.number(ratings.data.length) : "–"],
          ]}
        />
        <p className="mt-2 text-sm text-muted">{t.trustHint}</p>
      </div>

      <InstallCard className="mb-6" />
      {askCities && (
        <section className="card mb-6 grid gap-4">
          <div>
            <h2 className="text-lg">{t.tellCities}</h2>
            <p className="max-w-[70ch] text-[15px] text-muted">{t.citiesLead}</p>
          </div>
          <CityPicker me={me} />
        </section>
      )}

      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <section className="card" aria-label={t.myThings}>
          <Tabs label={t.myThings} tabs={{ posts: t.posts, replies: t.replies, ratings: t.ratings, cats: care.myCats }} value={tab} onChange={setTab} className="max-[420px]:gap-0 max-[420px]:[&>button]:px-1.5 max-[420px]:[&>button]:text-sm">
            {tab === "posts" ? (
              <Posts pages={posts} empty={t.noPosts} withPlace />
            ) : tab === "replies" ? (
              <MyReplies id={me.id} />
            ) : tab === "cats" ? (
              <MyCats />
            ) : ratings.error ? (
              <LoadError error={ratings.error} retry={ratings.reload} />
            ) : !ratings.data ? (
              <Loading />
            ) : ratings.data.length ? (
              <ul className="divide-y divide-line">
                {ratings.data.map((rated) => (
                  <RatedRow key={placePath(rated)} {...rated} />
                ))}
              </ul>
            ) : (
              <EmptyState title={t.noRatings}>
                <ButtonLink href="/">{t.toMap}</ButtonLink>
              </EmptyState>
            )}
          </Tabs>
        </section>
        {!isAdmin(me) && !me.ban && <ApplyCard me={me} />}
      </div>
    </main>
  );
}

function RatedRow({ rating, open, ...place }: RatedPlace) {
  const t = useMessages(accountMessages);
  const format = useFormat();
  const nameOf = useFullPlaceName();
  return (
    <li className="flex items-center gap-4 py-3">
      <span className="h-10 w-12">
        <Suspense>
          <RatedShape place={place} />
        </Suspense>
      </span>
      <span className="font-semibold">{nameOf(place)}</span>
      <span className="ms-auto font-display text-2xl">{format.number(rating.overall)}</span>
      {open ? (
        <Link href={`${placePath(place)}&rate=1`} className="link">
          {t.change}
        </Link>
      ) : (
        <span className="text-sm text-muted">{t.notOpen}</span>
      )}
    </li>
  );
}

function MyReplies({ id }: { id: number }) {
  const t = useMessages(accountMessages);
  const replies = usePages<Content>(`/users/${id}/contents?kind=replies`);
  return <Posts pages={replies} empty={t.noReplies} withPlace />;
}

function RatedShape({ place }: { place: PlaceRef }) {
  const shape = useCity(place.city_slug).find(place.neighborhood_slug);
  return <PlaceShape place={shape ?? loneTile(place.neighborhood_slug)} className="h-full w-full" />;
}
