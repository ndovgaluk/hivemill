import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import type { Envelope } from "../../api.ts";
import { Chips } from "../../components/pieces.tsx";
import { WorkText } from "./text.ts";
import type { Clock } from "./TaskTable.tsx";
import type { TaskChip } from "./types.ts";

export function clockOf(env: Envelope): Clock {
  return { now: env.now, tz: env.tz_offset_min };
}

/** A page value by its key, as the screen's type (the envelope's page is upstream's obsPage). */
export function pageOf<T>(env: Envelope, key: string): T | undefined {
  return env.page[key] as T | undefined;
}

export function derivedOf<T>(env: Envelope, key: string): T | undefined {
  return env.derived[key] as T | undefined;
}

/** Upstream's status chips (TaskChip): label and count, the current one marked. */
export function StatusChips({ chips, label }: { chips: TaskChip[] | null; label: string }) {
  return <Chips label={label} chips={(chips ?? []).map((c) => ({ label: c.Label, href: c.Href, n: c.N, on: c.On, tone: c.Tone }))} />;
}

/** work.html's empty-box with the setup guide link. */
export function EmptyBox({ title, body }: { title: string; body: string }) {
  return (
    <div role="status" className={cn(PANEL, "p-3 space-y-2")}>
      <b>{title}</b>
      <p>{body}</p>
      <a href={WorkText.SetupGuideHref} rel="noreferrer">
        {WorkText.SetupGuide}
      </a>
    </div>
  );
}

/** A panel with a heading and its count (work.html's .panel .ph). */
export function Panel({ id, title, n, extra, children }: { id: string; title: string; n: string | number; extra?: React.ReactNode; children: React.ReactNode }) {
  return (
    <section aria-labelledby={id} className={cn(PANEL, "p-3 space-y-2")}>
      <div className="flex items-baseline gap-2">
        <h2 id={id} className="font-semibold">
          {title}
        </h2>
        <span className="text-muted-foreground tabular-nums">{n}</span>
        {extra}
      </div>
      {children}
    </section>
  );
}

/** Pairs page rows with their derived extras; the server writes both from the same rows, so a mismatch is a bug. */
export function zip<A, B>(as: A[], bs: B[] | undefined, what: string): { a: A; b: B }[] {
  if (!bs || bs.length !== as.length) throw new Error(`derived ${what}: ${bs?.length ?? 0} extras for ${as.length} rows`);
  return as.map((a, i) => ({ a, b: bs[i] as B }));
}
