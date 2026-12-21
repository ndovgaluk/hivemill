import { CLASSIC_QUERY } from "../constants.ts";
import type { ScreenProps } from "./registry.ts";

export function classicHref(href: string): string {
  const u = new URL(href, location.origin);
  u.searchParams.set(CLASSIC_QUERY.Name, CLASSIC_QUERY.On);
  return u.pathname + u.search;
}

/** A page kind with no React screen yet: say so and link upstream's page. */
export function Fallback({ env, href }: ScreenProps & { href: string }) {
  return (
    <section className="space-y-2">
      <p className="text-muted-foreground">This page has no screen in the new console yet.</p>
      <a className="underline" href={classicHref(href)}>
        Open {env.title || "the page"} in the classic console
      </a>
    </section>
  );
}
