import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { toast } from "sonner";

import { fetchPage, type Envelope, type PageResult } from "../api.ts";
import { APP_NAME, GO_RESTART_EVENT, KIT_QUERY, LOGIN_PATH, loginHref, MAIN_ID, REFRESH_QUERY } from "../constants.ts";
import { HTTP } from "../lib/submit.ts";
import { Login } from "../screens/login/Login.tsx";
import { withQuery } from "../lib/query.ts";
import { Kit } from "../Kit.tsx";
import { currentHref, navigate, onDocumentClick, useHref } from "../router.ts";
import { Fallback } from "../screens/Fallback.tsx";
import { forkPageOf, liveKinds, screens } from "../screens/registry.ts";
import { pageHref } from "../screens/flow/FlowPage.tsx";
import { useLiveRefetch } from "./useLiveRefetch.ts";
import { Sidebar } from "./Sidebar.tsx";
import { isTheme, setTheme } from "../theme.ts";
import { TopBar } from "./TopBar.tsx";
import { Filters } from "../components/Filters.tsx";
import { AlertBanner } from "../components/Alerts.tsx";
import { HaltBanner } from "../components/Control.tsx";
import { Alert, AlertDescription, AlertTitle, Button, Skeleton, Toaster } from "@/ui";
import { WritesContext, type Writes } from "../lib/writes.tsx";
import { AlertVariant } from "@/ui/constants";

const HTTP_OK = 200;

/** A fork page's frame without the frame page's filters and usage note: they act on that page, not on the fork page. */
function forkDerived({ filters: _f, shell, ...rest }: Envelope["derived"]): Envelope["derived"] {
  return shell ? { ...rest, shell: { ...shell, usage_note: "" } } : rest;
}

type State = { loading: true; result?: PageResult } | { loading: false; result: PageResult };

/** The app: the login page (HM-182, no page JSON), else the console's frame. */
export function AppShell({ fetchImpl }: { fetchImpl?: typeof fetch }) {
  const href = useHref();
  return href.split("?")[0] === LOGIN_PATH ? <Login fetchImpl={fetchImpl} /> : <ConsoleShell fetchImpl={fetchImpl} />;
}

/** The console's frame: loads the page JSON of the current address and renders the screen for its kind. */
function ConsoleShell({ fetchImpl }: { fetchImpl?: typeof fetch }) {
  const href = pageHref(useHref()); // HM-162: the flow's selection in the address is not a new page
  const fork = forkPageOf(href);
  // the address whose page JSON is read: the frame's page on a fork page (the flow's selection changes nothing here)
  const target = fork ? fork.frame(href) : href;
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
      if (!result.ok && result.status === HTTP.Unauthorized) {
        navigate(loginHref(currentHref()), true); // HM-182: the session ended; the login page comes back here
        return;
      }
      if (result.ok && result.href !== target && !forkPageOf(currentHref())) {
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
    void load(target);
  }, [href, target, load]);

  // Dev mode: the Go server restarted after a change; read the page again (production builds drop this).
  useEffect(() => {
    const hot = import.meta.hot;
    if (!hot) return;
    const again = () => void load(target);
    hot.on(GO_RESTART_EVENT, again);
    return () => hot.off(GO_RESTART_EVENT, again);
  }, [target, load]);

  useEffect(() => {
    document.addEventListener("click", onDocumentClick);
    return () => document.removeEventListener("click", onDocumentClick);
  }, []);

  const result = state.result;
  const frameEnv = result?.ok ? result.envelope : undefined;
  // a fork page names itself after its frame (h1 and the breadcrumb's last step); a frame that failed (404) draws the fork page's Missing line under the frame
  const forkOn = !!fork && result?.ok === true && result.status === HTTP_OK;
  const env = useMemo(
    () =>
      forkOn && frameEnv && fork
        ? {
            ...frameEnv,
            title: `${frameEnv.title} · ${fork.title}`,
            crumbs: [...(frameEnv.crumbs ?? []), { Label: fork.title, Href: href }],
            derived: forkDerived(frameEnv.derived),
          }
        : frameEnv,
    [forkOn, frameEnv, fork, href],
  );

  useEffect(() => {
    if (state.loading || !env) return;
    document.title = env.title ? `${env.title} · ${APP_NAME}` : APP_NAME;
    if (focused.current === href) return; // the same address again (a refetch): leave focus where it is
    if (focused.current !== null) heading.current?.focus(); // after a navigation, focus the new page's heading
    focused.current = href;
  }, [state.loading, env, href]);

  // The overview screens stay current; never with refresh=1, which forces a rebuild and only the Reload button sends.
  const refetch = useCallback(() => void load(withQuery(target, { [REFRESH_QUERY.Name]: null }), true), [target, load]);
  useLiveRefetch(!!env && liveKinds.has(env.kind), refetch);
  // HM-155: the factory's theme setting wins and is kept for the next start; "browser" leaves the stored choice
  const theme = env?.nav.theme ?? null;
  useEffect(() => {
    if (isTheme(theme)) setTheme(theme);
  }, [theme]);

  // A console post's answer (lib/writes.tsx): a save shows its flash and reads the page again, or opens the target; a
  // page sent back with errors takes the current one's place.
  const writes = useMemo<Writes>(
    () => ({
      csrf: env?.csrf ?? "",
      fetchImpl,
      saved: (location, flash, bad) => {
        if (flash) (bad ? toast.error : toast.success)(flash);
        const target = location.split("#")[0] || href;
        if (target === href) void load(href, true);
        else navigate(location);
      },
      replace: (page) => setState({ loading: false, result: { ok: true, status: 200, envelope: page, href } }),
    }),
    [env?.csrf, fetchImpl, href, load],
  );

  const showKit = new URLSearchParams(href.split("?")[1] ?? "").get(KIT_QUERY.Name) === KIT_QUERY.On;
  const Screen = env ? screens[env.kind] : undefined;

  return (
    <WritesContext.Provider value={writes}>
      <div className="flex min-h-screen bg-[var(--page)] text-foreground">
        <a href={`#${MAIN_ID}`} className="sr-only focus:not-sr-only focus:absolute focus:p-2">
          Skip to content
        </a>
        {env && <Sidebar env={env} />}
        <div className="flex-1 min-w-0">
          {env && <TopBar env={env} headingRef={heading} onReload={() => env.derived.shell && void load(env.derived.shell.reload)} />}
          <main id={MAIN_ID} className="px-4 py-3 space-y-3" aria-busy={state.loading}>
            {env && <HaltBanner env={env} />}
            {env && <AlertBanner env={env} />}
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
            {env && (fork ? forkOn ? <fork.Screen href={href} /> : <fork.Missing href={href} /> : Screen ? <Screen env={env} /> : <Fallback env={env} href={href} />)}
            {showKit && <Kit />}
          </main>
        </div>
        <Toaster />
      </div>
    </WritesContext.Provider>
  );
}
