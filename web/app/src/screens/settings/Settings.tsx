import { useLayoutEffect, useMemo, useRef, useState, type ComponentType } from "react";

import type { ScreenProps } from "../registry.ts";
import { derivedOf, pageOf } from "../work/common.tsx";
import { Agents } from "./Agents.tsx";
import { Audit } from "./Audit.tsx";
import { Fork } from "./Fork.tsx";
import { Files } from "./Files.tsx";
import { Builtin } from "./Builtin.tsx";
import { Users } from "./Users.tsx";
import { Account } from "./Account.tsx";
import { Guardrails } from "./Guardrails.tsx";
import { Keys } from "./Keys.tsx";
import { filterPage, LIVE_Q, matchSettings } from "./liveSearch.ts";
import { Limits } from "./Limits.tsx";
import { Machines } from "./Machines.tsx";
import { Mcp } from "./Mcp.tsx";
import { Models } from "./Models.tsx";
import { Notifications } from "./Notifications.tsx";
import { btnCls, inputCls, muted, SetActionsContext, SetForm, type SetProps } from "./parts.tsx";
import { Projects } from "./Projects.tsx";
import { Review } from "./Review.tsx";
import { Search } from "./Search.tsx";
import { Skills } from "./Skills.tsx";
import { FrameText as T } from "./text.ts";
import { SetAction, SetLink, SetTab, PFILTER, SETTINGS_DERIVED, SETTINGS_PAGE, type ConsoleView, type SettingsDerived } from "./types.ts";
import { Ctl } from "@/lib/controls";
import { SignInNote } from "../../components/SignInNote.tsx";

const pages: Record<string, ComponentType<SetProps>> = {
  [SetTab.Limits]: Limits,
  [SetTab.Projects]: Projects,
  [SetTab.Agents]: Agents,
  [SetTab.Models]: Models,
  [SetTab.Review]: Review,
  [SetTab.Machines]: Machines,
  [SetTab.Skills]: Skills,
  [SetTab.Mcp]: Mcp,
  [SetTab.Search]: Search,
  [SetTab.Audit]: Audit,
  [SetTab.Guardrails]: Guardrails,
  [SetTab.Keys]: Keys,
  [SetTab.Notifications]: Notifications,
  [SetTab.Fork]: Fork,
  [SetTab.Files]: Files,
  [SetTab.Builtin]: Builtin,
  [SetTab.Users]: Users,
};

/** The path of a tab link, without its query. */
const pathOf = (href: string) => href.split("?")[0]!.split("#")[0]!;

/** href with the live search set (or removed when q is empty). */
function withQ(href: string, q: string): string {
  const u = new URL(href, window.location.origin);
  if (q) u.searchParams.set(LIVE_Q, q);
  else u.searchParams.delete(LIVE_Q);
  return u.pathname + u.search;
}

/** Every /settings page (settings.html): the frame with the categories, the account, the search field and the flash, then the page by its tab. */
const NO_ACTIONS: Record<string, string> = {};

