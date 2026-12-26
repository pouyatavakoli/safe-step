"use client";

import { BackButton } from "@/components/BackButton";
import { useSearchParams } from "next/navigation";
import { useState } from "react";
import { Button, ButtonLink } from "@/components/Button";
import { Choice } from "@/components/Choice";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { Loading, LoadError } from "@/components/Status";
import { Switch } from "@/components/Switch";
import { useErrorText } from "@/components/useErrorText";
import { useGate } from "@/components/useGate";
import { useFormat, useMessages } from "@/lib/i18n/client";
import { wholeNumber } from "@/lib/i18n/digits";
import type { CatShop } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { useSubmit } from "@/lib/useSubmit";
import { CatPicture } from "./CatArt";
import { catMessages } from "./messages";
import { giveLink } from "./rules";
import { usePay } from "./usePay";

const amounts = [50_000, 100_000, 200_000, 500_000];

export function Give() {
  const t = useMessages(catMessages);
  const { data: shop, error, reload } = useApi<CatShop>("/cats/shop");
  return (
    <main id="main" className="page max-w-[640px]">
      <BackButton to="/cats" />
      <div className="flex items-end gap-4">
        <div>
          <h1 className="text-3xl">{t.give}</h1>
          <p className="mt-2 text-lg text-muted">{t.giveLead}</p>
        </div>
        <CatPicture breed="scribe" activity="groom" className="-me-2 -mb-1 h-24 shrink-0 sm:h-32" />
      </div>
      {error ? <LoadError error={error} retry={reload} /> : !shop ? <Loading /> : <GiveForm shop={shop} />}
    </main>
  );
}

function GiveForm({ shop }: { shop: CatShop }) {
  const t = useMessages(catMessages);
  const format = useFormat();
  const gate = useGate();
  const pay = usePay();
  const errorText = useErrorText();
  const query = useSearchParams();
  const asked = wholeNumber(query.get("amount") ?? "");
  const [preset, setPreset] = useState<number | null>(() => amounts.find((value) => value === asked) ?? amounts[1]!);
  const [other, setOther] = useState(() => (asked !== null && !amounts.includes(asked) && asked >= shop.min_gift && asked <= shop.max_gift ? format.id(asked) : ""));
  const [anonymous, setAnonymous] = useState(query.get("unnamed") === "1");
  const [checked, setChecked] = useState(false);
  const amount = other.trim() ? wholeNumber(other) : preset;
  const good = amount !== null && amount >= shop.min_gift && amount <= shop.max_gift;
  const { busy, error, submit } = useSubmit(() => pay({ kind: "gift", amount, anonymous }));

  return (
    <form
      noValidate
      className="card mt-6 grid gap-5"
      onSubmit={(event) => {
        event.preventDefault();
        setChecked(true);
        if (!good) return;
        // Keeps the choices in the address, so they survive a login and a payment that is cancelled.
        window.history.replaceState(null, "", giveLink(amount, anonymous));
        gate(() => void submit());
      }}
    >
      <Choice
        legend={t.amount}
        options={amounts.map((value) => ({ value, label: format.number(value) }))}
        value={other.trim() ? null : preset}
        onChange={(value) => {
          setPreset(value);
          setOther("");
        }}
      />
      <TextField label={t.otherAmount} inputMode="numeric" autoComplete="off" value={other} onChange={(event) => setOther(event.target.value)} error={checked && !good && t.amountError(format.number(shop.min_gift), format.number(shop.max_gift))} />
      <div>
        <Switch label={t.unnamed} checked={anonymous} onChange={setAnonymous} />
        <p className="text-sm text-muted">{t.giftHint}</p>
      </div>
      <FormError>{error ? errorText(error) : null}</FormError>
      <Button type="submit" disabled={busy}>
        {t.giveNow}
      </Button>
      <p className="text-sm text-muted">{t.payNote}</p>
      <ButtonLink href="/cats" variant="plain">
        {t.adoptInstead}
      </ButtonLink>
    </form>
  );
}
