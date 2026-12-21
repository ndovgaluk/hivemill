import { useState, type ReactNode } from "react";

import { cn } from "@/lib/utils";
import { Badge, Button } from "@/ui";
import { ButtonVariant } from "@/ui/constants";
import { TableText, Tone, type ToneName } from "./text.ts";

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
    <section aria-label={title} className="rounded-md border p-4 space-y-2">
      <h2 className="text-sm font-semibold">{title}</h2>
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
  [Tone.None]: "bg-secondary text-secondary-foreground",
};

/** A state word in the server's tone (ok, warn, bad); an unknown tone is plain. */
export function StatusBadge({ tone, children }: { tone: string; children: ReactNode }) {
  const cls = TONE_CLASS[tone as ToneName] ?? TONE_CLASS[Tone.None];
  return <Badge className={cn("border-transparent", cls)}>{children}</Badge>;
}

/** A task key that links to its page and copies itself. */
export function KeyChip({ text, href }: { text: string; href?: string }) {
  const [copied, setCopied] = useState(false);
  const copy = () => {
    void navigator.clipboard?.writeText(text).then(() => setCopied(true));
  };
  return (
    <span className="inline-flex items-center gap-1 font-mono text-xs">
      {href ? <a href={href}>{text}</a> : text}
      <Button size="sm" variant={ButtonVariant.Ghost} onClick={copy} aria-label={`${TableText.Copy} ${text}`}>
        {copied ? TableText.Copied : TableText.Copy}
      </Button>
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
        <a key={c.href} href={c.href} aria-current={c.on ? "true" : undefined} className={cn("rounded-full border px-3 py-1 text-sm", c.on && "bg-primary text-primary-foreground")}>
          {c.label}
          {c.n != null && <> <span className="tabular-nums">{c.n}</span></>}
        </a>
      ))}
    </nav>
  );
}
