import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import type { Envelope } from "../api.ts";

/** derived.pool of the Machines page (fork_pool.go): the workspace pool switch, cap and free clones per project. */
export const POOL_DERIVED = "pool";

export interface PoolDerived {
  on: boolean;
  cap: number;
  free: { project: string; count: number }[];
}

export const PoolText = {
  Title: "Workspace pool",
  Lede: (cap: number) => `Ended task clones kept for reuse, up to ${cap} free per project (fork_pool on).`,
  Empty: "No free clone in the pool yet.",
  Free: (n: number, cap: number) => `${n} of ${cap} free`,
} as const;

export function poolOf(env: Envelope): PoolDerived | undefined {
  return env.derived[POOL_DERIVED] as PoolDerived | undefined;
}

/** The "Workspace pool" card; nothing while the pool is off or the page has no derived.pool. */
export function PoolCard({ pool }: { pool?: PoolDerived }) {
  if (!pool?.on) return null;
  return (
    <section aria-labelledby="pool-h" className={cn(PANEL, "p-3 space-y-2")}>
      <h2 id="pool-h" className="font-semibold">
        {PoolText.Title}
      </h2>
      <p className="text-sm text-muted-foreground">{PoolText.Lede(pool.cap)}</p>
      {pool.free.length ? (
        <ul className="text-sm">
          {pool.free.map((f) => (
            <li key={f.project}>
              <code>{f.project}</code> {PoolText.Free(f.count, pool.cap)}
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-sm">{PoolText.Empty}</p>
      )}
    </section>
  );
}
