"use client";

import { PlusIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { Button } from "@/components/Button";
import { Dialog } from "@/components/Dialog";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { Switch } from "@/components/Switch";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { useSafety } from "@/features/safety/useSafety";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { SafetyDimension } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { teamMessages } from "./teamMessages";

/** What the open window changes: a name, or a new choice. */
type Naming = { title: string; label: string; save: (label: string) => Promise<unknown> };

export function SafetyChoices() {
  const t = useMessages(teamMessages);
  const { dimensions, nameOf, error, reload } = useSafety();
  const toast = useToast();
  const errorText = useErrorText();
  const [naming, setNaming] = useState<Naming | null>(null);

  async function change(path: string, body: object) {
    try {
      await api.patch(`/admin/safety/${path}`, body);
    } catch (problem) {
      toast(errorText(problem));
    }
    reload();
  }
  const rename = (path: string, item: { key: string; label: string }) =>
    setNaming({ title: t.renameOf(nameOf(item)), label: item.label, save: (label) => api.patch(`/admin/safety/${path}`, { label }) });

  // With nothing left to choose, nobody could write a safety note.
  const isLast = (items: readonly { is_active: boolean }[], item: { is_active: boolean }) => item.is_active && items.filter((other) => other.is_active).length === 1;

  return (
    <AdminPage title={t.safety} needs="safety.manage">
      {error ? (
        <LoadError error={error} retry={reload} />
      ) : !dimensions ? (
        <Loading />
      ) : (
        <div className="grid max-w-3xl gap-5">
          <p className="text-muted">
            {t.safetyLead} {t.keepOne}
          </p>
          {dimensions.map((dimension: SafetyDimension) => {
            const name = nameOf(dimension);
            const path = `dimensions/${dimension.id}`;
            return (
              <section key={dimension.id} className="card">
                <div className="flex flex-wrap items-center gap-x-5 gap-y-1">
                  <h2 className="me-auto text-lg">{name}</h2>
                  {/* On phones both switches stand together below the name. */}
                  <div className="flex flex-wrap gap-x-5 max-sm:order-1 max-sm:w-full">
                    <Switch label={t.required} name={t.requiredOf(name)} checked={dimension.is_required} onChange={(is_required) => void change(path, { is_required })} />
                    <Switch
                      label={t.inUse}
                      name={t.inUseOf(name)}
                      checked={dimension.is_active}
                      disabled={isLast(dimensions, dimension)}
                      onChange={(is_active) => void change(path, { is_active })}
                    />
                  </div>
                  <Button size="sm" variant="plain" aria-label={t.renameOf(name)} onClick={() => rename(path, dimension)}>
                    {t.rename}
                  </Button>
                </div>
                <ul aria-label={`${name}: ${t.choices}`} className="my-3 divide-y divide-line border-y border-line">
                  {dimension.options.map((option) => (
                    <li key={option.id} className="flex flex-wrap items-center gap-x-5 py-1">
                      <span className={`me-auto ${option.is_active ? "" : "text-muted"}`}>{nameOf(option)}</span>
                      <Switch
                        label={t.inUse}
                        name={t.inUseOf(nameOf(option))}
                        checked={option.is_active}
                        disabled={isLast(dimension.options, option)}
                        onChange={(is_active) => void change(`options/${option.id}`, { is_active })}
                      />
                      <Button size="sm" variant="plain" aria-label={t.renameOf(nameOf(option))} onClick={() => rename(`options/${option.id}`, option)}>
                        {t.rename}
                      </Button>
                    </li>
                  ))}
                </ul>
                <Button
                  size="sm"
                  variant="plain"
                  aria-label={t.addChoiceTo(name)}
                  onClick={() => setNaming({ title: t.addChoiceTo(name), label: "", save: (label) => api.post(`/admin/safety/${path}/options`, { label }) })}
                >
                  <PlusIcon className="size-5" />
                  {t.addChoice}
                </Button>
              </section>
            );
          })}
        </div>
      )}
      {naming && <NameDialog naming={naming} onClose={() => setNaming(null)} onSaved={reload} />}
    </AdminPage>
  );
}

function NameDialog({ naming, onClose, onSaved }: { naming: Naming; onClose: () => void; onSaved: () => void }) {
  const t = useMessages(teamMessages);
  const s = useMessages(shared);
  const errorText = useErrorText();
  const [label, setLabel] = useState(naming.label);
  const [checked, setChecked] = useState(false);
  const wrong = !label.trim() || [...label.trim()].length > 60;
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (wrong) return;
    await naming.save(label.trim());
    onSaved();
    onClose();
  });
  const exists = error instanceof ApiError && error.code === "conflict";
  return (
    <Dialog title={naming.title} onClose={onClose}>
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
