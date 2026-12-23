import { PANEL } from "@/components/panel";
import { CheckIcon, CopyIcon } from "lucide-react";
import { useState, type MouseEvent, type ReactNode } from "react";

import { cn } from "@/lib/utils";
import { Badge } from "@/ui";
import { TableText, Tone, stateTone, type ToneName } from "./text.ts";
import { Ctl } from "@/lib/controls";

/** A screen's own heading block under the shell's top bar: a lede and actions. */
export function PageHeader({ lede, actions }: { lede?: ReactNode; actions?: ReactNode }) {
  if (!lede && !actions) return null;
  return (
    <div className="flex flex-wrap items-start justify-between gap-3">
      {lede && <p className="text-muted-foreground max-w-prose">{lede}</p>}
      {actions && <div className="flex gap-2">{actions}</div>}
    </div>
  );
}

/** A labelled box of facts (upstream's aside panels). */
export function InfoPanel({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section aria-label={title} className={cn(PANEL, "p-3 space-y-2")}>
      <h2 className="font-semibold">{title}</h2>
      {children}
    </section>
  );
}

const TONE_CLASS: Record<ToneName, string> = {
  [Tone.Ok]: "bg-green-600/15 text-green-700 dark:text-green-400",
  [Tone.Warn]: "bg-amber-500/15 text-amber-700 dark:text-amber-400",
  [Tone.Bad]: "bg-red-600/15 text-red-700 dark:text-red-400",
  [Tone.Muted]: "bg-muted text-muted-foreground",
  [Tone.You]: "bg-primary/15 text-primary",
  [Tone.Info]: "bg-sky-600/15 text-sky-700 dark:text-sky-300",
  [Tone.None]: "bg-secondary text-secondary-foreground",
};

/** HM-169: the one badge for a state. The server's tone wins; without one (or with "") the colour comes from
 *  STATE_TONE by the word itself. */
export function StateBadge({ tone, children }: { tone?: string; children: ReactNode }) {
  const t = tone || (typeof children === "string" ? stateTone(children) : Tone.None);
  const cls = TONE_CLASS[t as ToneName] ?? TONE_CLASS[Tone.None];
  return <Badge data-testid="state-badge" className={cn("border-transparent", cls)}>{children}</Badge>;
}

/** How long the copy button shows its check mark (main's copy.js). */
export const COPIED_MS = 1500;

/** Writes text to the clipboard: the Clipboard API, else a hidden textarea and execCommand (main's copy.js). */
export async function copyText(text: string): Promise<boolean> {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // denied: try the old way
    }
  }
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.setAttribute("readonly", "");
  ta.style.position = "fixed";
  ta.style.opacity = "0";
  document.body.appendChild(ta);
  ta.select();
  const ok = document.execCommand?.("copy") ?? false;
  ta.remove();
  return ok;
}

/** HM-171: TaskosaurDesk's key chip (src/shared/ui/KeyChip.tsx, app.css .key-chip) on the console's tokens: a small
 *  bordered mono label; hover lights the text and the border, copied turns it green. */
export const ID_CHIP = "id-chip";
const CHIP_CLS =
  "inline-flex items-center gap-1 whitespace-nowrap rounded-[5px] border border-border bg-foreground/[0.06] px-1.5 align-baseline font-mono text-[0.78rem] font-semibold leading-[1.6] text-muted-foreground hover:border-primary hover:text-foreground";
const CHIP_COPIED = "border-green-600 text-green-700 hover:border-green-600 hover:text-green-700 dark:text-green-400 dark:hover:text-green-400";
const CHIP_PART = cn(Ctl.NotLink, "rounded-[3px] focus-visible:outline-2 focus-visible:outline-ring");
const COPY_ICON_PX = 12;

/** A goal id, task id or Taskosaur key as one chip (HM-171). With href the id opens it (the app's router takes an
 *  in-app link; external opens a new tab) and the icon copies, both inside the chip; copy={false} draws the label alone,
 *  for an id inside a row that is itself the link (the sidebar). The copy click does not reach the row under it; the id's
 *  link click must, since the router listens on the document. */
export function IdChip({ id, href, external, copy = true }: { id: string; href?: string; external?: boolean; copy?: boolean }) {
  const [copied, setCopied] = useState(false);
  const doCopy = (e: MouseEvent) => {
    e.stopPropagation();
    void copyText(id).then((ok) => {
      if (!ok) return;
      setCopied(true);
      setTimeout(() => setCopied(false), COPIED_MS);
    });
  };
  return (
    <span data-testid={ID_CHIP} className={cn(CHIP_CLS, copied && CHIP_COPIED)}>
      {href ? (
        <a href={href} className={CHIP_PART} {...(external ? { target: "_blank", rel: "noopener noreferrer" } : {})}>
          {id}
        </a>
      ) : (
        <span>{id}</span>
      )}
      {copy && (
        <button type="button" onClick={doCopy} aria-label={`${TableText.Copy} ${id}`} className={cn(CHIP_PART, "inline-flex cursor-pointer")}>
          {copied ? <CheckIcon aria-label={TableText.Copied} size={COPY_ICON_PX} /> : <CopyIcon aria-hidden="true" size={COPY_ICON_PX} />}
        </button>
      )}
    </span>
  );
}

/** A value against a maximum, with the server's text and tone (upstream's meter rows). */
export function Meter({ label, value, max, text, tone = Tone.None }: { label: string; value: number; max: number; text: string; tone?: string }) {
  return (
    <div className="space-y-1">
      <div className="flex justify-between text-sm">
        <span>{label}</span>
        <span className="tabular-nums">{text}</span>
      </div>
      <meter aria-label={label} min={0} max={max} value={value} className={cn("w-full", TONE_CLASS[tone as ToneName])} />
    </div>
  );
}

export interface Chip {
  label: string;
  href: string;
  n?: number;
  on?: boolean;
  tone?: string;
}

/** Filter chips with counts (upstream's TaskChip): links, the current one marked. */
export function Chips({ chips, label }: { chips: Chip[] | null; label: string }) {
  if (!chips?.length) return null;
  return (
    <nav aria-label={label} className="flex flex-wrap gap-2">
      {chips.map((c) => (
        <a key={c.href} href={c.href} aria-current={c.on ? "true" : undefined} className={cn(Ctl.Pill, "text-sm", c.on && Ctl.PillOn)}>
          {c.label}
          {c.n != null && <> <span className="tabular-nums">{c.n}</span></>}
        </a>
      ))}
    </nav>
  );
}
