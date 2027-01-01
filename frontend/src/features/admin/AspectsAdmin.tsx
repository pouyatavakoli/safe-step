"use client";

import { PlusIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { Button } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { EmptyState } from "@/components/EmptyState";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { Switch } from "@/components/Switch";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useAspectName } from "@/features/reviews/useAspects";
import { can } from "@/lib/access";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import { useSession } from "@/lib/session";
import type { Aspect } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { teamMessages } from "./teamMessages";

/** What people can rate with stars in a review. */
export function AspectsAdmin() {
  const t = useMessages(teamMessages);
  const allowed = can(useSession(), "safety.manage");
  const [naming, setNaming] = useState<Aspect | "new" | null>(null);
  const { data: aspects, error, reload, setData } = useApi<Aspect[]>(allowed ? "/admin/aspects" : null);
  const nameOf = useAspectName();
  const toast = useToast();
  const errorText = useErrorText();

  async function use(aspect: Aspect, is_active: boolean) {
    try {
      setData(await api.patch<Aspect[]>(`/admin/aspects/${aspect.id}`, { is_active }));
    } catch (problem) {
      toast(errorText(problem));
      reload();
    }
  }

  return (
    <AdminPage
      title={t.safety}
      needs="safety.manage"
      actions={
        aspects && (
          <Button size="sm" onClick={() => setNaming("new")}>
            <PlusIcon className="size-5" />
            {t.addAspect}
          </Button>
        )
      }
    >
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !aspects ? (
        <Loading />
      ) : (
        <div className="grid max-w-3xl gap-5">
          <div className="grid gap-2 text-muted">
            <p>{t.aspectsLead}</p>
            <p>{t.switchingOff}</p>
          </div>
          {aspects.length ? (
            <ul aria-label={t.safety} className="card divide-y divide-line py-1">
              {aspects.map((aspect) => {
                const name = nameOf(aspect);
                return (
                  <li key={aspect.id} className="flex flex-wrap items-center gap-x-5 py-2">
                    <span className={`me-auto min-w-0 font-semibold [overflow-wrap:anywhere] ${aspect.is_active ? "" : "text-muted"}`}>
                      <bdi>{name}</bdi>
                    </span>
                    <Switch label={t.inUse} name={t.inUseOf(name)} checked={aspect.is_active} onChange={(is_active) => void use(aspect, is_active)} />
                    <Button size="sm" variant="plain" aria-label={t.renameOf(name)} onClick={() => setNaming(aspect)}>
                      {t.rename}
                    </Button>
                  </li>
                );
              })}
            </ul>
          ) : (
            <div className="card">
              <EmptyState title={t.noAspects} />
            </div>
          )}
        </div>
      )}
      {naming && (
        <NameDialog
          title={naming === "new" ? t.addAspect : t.renameOf(nameOf(naming))}
          old={naming === "new" ? "" : naming.label}
          save={(label) => (naming === "new" ? api.post<Aspect[]>("/admin/aspects", { label }) : api.patch<Aspect[]>(`/admin/aspects/${naming.id}`, { label }))}
          onSaved={setData}
          onClose={() => setNaming(null)}
        />
      )}
    </AdminPage>
  );
}

type NameProps = { title: string; old: string; save: (label: string) => Promise<Aspect[]>; onSaved: (aspects: Aspect[]) => void; onClose: () => void };

function NameDialog({ title, old, save, onSaved, onClose }: NameProps) {
  const t = useMessages(teamMessages);
  const s = useMessages(shared);
  const errorText = useErrorText();
  const [label, setLabel] = useState(old);
  const [checked, setChecked] = useState(false);
  const wrong = !label.trim() || [...label.trim()].length > 60;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (wrong) return;
    onSaved(await save(label.trim()));
    onClose();
  });
  const exists = error instanceof ApiError && error.code === "conflict";
  return (
    <Dialog title={title} onClose={onClose}>
      <form onSubmit={submit} noValidate className="grid gap-4">
        <TextField label={t.label} hint={t.labelHint} dir="auto" value={label} onChange={(event) => setLabel(event.target.value)} error={checked && wrong && t.labelError} />
        {Boolean(error) && <FormError>{exists ? t.exists : errorText(error)}</FormError>}
        <Button type="submit" disabled={busy} className="justify-self-start">
          {s.save}
        </Button>
      </form>
    </Dialog>
  );
}
