import { useCallback, useEffect, useRef, useState } from "react";

import { REFRESH_MS } from "../../constants.ts";
import { TSR_CHANGED_EVENT, TsrApi, TsrQuery, type TsrList } from "./types.ts";

export interface TsrListLoad {
  list: TsrList | null;
  /** The list address itself failed (not a Taskosaur error: those come inside the list). */
  failed: boolean;
  reload: (refresh?: boolean) => void;
}

/**
 * The goal's Taskosaur list (HM-158), kept current by the change stream (HM-159): a changed event with another version
 * reads it again. While the stream is down it is read every REFRESH_MS; while the tab is hidden the stream is closed.
 * hold(): true while the owner types a key, so no read replaces what they look at.
 */
export function useTsrList(goal: string, hold: () => boolean): TsrListLoad {
  const [list, setList] = useState<TsrList | null>(null);
  const [failed, setFailed] = useState(false);
  const shown = useRef<number | null>(null);
  const holdRef = useRef(hold);
  holdRef.current = hold;

  const reload = useCallback(
    (refresh = false) => {
      if (holdRef.current()) return;
      const q = new URLSearchParams({ [TsrQuery.Goal]: goal, ...(refresh ? { [TsrQuery.Refresh]: TsrQuery.RefreshOn } : {}) });
      fetch(`${TsrApi.Goal}?${q}`, { credentials: "same-origin" })
        .then((r) => (r.ok ? (r.json() as Promise<TsrList>) : Promise.reject(new Error(String(r.status)))))
        .then(
          (l) => {
            shown.current = l.version;
            setList(l);
            setFailed(false);
          },
          () => setFailed(true),
        );
    },
    [goal],
  );

  useEffect(() => {
    let es: EventSource | null = null;
    let poll: ReturnType<typeof setInterval> | null = null;
    const stopPoll = () => {
      if (poll) clearInterval(poll);
      poll = null;
    };
    const open = () => {
      if (es || typeof EventSource === "undefined") return;
      es = new EventSource(`${TsrApi.Events}?${new URLSearchParams({ [TsrQuery.Goal]: goal })}`);
      es.addEventListener(TSR_CHANGED_EVENT, (e) => {
        stopPoll();
        const v = (JSON.parse((e as MessageEvent<string>).data) as { version?: number }).version;
        if (v !== shown.current) reload();
      });
      es.onerror = () => {
        poll ??= setInterval(() => !document.hidden && reload(), REFRESH_MS);
      };
    };
    const close = () => {
      es?.close();
      es = null;
      stopPoll();
    };
    const onVisible = () => {
      if (document.hidden) return close();
      reload();
      open();
    };
    reload();
    open();
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      document.removeEventListener("visibilitychange", onVisible);
      close();
    };
  }, [goal, reload]);

  return { list, failed, reload };
}