export function Settings({ env }: ScreenProps) {
  const c = pageOf<ConsoleView>(env, SETTINGS_PAGE);
  const x = derivedOf<SettingsDerived>(env, SETTINGS_DERIVED);
  const [q, setQ] = useState(() => new URLSearchParams(window.location.search).get(LIVE_Q) ?? "");
  const pageRef = useRef<HTMLDivElement>(null);
  const setLive = (v: string) => {
    setQ(v);
    window.history.replaceState(window.history.state, "", withQ(window.location.pathname + window.location.search, v) + window.location.hash);
  };
  const pf = pageOf<string>(env, PFILTER) ?? "";
  const hits = useMemo(() => matchSettings(x?.index ?? [], q), [x?.index, q]);
  const hitPaths = useMemo(() => new Set(hits.map((h) => h.path)), [hits]);
  const herePath = pathOf(x?.tabs.find((t) => t.current)?.href ?? "");
  const here = useMemo(() => hits.filter((h) => h.path === herePath), [hits, herePath]);
  useLayoutEffect(() => (pageRef.current && q && here.length ? filterPage(pageRef.current, here) : undefined), [q, here, env]);
  if (!c || !x) return null;
  const signed = env.signed && c.Signed;
  const Page = pages[c.Tab];
  const errs = c.Errs ?? [];
  return (
    <div className="space-y-3">
      <div className="space-y-3">
        {pf && <p className={muted}>{T.PFilter(pf)}</p>}
        {/* the categories as tabs, wrapping onto more rows; the live search sits at the end of the row */}
        <div className="flex flex-wrap items-end gap-x-3 gap-y-2 border-b border-border">
          <nav aria-label={T.CategoriesNav} className="flex flex-wrap gap-1">
            {x.tabs.map((t) => {
              const path = pathOf(t.href);
              const hit = q !== "" && hitPaths.has(path);
              return (
                <a
                  key={t.id}
                  href={q ? withQ(t.href, q) : t.href}
                  aria-current={t.current ? "page" : undefined}
                  data-hit={hit || undefined}
                  className={`-mb-px rounded-t-md border px-3.5 py-2 text-sm no-underline transition-colors ${
                    t.current
                      ? `border-border border-t-2 border-b-[var(--page)] font-semibold ${hit ? "border-t-sky-400 bg-sky-900 text-sky-50" : "border-t-primary bg-[var(--page)] text-foreground"}`
                      : hit
                        ? "border-sky-700 bg-sky-900 text-sky-100 hover:bg-sky-800"
                        : "border-border bg-muted text-muted-foreground hover:bg-accent hover:text-foreground"
                  }`}
                >
                  {t.label}
                </a>
              );
            })}
          </nav>
          <input
            type="search"
            aria-label={T.Search}
            placeholder={T.Search}
            title={T.SearchHelp}
            value={q}
            onChange={(e) => setLive(e.target.value)}
            maxLength={100}
            autoComplete="off"
            spellCheck={false}
            className={`${inputCls} mb-1 ml-auto w-56`}
          />
        </div>
        {!env.open && (
          <div className="flex flex-wrap items-start gap-3">
            <details className="rounded border px-1 py-0.5">
              <summary className={Ctl.Disclosure}>{signed ? T.SignedSummary : T.OutSummary}</summary>
              <div className="space-y-2 px-2 py-2 text-sm">
                {signed ? (
                  <>
                    <p>{T.SignedText}</p>
                    <SetForm signed action={x.actions[SetAction.Logout]}>
                      <button type="submit" className={btnCls}>
                        {T.SignOut}
                      </button>
                    </SetForm>
                    {env.user && x.actions[SetAction.Account] && <Account action={x.actions[SetAction.Account]} remembered={env.user.remembered} />}
                  </>
                ) : (
                  <>
                    <p>
                      <SignInNote text={T.OutText} />
                    </p>
                    <p>
                      {T.Recover}
                      <code>{T.LoginCmd}</code>
                      {T.OutTail}
                    </p>
                  </>
                )}
              </div>
            </details>
          </div>
        )}
        {c.Tab === SetTab.Models && (
          <p className={muted}>
            {T.ModelsNote}
            <a href={x.links[SetLink.Agents]}>{T.Agents}</a>.
          </p>
        )}
      </div>
      {c.Saved && (
        <p role="status" className="rounded border border-green-600 p-2">
          {c.Saved}
        </p>
      )}
      {errs.length > 0 && (
        <div role="alert" className="rounded border border-destructive p-2">
          <p>{T.Fix(!!c.Saved, errs.length)}</p>
          <ul className="list-disc pl-5">
            {errs.map((e) => (
              <li key={e.Key}>
                <a href={`#f-${e.Key}`}>
                  {e.Name}: {e.Err}
                </a>
              </li>
            ))}
          </ul>
        </div>
      )}
      {q && here.length === 0 && c.Tab !== SetTab.Search ? (
        <p role="status" className={muted}>
          {T.NoHitHere(q)}
        </p>
      ) : (
        <div ref={pageRef} className="@container">
          <SetActionsContext.Provider value={signed ? x.actions : NO_ACTIONS}>{Page && <Page c={c} x={x} signed={signed} tz={env.tz_offset_min} />}</SetActionsContext.Provider>
        </div>
      )}
    </div>
  );
}
