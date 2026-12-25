"use client";

import { useState } from "react";
import { Button } from "@/components/Button";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { Loading, LoadError } from "@/components/Status";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { api } from "@/lib/api";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { settingAllows, settingRules } from "@/lib/settings";
import type { Setting } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { AdminPage } from "./AdminShell";
import { teamMessages } from "./teamMessages";

export function ScoreSettings() {
  const t = useMessages(teamMessages);
  const { data, error, reload } = useApi<Setting[]>("/admin/settings");
  return (
    <AdminPage title={t.settings} needs="settings.manage">
      {error ? <LoadError error={error} retry={reload} /> : !data ? <Loading /> : <SettingsForm settings={data} />}
    </AdminPage>
  );
}

function SettingsForm({ settings }: { settings: Setting[] }) {
  const t = useMessages(teamMessages);
  const s = useMessages(shared);
  const format = useFormat();
  const toast = useToast();
  const errorText = useErrorText();
  const [saved, setSaved] = useState<Record<string, number>>(Object.fromEntries(settings.map(({ key, value }) => [key, value])));
  const [typed, setTyped] = useState<Record<string, string>>(Object.fromEntries(settings.map(({ key, value }) => [key, String(value)])));
  const keys = Object.keys(settingRules).filter((key) => key in saved);
  // An empty box would otherwise count as 0.
  const valueOf = (key: string) => (typed[key]!.trim() ? Number(typed[key]) : NaN);
  const changed = keys.filter((key) => valueOf(key) !== saved[key]);

  function problemWith(key: string) {
    const value = valueOf(key);
    if (settingAllows(key, value)) return undefined;
    const { min } = settingRules[key]!;
    return value >= min ? t.whole : t.tooLow(format.number(min));
  }

  const { busy, error, submit } = useSubmit(async () => {
    if (keys.some(problemWith)) return;
    // One at a time, so that after a failure the form still knows which ones are saved.
    for (const key of changed) {
      const value = valueOf(key);
      await api.put(`/admin/settings/${key}`, { value });
      setSaved((now) => ({ ...now, [key]: value }));
    }
    toast(t.saved);
  });

  return (
    <form onSubmit={submit} noValidate className="grid max-w-xl gap-5">
      <p className="text-muted">{t.settingsLead}</p>
      <div className="card grid gap-5">
        {keys.map((key) => (
          <TextField
            key={key}
            label={t.setting[key]?.label ?? key}
            hint={t.setting[key]?.hint}
            type="number"
            inputMode="decimal"
            step={settingRules[key]!.whole ? 1 : "any"}
            min={settingRules[key]!.min}
            dir="ltr"
            className="max-w-40"
            value={typed[key]}
            onChange={(event) => setTyped({ ...typed, [key]: event.target.value })}
            error={problemWith(key)}
          />
        ))}
      </div>
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <Button type="submit" disabled={busy || !changed.length} className="justify-self-start">
        {s.save}
      </Button>
    </form>
  );
}
