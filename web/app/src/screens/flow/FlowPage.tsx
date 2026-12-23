import { lazy, Suspense, useEffect, useRef } from "react";

import { Skeleton } from "@/ui";
import { FLOW_PAGE, FlowHost, Scope, UrlParam } from "../../flow/constants.ts";
import { targetOf } from "../../flow/useFlowData.ts";
import { withQuery } from "../../lib/query.ts";
import { navigate } from "../../router.ts";

/** HM-162: the flow sits on the task and goal pages (FlowSection); the old address only redirects there. */
export const FORK_FLOW_PATH = FLOW_PAGE;
export const FLOW_TITLE = "Flow";
export const FLOW_SECTION_ID = "flow";
const FLOW_HEADING_ID = "flow-h";
const HOME = "/";
const HOSTS: ReadonlySet<string> = new Set(Object.values(FlowHost));
/** What the flow writes into its page's address (selection.ts); the server's page does not read them. */
const NO_KEYS = Object.fromEntries(Object.values(UrlParam).map((k) => [k, null]));

const search = (href: string) => href.slice(href.indexOf("?") + 1 || href.length);

/** The address whose page JSON is read: on a flow host without the flow's own keys, so selecting never reloads it. */
export function pageHref(href: string): string {
  const q = new URLSearchParams(search(href));
  return HOSTS.has(href.split("?")[0] ?? href) && Object.values(UrlParam).some((k) => q.has(k)) ? withQuery(href, NO_KEYS) : href;
}

/** The task or goal page of an old flow address, with its whole query (the scope parameter, sel, tab, lens). */
function hostOf(href: string): string {
  const t = targetOf(search(href));
  return t ? `${FlowHost[t.scope]}?${search(href)}` : HOME;
}

/** The frame read for an old flow address: the same page JSON the redirect target reads. */
export const flowFrame = (href: string) => pageHref(hostOf(href));

/** /fork/flow: opens the task or goal page in place, so saved links keep working; a missing one shows its own 404. */
export function FlowRedirect({ href }: { href: string }) {
  useEffect(() => navigate(hostOf(href), true), [href]);
  return null;
}

// The debugger and React Flow load as their own chunk (flow.js), so no other page carries them.
const FlowApp = lazy(() => import("../../flow/App.tsx").then((m) => ({ default: m.App })));

/** main's flow_mount: the whole flow app under the page's head, at the content's full width. */
export function FlowSection({ scope, id }: { scope: Scope; id: string }) {
  const ref = useRef<HTMLElement>(null);
  // a link that selects in the flow (the session page's Flow link) lands on it; after the shell's heading focus,
  // which runs later in the same commit and would scroll back up
  useEffect(() => {
    if (!new URLSearchParams(location.search).has(UrlParam.Sel)) return;
    const t = setTimeout(() => ref.current?.scrollIntoView?.());
    return () => clearTimeout(t);
  }, []);
  return (
    <section ref={ref} id={FLOW_SECTION_ID} aria-labelledby={FLOW_HEADING_ID} className="space-y-2">
      <h2 id={FLOW_HEADING_ID} className="font-semibold">
        {FLOW_TITLE}
      </h2>
      <Suspense fallback={<Skeleton className="h-96 w-full" aria-label="Loading" />}>
        <FlowApp target={{ scope, id }} />
      </Suspense>
    </section>
  );
}
