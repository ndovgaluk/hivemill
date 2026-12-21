import { useEffect } from "react";

import { REFRESH_MS } from "../constants.ts";

const TYPING = new Set(["INPUT", "TEXTAREA", "SELECT"]);
const VISIBLE: DocumentVisibilityState = "visible";

/** True while focus is in a field the user may be typing in. */
function typing(): boolean {
  const el = document.activeElement as HTMLElement | null;
  return !!el && (TYPING.has(el.tagName) || el.isContentEditable);
}

/** Calls refetch every REFRESH_MS while on, the tab visible and nobody typing. */
export function useLiveRefetch(on: boolean, refetch: () => void) {
  useEffect(() => {
    if (!on) return;
    const id = window.setInterval(() => {
      if (document.visibilityState === VISIBLE && !typing()) refetch();
    }, REFRESH_MS);
    return () => window.clearInterval(id);
  }, [on, refetch]);
}
