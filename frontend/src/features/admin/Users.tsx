"use client";

import Link from "next/link";
import { useState } from "react";
import { Avatar } from "@/components/Avatar";
import { Badge } from "@/components/Badge";
import { Button } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { Dialog } from "@/components/Dialog";
import { EmptyState } from "@/components/EmptyState";
import { SelectField, TextArea } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { Pager } from "@/components/Pager";
import { SearchField } from "@/components/SearchField";
import { Loading, LoadError } from "@/components/Status";
import { Table } from "@/components/Table";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { can } from "@/lib/access";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { AdminUser, Me, Page } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useDelayed } from "@/lib/useDelayed";
import { useFilter } from "@/lib/useFilter";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { adminMessages } from "./messages";
import { moderationMessages } from "./moderationMessages";

const pageSize = 20;
const statuses = ["banned", "admins"];

/** Nobody can ban the owner or themselves, and only the owner can ban an admin. */
const canBan = (me: Me | null, user: AdminUser) =>
  me !== null && can(me, "users.ban") && user.id !== me.id && user.role !== "owner" && (user.role !== "admin" || me.role === "owner");

export function Users() {
  const t = useMessages(moderationMessages);
  const a = useMessages(adminMessages);
  const format = useFormat();
  const me = useSession();
  const toast = useToast();
  const [query, setQuery] = useFilter("q", "");
  const [inAddress, setStatus] = useFilter("status", "");
  // The API refuses a value that it does not know. Here it means everyone.
  const status = statuses.includes(inAddress) ? inAddress : "";
  const [page, setPage] = useState(0);
  const [chosen, setChosen] = useState<AdminUser | null>(null);
  const search = useDelayed(query.trim());
  const { data, error, reload } = useApi<Page<AdminUser>>(`/admin/users?query=${encodeURIComponent(search)}${status && `&status=${status}`}&limit=${pageSize}&offset=${page * pageSize}`);
  // The list gets shorter when a ban is lifted, so the page that was open may be gone.
  const lastPage = data ? Math.max(0, Math.ceil(data.total / pageSize) - 1) : page;
  if (page > lastPage) setPage(lastPage);
  const filter = (set: (value: string) => void) => (value: string) => {
    set(value);
    setPage(0);
  };
  const close = () => setChosen(null);

  return (
    <AdminPage title={t.users} needs="users.view">
      <div className="mb-4 grid gap-2.5 sm:flex sm:items-end">
        <SearchField label={t.search} value={query} onChange={filter(setQuery)} className="w-full sm:max-w-80" />
        <SelectField label={t.status} value={status} onChange={(event) => filter(setStatus)(event.target.value)}>
          <option value="">{t.everyone}</option>
          <option value="banned">{t.bannedNow}</option>
          <option value="admins">{t.admins}</option>
        </SelectField>
      </div>
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !data ? (
        <Loading />
      ) : !data.items.length ? (
        <div className="card">
          <EmptyState title={t.noUsers}>
            <Button
              variant="plain"
              onClick={() => {
                filter(setQuery)("");
                setStatus("");
              }}
            >
              {t.showEveryone}
            </Button>
          </EmptyState>
        </div>
      ) : (
        <>
          <Table
            label={t.users}
            head={
              <>
                {[t.name, t.role, t.status, t.karma, t.posts, t.joined].map((label) => (
                  <th key={label} scope="col">
                    {label}
                  </th>
                ))}
                <th scope="col">
                  <span className="sr-only">{t.actions}</span>
                </th>
              </>
            }
          >
            {data.items.map((user) => (
              <tr key={user.id}>
                <th scope="row">
                  <Link href={`/users/${user.id}`} className="flex items-center gap-3 hover:underline">
                    <Avatar name={user.display_name} />
                    <bdi>{user.display_name}</bdi>
                  </Link>
                </th>
                <td data-label={t.role}>{a.roles[user.role]}</td>
                <td data-label={t.status} className={user.ban ? "[.is-cards_&]:basis-full!" : undefined}>
                  {user.ban ? (
                    <>
                      <Badge tone="bad">{user.ban.ends_at ? t.bannedUntil(format.date(user.ban.ends_at)) : t.bannedForever}</Badge>
                      {/* No width of its own, so a long reason wraps under the date and the column stays as it is. */}
                      <p dir="auto" className="mt-1 w-0 min-w-full whitespace-normal text-sm text-muted [overflow-wrap:anywhere]">
                        {t.bannedFor(user.ban.reason)}
                      </p>
                    </>
                  ) : (
                    <Badge tone="ok">{t.active}</Badge>
                  )}
                </td>
                <td data-label={t.karma}>{format.number(user.post_karma + user.comment_karma)}</td>
                <td data-label={t.posts}>{format.number(user.contribution_count)}</td>
                <td data-label={t.joined}>{format.date(user.created_at)}</td>
                <td className="actions">
                  {canBan(me, user) && (
                    <Button
                      size="sm"
                      variant="plain"
                      aria-label={user.ban ? t.liftBanOf(user.display_name) : t.banUser(user.display_name)}
                      onClick={() => setChosen(user)}
                    >
                      {user.ban ? t.liftBan : t.ban}
                    </Button>
                  )}
                </td>
              </tr>
            ))}
          </Table>
          <Pager page={page} pages={Math.max(1, Math.ceil(data.total / pageSize))} onPage={setPage} total={t.total(data.total, format.number(data.total))} />
        </>
      )}
      {chosen && !chosen.ban && <BanDialog user={chosen} onClose={close} onDone={reload} />}
      {chosen?.ban && (
        <ConfirmDialog
          title={t.liftTitle(chosen.display_name)}
          action={t.liftBan}
          onClose={close}
          onConfirm={async () => {
            await api.delete(`/admin/users/${chosen.id}/ban`);
            toast(t.lifted(chosen.display_name));
            reload();
          }}
        >
          <p dir="auto" className="[overflow-wrap:anywhere]">
            {t.bannedFor(chosen.ban.reason)}
          </p>
          <p className="text-muted">{t.liftLead}</p>
        </ConfirmDialog>
      )}
    </AdminPage>
  );
}

/** Asks why, and bans. */
export function BanDialog({ user, onClose, onDone }: { user: Pick<AdminUser, "id" | "display_name">; onClose: () => void; onDone: () => void }) {
  const t = useMessages(moderationMessages);
  const format = useFormat();
  const toast = useToast();
  const errorText = useErrorText();
  const [reason, setReason] = useState("");
  const [checked, setChecked] = useState(false);
  const wrong = !reason.trim() || [...reason.trim()].length > 300;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (wrong) return;
    const { ban } = await api.post<AdminUser>(`/admin/users/${user.id}/ban`, { reason: reason.trim() });
    toast(ban?.ends_at ? t.banDone(user.display_name, format.date(ban.ends_at)) : t.banDoneForever(user.display_name));
    onDone();
    onClose();
  });
  return (
    <Dialog title={t.banTitle(user.display_name)} unsent={Boolean(reason.trim())} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <p className="text-muted">{t.banLead}</p>
        <TextArea label={t.reason} dir="auto" value={reason} onChange={(event) => setReason(event.target.value)} error={checked && wrong && t.reasonError} />
        {Boolean(error) && <FormError>{errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {t.ban}
        </Button>
      </form>
    </Dialog>
  );
}
