import { useSyncExternalStore } from "react";

import { CLASSIC_QUERY } from "./constants.ts";

const CHANGE = "fork:navigate";

export function currentHref(): string {
  return location.pathname + location.search;
}

function subscribe(cb: () => void): () => void {
  addEventListener("popstate", cb);
  addEventListener(CHANGE, cb);
  return () => {
    removeEventListener("popstate", cb);
    removeEventListener(CHANGE, cb);
  };
}

/** The current path and query, re-rendered on navigation and on back or forward. */
export function useHref(): string {
  return useSyncExternalStore(subscribe, currentHref);
}

export function navigate(href: string, replace = false): void {
  if (href === currentHref()) return;
  if (replace) history.replaceState(null, "", href);
  else history.pushState(null, "", href);
  dispatchEvent(new Event(CHANGE));
}

/** The href an in-app link click should open, or null to let the browser handle it. */
export function appLinkHref(e: MouseEvent): string | null {
  if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return null;
  const a = (e.target as Element | null)?.closest?.("a");
  if (!a || a.hasAttribute("download") || (a.target && a.target !== "_self")) return null;
  const url = new URL(a.href, location.href);
  if (url.origin !== location.origin || url.searchParams.get(CLASSIC_QUERY.Name) === CLASSIC_QUERY.On) return null;
  if (url.pathname === location.pathname && url.search === location.search && url.hash) return null; // an anchor on the page
  return url.pathname + url.search;
}

/** Click handler for the document: same-origin links navigate inside the app. */
export function onDocumentClick(e: MouseEvent): void {
  const href = appLinkHref(e);
  if (href === null) return;
  e.preventDefault();
  navigate(href);
}
