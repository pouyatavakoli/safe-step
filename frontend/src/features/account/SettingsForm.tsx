"use client";

import { BackButton } from "@/components/BackButton";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/Button";
import { SelectField, TextArea, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { isName } from "@/features/auth/rules";
import { useCityName } from "@/features/cities/useCityName";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { City, Me, Relationship } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { accountMessages } from "./messages";

const longestBio = 500;

export function SettingsForm({ me }: { me: Me }) {
  const t = useMessages(accountMessages);
  const s = useMessages(shared);
  const cityName = useCityName();
  const router = useRouter();
  const toast = useToast();
  const errorText = useErrorText();
  const { data: cities } = useApi<City[]>("/cities");
  const [name, setName] = useState(me.display_name);
  const [bio, setBio] = useState(me.bio);
  const [links, setLinks] = useState<Record<number, Relationship>>(Object.fromEntries(me.cities.map((c) => [c.city_id, c.relationship])));
  const [saved, setSaved] = useState(links);
  const bioWrong = [...bio.trim()].length > longestBio;

  const { busy, error, submit } = useSubmit(async () => {
    if (!isName(name) || bioWrong) return;
    await api.patch("/me", { display_name: name.trim(), bio: bio.trim() });
    const changed = Object.entries(links).filter(([id, relationship]) => saved[Number(id)] !== relationship);
    await Promise.all(changed.map(([id, relationship]) => api.put(`/me/cities/${id}`, { relationship })));
    setSaved(links);
    toast(s.saved);
    router.refresh();
  });

  return (
    <form onSubmit={submit} noValidate className="grid max-w-xl gap-6">
      <BackButton to="/account" />
      <h1 className="text-3xl">{t.settingsTitle}</h1>
      <section className="card grid gap-4">
        <h2 className="text-lg">{t.publicPart}</h2>
        <TextField label={t.name} hint={t.nameHint} autoComplete="nickname" value={name} onChange={(e) => setName(e.target.value)} error={!isName(name) && t.nameError} />
        <TextArea label={t.bio} hint={t.bioHint} dir="auto" value={bio} onChange={(e) => setBio(e.target.value)} error={bioWrong && t.bioError} />
      </section>
      <section className="card grid gap-4">
        <div>
          <h2 className="text-lg">{t.cities}</h2>
          <p className="text-[15px] text-muted">{t.citiesLead}</p>
        </div>
        {cities
          ?.filter((city) => city.status === "open")
          .map((city) => (
            <SelectField
              key={city.id}
              label={cityName(city)}
              value={links[city.id] ?? ""}
              onChange={(e) => setLinks({ ...links, [city.id]: e.target.value as Relationship })}
            >
              <option value="" disabled>
                {t.none}
              </option>
              {Object.entries(t.relationship).map(([key, label]) => (
                <option key={key} value={key}>
                  {label}
                </option>
              ))}
            </SelectField>
          ))}
      </section>
      {Boolean(error) && <FormError>{errorText(error)}</FormError>}
      <Button type="submit" disabled={busy} className="justify-self-start">
        {s.save}
      </Button>
    </form>
  );
}
