"use client";

import { XMarkIcon } from "@heroicons/react/24/outline";
import Link from "next/link";
import { useState } from "react";
import { Avatar } from "@/components/Avatar";
import { Badge } from "@/components/Badge";
import { Button } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { Dialog } from "@/components/Dialog";
import { SelectField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { EmptyState } from "@/components/EmptyState";
import { SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useCityName } from "@/features/cities/useCityName";
import { can } from "@/lib/access";
import { api, ApiError } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { AdminUser, Application, City, Permission, PermissionKey } from "@/lib/types";
import { matches } from "@/lib/text";
import { useApi } from "@/lib/useApi";
import { useFilter } from "@/lib/useFilter";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { adminMessages } from "./messages";
import { teamMessages } from "./teamMessages";
import { useScopeName } from "./useScopeName";

type Member = AdminUser & { permissions: Permission[] };
type Taking = { member: Member; permission: Permission };

/** Permissions that can be limited to one city. */
const scoped: ReadonlySet<PermissionKey> = new Set(["neighborhoods.manage", "content.moderate", "reports.review", "stats.view"]);
/** An admin can give and take back only what they hold themselves, with the same or a wider reach. */
const holds = (mine: readonly Permission[], key: PermissionKey, cityId: number | null) =>
  mine.some((permission) => permission.key === key && (permission.city_id === null || permission.city_id === cityId));

export function Team() {
  const t = useMessages(teamMessages);
  const me = useSession();
  const { data: members, error, reload } = useApi<Member[]>("/admin/team");
  // The questions stand here and not in the card, because the card may be gone when the list loads again.
  const [removing, setRemoving] = useState<Member | null>(null);
  const [taking, setTaking] = useState<Taking | null>(null);
  const [query, setQuery] = useFilter("q", "");
  const found = members?.filter((member) => matches(query, member.display_name));
  return (
    <AdminPage title={t.team} needs="admins.manage">
      <div className="grid max-w-4xl gap-8">
        {me?.role === "owner" && <Applications onAccepted={reload} />}
        <section>
          <h2 className="mb-3 text-lg">{t.admins}</h2>
          <SearchField label={t.search} value={query} onChange={setQuery} className="mb-4 sm:max-w-80" />
          {error ? (
            <LoadError error={error} retry={reload} />
          ) : !found ? (
            <Loading />
          ) : !found.length ? (
            <div className="card">
              <EmptyState title={t.noAdmin} />
            </div>
          ) : (
            <ul className="grid gap-4">
              {found.map((member) => (
                <MemberCard key={member.id} member={member} onChanged={reload} onRemove={() => setRemoving(member)} onTakeBack={(permission) => setTaking({ member, permission })} />
              ))}
            </ul>
          )}
        </section>
      </div>
      {removing && <RemoveDialog member={removing} onClose={() => setRemoving(null)} onChanged={reload} />}
      {taking && <TakeBackDialog {...taking} onClose={() => setTaking(null)} onChanged={reload} />}
    </AdminPage>
  );
}

function RemoveDialog({ member: { id, display_name: name }, onClose, onChanged }: { member: Member; onClose: () => void; onChanged: () => void }) {
  const t = useMessages(teamMessages);
  const toast = useToast();
  return (
    <ConfirmDialog
      title={t.removeTitle(name)}
      action={t.remove}
      onClose={onClose}
      onConfirm={async () => {
        // Also after an error: somebody else may have been faster.
        await api.delete(`/admin/team/${id}`).finally(onChanged);
        toast(t.removed(name));
      }}
    >
      {t.removeLead}
    </ConfirmDialog>
  );
}

function TakeBackDialog({ member, permission, onClose, onChanged }: Taking & { onClose: () => void; onChanged: () => void }) {
  const t = useMessages(teamMessages);
  const a = useMessages(adminMessages);
  const toast = useToast();
  const scopeName = useScopeName([permission]);
  return (
    <ConfirmDialog
      title={t.takeBackTitle(a.permission[permission.key], member.display_name)}
      action={t.takeBackAction}
      onClose={onClose}
      onConfirm={async () => {
        await api.delete(`/admin/grants/${permission.id}`).finally(onChanged);
        toast(t.taken);
      }}
    >
      {scopeName(permission)}
    </ConfirmDialog>
  );
}

function Applications({ onAccepted }: { onAccepted: () => void }) {
  const t = useMessages(teamMessages);
  const format = useFormat();
  const toast = useToast();
  const errorText = useErrorText();
  const { data, error, reload } = useApi<Application[]>("/admin/applications");
  const [rejecting, setRejecting] = useState<Application | null>(null);
  const decide = (application: Application, approve: boolean) => api.post(`/admin/applications/${application.id}/decide`, { approve });

  const accept = useSubmitFor<Application>(async (application) => {
    try {
      await decide(application, true);
      toast(t.accepted(application.user.display_name));
      onAccepted();
    } catch (problem) {
      toast(errorText(problem));
    }
    reload();
  });

  return (
    <section>
      <h2 className="mb-3 text-lg">{t.applications}</h2>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : !data.length ? (
        <p className="text-muted">{t.noApplications}</p>
      ) : (
        <ul className="grid gap-4">
          {data.map((application) => {
            const { id, user, message, karma_at_apply, created_at } = application;
            return (
              <li key={id} className="card grid gap-3">
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                  <Avatar name={user.display_name} />
                  <Link href={`/users/${user.id}`} className="font-semibold hover:underline">
                    <bdi>{user.display_name}</bdi>
                  </Link>
                  <span className="text-sm text-muted">{t.karmaThen(format.number(karma_at_apply))}</span>
                  <span className="text-sm text-muted">{t.applied(format.date(created_at))}</span>
                </div>
                <p dir="auto" className="whitespace-pre-line [overflow-wrap:anywhere]">
                  {message}
                </p>
                <div className="flex gap-2">
                  <Button size="sm" aria-label={t.acceptOf(user.display_name)} disabled={accept.busy} onClick={() => accept.run(application)}>
                    {t.accept}
                  </Button>
                  <Button size="sm" variant="plain" aria-label={t.rejectOf(user.display_name)} onClick={() => setRejecting(application)}>
                    {t.reject}
                  </Button>
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {rejecting && (
        <ConfirmDialog
          title={t.rejectTitle(rejecting.user.display_name)}
          action={t.reject}
          onClose={() => setRejecting(null)}
          onConfirm={async () => {
            await decide(rejecting, false);
            toast(t.rejected);
            reload();
          }}
        >
          {t.rejectLead}
        </ConfirmDialog>
      )}
    </section>
  );
}

/** Runs one action at a time for a list of buttons. */
function useSubmitFor<T>(action: (item: T) => Promise<void>) {
  const [busy, setBusy] = useState(false);
  return {
    busy,
    run: (item: T) => {
      setBusy(true);
      void action(item).finally(() => setBusy(false));
    },
  };
}

type CardProps = { member: Member; onChanged: () => void; onRemove: () => void; onTakeBack: (permission: Permission) => void };

function MemberCard({ member, onChanged, onRemove, onTakeBack }: CardProps) {
  const t = useMessages(teamMessages);
  const a = useMessages(adminMessages);
  const me = useSession();
  const mine = me?.permissions ?? [];
  const scopeName = useScopeName(member.permissions);
  const [giving, setGiving] = useState(false);
  const isMe = member.id === me?.id;
  const fixed = member.role === "owner" || isMe;
  const removable = can(me, "admins.manage") && member.permissions.every(({ key, city_id }) => holds(mine, key, city_id));
  const name = member.display_name;

  return (
    <li className="card grid gap-3">
      <div className="flex flex-wrap items-center gap-3">
        <Avatar name={name} />
        <h3 className="text-base">
          <bdi>{name}</bdi>
        </h3>
        <Badge tone={member.role === "owner" ? "ok" : "plain"}>{a.roles[member.role]}</Badge>
        {member.ban && <Badge tone="bad">{t.banned}</Badge>}
        {!fixed && (
          <div className="ms-auto flex flex-wrap gap-2">
            <Button size="sm" variant="plain" aria-label={t.giveTo(name)} onClick={() => setGiving(true)}>
              {t.give}
            </Button>
            {removable && (
              <Button size="sm" variant="danger" onClick={onRemove}>
                {/* The name stands in the middle of the words, so an aria-label would not contain the text that people see. */}
                <span aria-hidden="true">{t.remove}</span>
                <span className="sr-only">{t.removeOf(name)}</span>
              </Button>
            )}
          </div>
        )}
      </div>
      {member.role === "owner" ? (
        <p className="text-[15px] text-muted">{t.ownerNote}</p>
      ) : (
        <>
          {isMe && <p className="text-[15px] text-muted">{t.selfNote}</p>}
          {member.permissions.length ? (
            <ul className="flex flex-wrap gap-2">
              {member.permissions.map((permission) => (
                <li key={permission.id} className="flex min-h-9 items-center rounded-lg border border-line ps-3 text-[15px]">
                  <span className="py-1">{a.permission[permission.key]}</span>
                  <span className="pe-3 ps-2 text-muted">{scopeName(permission)}</span>
                  {!fixed && holds(mine, permission.key, permission.city_id) && (
                    <button
                      type="button"
                      aria-label={t.takeBack(a.permission[permission.key], name)}
                      onClick={() => onTakeBack(permission)}
                      className="grid size-9 place-items-center rounded-e-lg border-s border-line text-muted hover:bg-accent-soft hover:text-accent-deep"
                    >
                      <XMarkIcon className="size-4" />
                    </button>
                  )}
                </li>
              ))}
            </ul>
          ) : (
            <p className="text-[15px] text-muted">{t.none}</p>
          )}
          {!fixed && !removable && <p className="text-[15px] text-muted">{t.cannotRemove}</p>}
        </>
      )}
      {giving && <GiveDialog member={member} onClose={() => setGiving(false)} onGiven={onChanged} />}
    </li>
  );
}

function GiveDialog({ member, onClose, onGiven }: { member: Member; onClose: () => void; onGiven: () => void }) {
  const t = useMessages(teamMessages);
  const a = useMessages(adminMessages);
  const cityName = useCityName();
  const toast = useToast();
  const errorText = useErrorText();
  const mine = useSession()?.permissions ?? [];
  const { data: cities } = useApi<City[]>("/cities");
  const keys = (Object.keys(a.permission) as PermissionKey[]).filter((key) => mine.some((permission) => permission.key === key));
  const [key, setKey] = useState<PermissionKey | undefined>(keys[0]);
  const [city, setCity] = useState("");

  const places = [...(key && holds(mine, key, null) ? [{ id: "", name: t.everywhere }] : []), ...(key && scoped.has(key) ? (cities ?? []) : []).filter(({ id }) => holds(mine, key!, id)).map((item) => ({ id: String(item.id), name: cityName(item) }))];
  const place = places.some(({ id }) => id === city) ? city : places[0]?.id;

  const { busy, error, submit } = useSubmit(async () => {
    if (!key || place === undefined) return;
    await api.post(`/admin/team/${member.id}/grants`, { key, city_id: place === "" ? null : Number(place) });
    toast(t.given);
    onGiven();
    onClose();
  });
  const already = error instanceof ApiError && error.code === "conflict";

  return (
    <Dialog title={t.giveTo(member.display_name)} onClose={onClose}>
      {!keys.length ? (
        <p>{t.nothingToGive}</p>
      ) : (
        <form onSubmit={submit} className="grid gap-4">
          <SelectField label={t.permission} value={key} onChange={(event) => setKey(event.target.value as PermissionKey)}>
            {keys.map((option) => (
              <option key={option} value={option}>
                {a.permission[option]}
              </option>
            ))}
          </SelectField>
          {key && scoped.has(key) ? (
            <SelectField label={t.where} value={place} onChange={(event) => setCity(event.target.value)}>
              {places.map(({ id, name }) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </SelectField>
          ) : (
            <p className="text-[15px] text-muted">{t.everywhereOnly}</p>
          )}
          {Boolean(error) && <FormError>{already ? t.alreadyGiven : errorText(error)}</FormError>}
          <Button type="submit" disabled={busy || place === undefined} className="justify-self-start">
            {t.give}
          </Button>
        </form>
      )}
    </Dialog>
  );
}
