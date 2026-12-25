"use client";

import { useRouter } from "next/navigation";
import { useState, type FormEvent, type ReactNode } from "react";
import { Button } from "@/components/Button";
import { ConfirmDialog } from "@/components/ConfirmDialog";
import { TextField } from "@/components/Field";
import { FormError } from "@/components/FormError";
import { useToast } from "@/components/Toast";
import { useErrorText } from "@/components/useErrorText";
import { EmailStatus } from "@/features/auth/EmailStatus";
import { isEmail, isPassword } from "@/features/auth/rules";
import { saveRecent } from "@/features/search/recent";
import { api, ApiError } from "@/lib/api";
import { useMessages } from "@/lib/i18n/client";
import type { Me } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { securityMessages } from "./securityMessages";

const refused = (error: unknown, code: ApiError["code"]) => error instanceof ApiError && error.code === code;

/** Everything about logging in: email, password, other devices, and leaving. */
export function Security({ me }: { me: Me }) {
  return (
    <div className="mt-6 grid max-w-xl gap-6">
      <EmailForm me={me} />
      <PasswordForm />
      <OtherDevices />
      <DeleteAccount me={me} />
    </div>
  );
}

function Section({ title, lead, children, onSubmit }: { title: string; lead?: string; children: ReactNode; onSubmit?: (event: FormEvent) => void }) {
  const inside = (
    <>
      <div>
        <h2 className="text-lg">{title}</h2>
        {lead && <p className="text-[15px] text-muted">{lead}</p>}
      </div>
      {children}
    </>
  );
  if (!onSubmit) return <section className="card grid gap-4">{inside}</section>;
  return (
    <form onSubmit={onSubmit} noValidate aria-label={title} className="card grid gap-4">
      {inside}
    </form>
  );
}

/** The account's password, asked for again before a change that could lock somebody out. */
function CurrentPassword({ value, onChange, checked, error }: { value: string; onChange: (value: string) => void; checked: boolean; error: unknown }) {
  const t = useMessages(securityMessages);
  return (
    <TextField
      label={t.current}
      type="password"
      autoComplete="current-password"
      dir="ltr"
      value={value}
      onChange={(event) => onChange(event.target.value)}
      error={(checked && !value && t.currentMissing) || (refused(error, "not_allowed") && t.currentWrong)}
    />
  );
}

function EmailForm({ me }: { me: Me }) {
  const t = useMessages(securityMessages);
  const errorText = useErrorText();
  const toast = useToast();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [checked, setChecked] = useState(false);
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!isEmail(email) || !password) return;
    await api.put("/me/email", { email: email.trim(), password });
    toast(t.emailChanged);
    setEmail("");
    setPassword("");
    setChecked(false);
    router.refresh();
  });
  return (
    <Section title={t.email} onSubmit={submit}>
      <div className="grid justify-items-start gap-2">
        <bdi className="font-semibold [overflow-wrap:anywhere]">{me.email}</bdi>
        <EmailStatus />
      </div>
      <TextField
        label={t.newEmail}
        hint={t.newEmailHint}
        type="email"
        autoComplete="email"
        dir="ltr"
        value={email}
        onChange={(event) => setEmail(event.target.value)}
        error={(checked && !isEmail(email) && t.emailError) || (refused(error, "conflict") && t.emailTaken)}
      />
      <CurrentPassword value={password} onChange={setPassword} checked={checked} error={error} />
      {Boolean(error) && !refused(error, "not_allowed") && !refused(error, "conflict") && <FormError>{errorText(error)}</FormError>}
      <Button type="submit" disabled={busy} className="justify-self-start">
        {t.changeEmail}
      </Button>
    </Section>
  );
}

function PasswordForm() {
  const t = useMessages(securityMessages);
  const errorText = useErrorText();
  const toast = useToast();
  const [current, setCurrent] = useState("");
  const [password, setPassword] = useState("");
  const [checked, setChecked] = useState(false);
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!current || !isPassword(password)) return;
    await api.put("/me/password", { current, password });
    toast(t.passwordChanged);
    setCurrent("");
    setPassword("");
    setChecked(false);
  });
  return (
    <Section title={t.password} lead={t.passwordLead} onSubmit={submit}>
      <CurrentPassword value={current} onChange={setCurrent} checked={checked} error={error} />
      <TextField
        label={t.newPassword}
        hint={t.newPasswordHint}
        type="password"
        autoComplete="new-password"
        dir="ltr"
        value={password}
        onChange={(event) => setPassword(event.target.value)}
        error={checked && !isPassword(password) && t.newPasswordError}
      />
      {Boolean(error) && !refused(error, "not_allowed") && <FormError>{errorText(error)}</FormError>}
      <Button type="submit" disabled={busy} className="justify-self-start">
        {t.changePassword}
      </Button>
    </Section>
  );
}

function OtherDevices() {
  const t = useMessages(securityMessages);
  const toast = useToast();
  const [asking, setAsking] = useState(false);
  return (
    <Section title={t.devices} lead={t.devicesLead}>
      <Button variant="plain" onClick={() => setAsking(true)} className="justify-self-start">
        {t.endOthers}
      </Button>
      {asking && (
        <ConfirmDialog
          title={t.endOthers}
          action={t.endOthers}
          onClose={() => setAsking(false)}
          onConfirm={async () => {
            await api.post("/me/sessions/end-others");
            toast(t.othersEnded);
          }}
        >
          <p>{t.endOthersAsk}</p>
        </ConfirmDialog>
      )}
    </Section>
  );
}

function DeleteAccount({ me }: { me: Me }) {
  const t = useMessages(securityMessages);
  const errorText = useErrorText();
  const toast = useToast();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [password, setPassword] = useState("");
  const [checked, setChecked] = useState(false);
  const { busy, error, submit } = useSubmit(async () => {
    setChecked(true);
    if (!password) return;
    await api.post("/me/delete", { password });
    saveRecent([]);
    toast(t.deleted);
    router.push("/");
    router.refresh();
  });
  if (me.role === "owner") return <Section title={t.delete} lead={t.ownerStays}>{null}</Section>;
  if (!open)
    return (
      <Section title={t.delete} lead={t.deleteLead}>
        <Button variant="plain" onClick={() => setOpen(true)} className="justify-self-start text-accent">
          {t.deleteStart}
        </Button>
      </Section>
    );
  return (
    <Section title={t.delete} lead={t.deleteLead} onSubmit={submit}>
      <ul className="list-disc space-y-1 ps-5 text-[15px] marker:text-accent">
        {t.deleteFacts.map((fact) => (
          <li key={fact}>{fact}</li>
        ))}
      </ul>
      <CurrentPassword value={password} onChange={setPassword} checked={checked} error={error} />
      {Boolean(error) && !refused(error, "not_allowed") && <FormError>{errorText(error)}</FormError>}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={busy}>
          {t.deleteNow}
        </Button>
        <Button variant="plain" onClick={() => setOpen(false)}>
          {t.keep}
        </Button>
      </div>
    </Section>
  );
}
