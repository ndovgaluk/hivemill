import { createContext, useContext, useState, type FormEvent, type ReactNode } from "react";

import type { Envelope } from "../api.ts";
import { Button, Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/ui";
import { ButtonVariant } from "@/ui/constants";
import { cn } from "@/lib/utils";
import { SignInNote } from "../components/SignInNote.tsx";
import { HTTP, PostField, submitForm, SubmitKind, type ConfirmStep, type SubmitResult } from "./submit.ts";

export const WriteText = {
  SignIn: "Your session ended.",
  SignInAgain: "Sign in again",
  Cancel: "Cancel",
  Back: "Back",
  Changes: "The change",
  Col: ["Setting", "Now", "After", "Effect"],
  Words: (n: string) => `Type release build ${n} to release it`,
  WordsHelp: "Exactly these words. Leave the field empty to answer without releasing.",
  Reason: "Reason",
  ReasonHelp: (n: number) => `Goes on record with the action; at most ${n} characters.`,
  Failed: (s: number) => (s ? `The server refused this (${s}).` : "The server could not be reached."),
} as const;

/** What a form needs from the shell: the page's token, how to go on after a save, and how to show a page sent back. */
export interface Writes {
  csrf: string;
  fetchImpl?: typeof fetch;
  /** A save went through: show the flash and read the page again (or open the target). */
  saved: (location: string, flash: string, bad: boolean) => void;
  /** The page came back with errors: show it in place of the current one. */
  replace: (env: Envelope) => void;
}

/** The server's limit on a control's reason (fork_control_post.go forkCtlReasonMax). */
const REASON_MAX = 200;

const noWrites: Writes = { csrf: "", saved: () => {}, replace: () => {} };
/** A write's error text; a 401's adds the Sign in again link (HM-182). */
export function WriteError({ error }: { error: string }) {
  return error === WriteText.SignIn ? <SignInNote text={error} link={WriteText.SignInAgain} /> : <>{error}</>;
}

export const WritesContext = createContext<Writes>(noWrites);
export const useWrites = () => useContext(WritesContext);

function formFields(e: FormEvent<HTMLFormElement>): [string, string][] {
  const submitter = (e.nativeEvent as SubmitEvent).submitter ?? null;
  return [...new FormData(e.currentTarget, submitter)].map(([k, v]) => [k, String(v)] as [string, string]);
}

/**
 * Handles a post's answer: a save goes back to the shell, a confirm opens the dialog, a page with errors replaces the
 * current one, a refusal shows its message (401: the sign-in hint).
 */
export function useSubmit(onSaved?: () => void) {
  const w = useWrites();
  const [confirm, setConfirm] = useState<ConfirmStep | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const handle = (r: SubmitResult) => {
    switch (r.kind) {
      case SubmitKind.Saved:
        setConfirm(null);
        setError("");
        onSaved?.();
        w.saved(r.location, r.flash, r.flashBad);
        return;
      case SubmitKind.Confirm:
        setError("");
        setConfirm(r.confirm);
        return;
      case SubmitKind.Invalid:
        if (r.confirm) {
          setConfirm({ ...r.confirm, error: r.confirm.error || r.error });
          return;
        }
        setConfirm(null);
        setError(r.error);
        w.replace(r.page);
        return;
      case SubmitKind.Refused:
        setConfirm(null);
        setError(r.status === HTTP.Unauthorized ? WriteText.SignIn : r.error || WriteText.Failed(r.status));
    }
  };

  const send = async (action: string, fields: [string, string][]) => {
    setBusy(true);
    try {
      handle(await submitForm(action, fields, w.csrf, w.fetchImpl));
    } finally {
      setBusy(false);
    }
  };
  // A stale hold's confirm offers only a way back: read the page again so it shows the hold that stands now.
  const close = () => {
    if (confirm?.stale) w.saved("", "", false);
    setConfirm(null);
  };
  return { confirm, close, error, busy, send };
}

/** A console form: posts its fields (and the hidden ones) as upstream's form would, then shows the answer. */
export function WriteForm({ action, hidden = [], label, className, resetOnSave, children }: { action: string; hidden?: [string, string][]; label?: string; className?: string; resetOnSave?: boolean; children: ReactNode }) {
  const [form, setForm] = useState<HTMLFormElement | null>(null);
  const s = useSubmit(() => resetOnSave && form?.reset());
  const onSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    void s.send(action, formFields(e));
  };
  return (
    <form ref={setForm} method="post" action={action} aria-label={label} className={className} onSubmit={onSubmit} aria-busy={s.busy}>
      {hidden.map(([k, v]) => (
        <input key={k} type="hidden" name={k} value={v} />
      ))}
      {children}
      {s.error && (
        <p role="alert" className="text-sm text-destructive">
          <WriteError error={s.error} />
        </p>
      )}
      {s.confirm && <ConfirmDialog c={s.confirm} busy={s.busy} onClose={() => s.close()} onConfirm={(f) => void s.send(s.confirm!.action, f)} />}
    </form>
  );
}

