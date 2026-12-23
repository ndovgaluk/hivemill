import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { zip } from "../work/common.tsx";
import { btnCls, Note, Section, type SetProps } from "./parts.tsx";
import { SearchText as T } from "./text.ts";
import { SetTab } from "./types.ts";

/** /settings/search (settings.html "search"): the settings index matched against the query. */
export function Search({ c, x }: SetProps) {
  const s = c.Search;
  if (!s) return null;
  const hits = s.Hits ?? [];
  const limits = x.tabs.find((t) => t.id === SetTab.Limits)?.href;
  return (
    <Section id="srch-h" title={s.Query ? T.Matching(s.Query) : T.Title}>
      {s.TooLong ? (
        <p role="alert" className="text-destructive">
          {T.TooLong}
        </p>
      ) : !s.Query ? (
        <Note>{T.Intro(s.Total)}</Note>
      ) : !hits.length ? (
        <div role="status" className={cn(PANEL, "space-y-2 p-3")}>
          <b>{T.NoHit(s.Query)}</b>
          <p>{T.NoHitText}</p>
          <a className={btnCls} href={limits}>
            {T.Back}
          </a>
        </div>
      ) : (
        <>
          <p role="status" className="text-sm text-muted-foreground">
            {T.Count(hits.length, s.Total)}
          </p>
          <ol className="divide-y">
            {zip(hits, x.hit_hrefs, T.Title).map(({ a: h, b: href }) => (
              <li key={h.Href} className="flex flex-wrap justify-between gap-2 py-2">
                <div>
                  <a href={href}>{h.Label}</a>
                  {h.Key && h.Key !== h.Label && (
                    <>
                      {" "}
                      <code>{h.Key}</code>
                    </>
                  )}
                  {h.Help && <span className="block text-xs text-muted-foreground">{h.Help}</span>}
                </div>
                <span className="text-xs text-muted-foreground">
                  {h.Page}
                  {h.Section !== h.Label && ` · ${h.Section}`}
                </span>
              </li>
            ))}
          </ol>
        </>
      )}
    </Section>
  );
}
