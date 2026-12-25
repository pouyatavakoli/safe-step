"use client";

import { BackButton } from "@/components/BackButton";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/Button";
import { TextArea, TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { shared } from "@/components/messages";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { isName } from "@/features/auth/rules";
import { api } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { Me } from "@/lib/types";
import { useUnsent } from "@/lib/useUnsent";
import { useSubmit } from "@/lib/useSubmit";
import { CityPicker } from "./CityPicker";
import { accountMessages } from "./messages";

const longestBio = 500;

export function SettingsForm({ me }: { me: Me }) {
  const t = useMessages(accountMessages);
  const s = useMessages(shared);
  const router = useRouter();
  const toast = useToast();
  const errorText = useErrorText();
  const [name, setName] = useState(me.display_name);
  const [bio, setBio] = useState(me.bio);
  useUnsent(name !== me.display_name || bio !== me.bio);
  const bioWrong = [...bio.trim()].length > longestBio;

  const { busy, error, submit } = useSubmit(async () => {
    if (!isName(name) || bioWrong) return;
    await api.patch("/me", { display_name: name.trim(), bio: bio.trim() });
    toast(s.saved);
    router.refresh();
  });

  return (
    <div className="grid gap-6">
      <div>
        <BackButton to="/account" />
        <h1 className="text-3xl">{t.settingsTitle}</h1>
      </div>
      <form onSubmit={submit} noValidate className="max-w-xl">
        <section className="card grid gap-4">
          <h2 className="text-lg">{t.publicPart}</h2>
          <TextField label={t.name} hint={t.nameHint} autoComplete="nickname" value={name} onChange={(e) => setName(e.target.value)} error={!isName(name) && t.nameError} />
          <TextArea label={t.bio} hint={t.bioHint} dir="auto" value={bio} onChange={(e) => setBio(e.target.value)} error={bioWrong && t.bioError} />
          {Boolean(error) && <FormError>{errorText(error)}</FormError>}
          <Button type="submit" disabled={busy} className="justify-self-start">
            {s.save}
          </Button>
        </section>
      </form>
      <section className="card grid gap-4">
        <div>
          <h2 className="text-lg">{t.cities}</h2>
          <p className="text-[15px] text-muted">{t.citiesLead}</p>
        </div>
        <CityPicker me={me} />
      </section>
    </div>
  );
}
