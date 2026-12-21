import { useCallback, useEffect, useRef, useState } from "react";

import { fetchPage, type PageResult } from "../api.ts";
import { APP_NAME, GO_RESTART_EVENT, KIT_QUERY, MAIN_ID, REFRESH_QUERY } from "../constants.ts";
import { withQuery } from "../lib/query.ts";
import { Kit } from "../Kit.tsx";
import { navigate, onDocumentClick, useHref } from "../router.ts";
import { Fallback } from "../screens/Fallback.tsx";
import { liveKinds, screens } from "../screens/registry.ts";
import { useLiveRefetch } from "./useLiveRefetch.ts";
import { Sidebar } from "./Sidebar.tsx";
import { TopBar } from "./TopBar.tsx";
import { Filters } from "../components/Filters.tsx";
import { Alert, AlertDescription, AlertTitle, Button, Skeleton } from "@/ui";
import { AlertVariant } from "@/ui/constants";

type State = { loading: true; result?: PageResult } | { loading: false; result: PageResult };

/** The console's frame: loads the page JSON of the current address and renders the screen for its kind. */
export function AppShell({ fetchImpl }: { fetchImpl?: typeof fetch }) {
  const href = useHref();
  const [state, setState] = useState<State>({ loading: true });
  const latest = useRef(0);
  const redirected = useRef<string | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const focused = useRef<string | null>(null);

  /** quiet: a background refetch, which shows no loading state and leaves focus alone. */
  const load = useCallback(
    async (target: string, quiet = false) => {
      const id = ++latest.current;
      if (!quiet) setState((s) => ({ loading: true, result: s.result }));
      const result = await fetchPage(target, fetchImpl);
      if (id !== latest.current) return; // a newer navigation won
      if (result.ok && result.href !== target) {
        redirected.current = result.href; // the server redirected: show its address without loading it again
        navigate(result.href, true);
      }
      if (quiet && !result.ok) return; // keep the screen; the next tick or the user's reload tries again
      setState({ loading: false, result });
    },
    [href, fetchImpl],
  );

  useEffect(() => {
    if (redirected.current === href) {
      redirected.current = null;
      return;
    }
    void load(href);
  }, [href, load]);

  // Dev mode: the Go server restarted after a change; read the page again (production builds drop this).
  useEffect(() => {
    const hot = import.meta.hot;
    if (!hot) return;
    const again = () => void load(href);
    hot.on(GO_RESTART_EVENT, again);
    return () => hot.off(GO_RESTART_EVENT, again);
  }, [href, load]);

  useEffect(() => {
    document.addEventListener("click", onDocumentClick);
    return () => document.removeEventListener("click", onDocumentClick);
  }, []);

  const result = state.result;
  const env = result?.ok ? result.envelope : undefined;

  useEffect(() => {
    if (state.loading || !env) return;
    document.title = env.title ? `${env.title} · ${APP_NAME}` : APP_NAME;
    if (focused.current === href) return; // the same address again (a refetch): leave focus where it is
    if (focused.current !== null) heading.current?.focus(); // after a navigation, focus the new page's heading
    focused.current = href;
  }, [state.loading, env, href]);

  // The overview screens stay current; never with refresh=1, which forces a rebuild and only the Reload button sends.
  const refetch = useCallback(() => void load(withQuery(href, { [REFRESH_QUERY.Name]: null }), true), [href, load]);
  useLiveRefetch(!!env && liveKinds.has(env.kind), refetch);

  const showKit = new URLSearchParams(href.split("?")[1] ?? "").get(KIT_QUERY.Name) === KIT_QUERY.On;
  const Screen = env ? screens[env.kind] : undefined;

  return (
    <div className="flex min-h-screen bg-background text-foreground">
      <a href={`#${MAIN_ID}`} className="sr-only focus:not-sr-only focus:absolute focus:p-2">
        Skip to content
      </a>
      {env && <Sidebar env={env} />}
      <div className="flex-1 min-w-0">
        {env && <TopBar env={env} headingRef={heading} onReload={() => env.derived.shell && void load(env.derived.shell.reload)} />}
        <main id={MAIN_ID} className="p-6 space-y-4" aria-busy={state.loading}>
          {env?.derived.shell?.usage_note && (
            <Alert>
              <AlertDescription>{env.derived.shell.usage_note}</AlertDescription>
            </Alert>
          )}
          {env?.derived.filters && <Filters key={href} f={env.derived.filters} />}
          {env?.derived.filters?.range_note && <p className="text-sm text-muted-foreground">{env.derived.filters.range_note}</p>}
          {typeof env?.page.RangeErr === "string" && env.page.RangeErr && (
            <Alert variant={AlertVariant.Destructive}>
              <AlertDescription>{env.page.RangeErr}</AlertDescription>
            </Alert>
          )}
          {state.loading && !env && <Skeleton className="h-40 w-full" aria-label="Loading" />}
          {result && !result.ok && (
            <Alert variant={AlertVariant.Destructive} role="alert">
              <AlertTitle>The page did not load</AlertTitle>
              <AlertDescription>
                {result.message}
                <Button size="sm" onClick={() => void load(href)}>
                  Retry
                </Button>
              </AlertDescription>
            </Alert>
          )}
          {env && (Screen ? <Screen env={env} /> : <Fallback env={env} href={href} />)}
          {showKit && <Kit />}
        </main>
      </div>
    </div>
  );
}