/** The server's confirm step as a dialog: its words, the change, the release-words field when asked, then the same fields posted again. */
export function ConfirmDialog({ c, busy, onClose, onConfirm }: { c: ConfirmStep; busy: boolean; onClose: () => void; onConfirm: (fields: [string, string][]) => void }) {
  const [words, setWords] = useState(c.words ?? "");
  const hasReason = PostField.Reason in c.fields; // a stop control's confirm: the reason stays editable
  const [reason, setReason] = useState(c.fields[PostField.Reason] ?? "");
  const submit = () => {
    const fields = Object.entries(c.fields).filter(([k]) => k !== PostField.Reason);
    if (hasReason) fields.push([PostField.Reason, reason]);
    if (c.release) fields.push([PostField.Words, words]);
    onConfirm(fields);
  };
  const changes = c.changes ?? [];
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{c.title}</DialogTitle>
          <DialogDescription>{c.text}</DialogDescription>
        </DialogHeader>
        {changes.length > 0 && (
          <table className="w-full text-sm" aria-label={WriteText.Changes}>
            <thead>
              <tr>
                {WriteText.Col.map((h) => (
                  <th key={h} scope="col" className="px-2 py-1 text-left font-medium text-muted-foreground">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {changes.map((ch, i) => (
                <tr key={i}>
                  <th scope="row" className="px-2 py-1 text-left font-normal">
                    {ch.Name} {ch.Key && ch.Key !== ch.Name && <code>{ch.Key}</code>}
                  </th>
                  <td className="px-2 py-1">
                    <code>{ch.Old}</code>
                  </td>
                  <td className="px-2 py-1">
                    <code>{ch.New}</code>
                  </td>
                  <td className="px-2 py-1">{ch.Effect}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        {c.release && (
          <div className="space-y-1 text-sm">
            <label htmlFor="c-words">{WriteText.Words(c.release)}</label>
            <span id="c-words-h" className="block text-xs text-muted-foreground">
              {WriteText.WordsHelp}
            </span>
            <input id="c-words" value={words} onChange={(e) => setWords(e.target.value)} autoComplete="off" spellCheck={false} aria-describedby="c-words-h" aria-invalid={c.error ? true : undefined} className="w-full rounded border bg-background px-2 py-1" />
          </div>
        )}
        {hasReason && (
          <div className="space-y-1 text-sm">
            <label htmlFor="c-reason">{WriteText.Reason}</label>
            <span id="c-reason-h" className="block text-xs text-muted-foreground">
              {WriteText.ReasonHelp(REASON_MAX)}
            </span>
            <input id="c-reason" value={reason} maxLength={REASON_MAX} onChange={(e) => setReason(e.target.value)} aria-describedby="c-reason-h" className="w-full rounded border bg-background px-2 py-1" />
          </div>
        )}
        {c.error && (
          <p role="alert" className="text-sm text-destructive">
            {c.error}
          </p>
        )}
        <DialogFooter>
          <Button variant={ButtonVariant.Outline} onClick={onClose}>
            {c.stale ? WriteText.Back : WriteText.Cancel}
          </Button>
          {!c.stale && (
            <Button onClick={submit} disabled={busy} className={cn(c.danger && "bg-destructive text-white")}>
              {c.title.replace(/\?$/, "")}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
