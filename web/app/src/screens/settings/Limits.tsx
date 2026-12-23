import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { FRow, KeyEdit, muted, Note, Panels, type SetProps } from "./parts.tsx";
import { FrameText as F, LimitsText as T } from "./text.ts";
import { SetLink, Src } from "./types.ts";

/** /settings/limits (settings.html "limits"): the groups of settings. A group form saves its routine rows together; a
 *  reserved row (money, models, guards) has its own control that saves it alone (HM-167). */
export function Limits({ c, x, signed }: SetProps) {
  const groups = c.Groups ?? [];
  return (
    <Panels>
      <Note>
        <a href={x.links[SetLink.Usage]}>{T.UsageLink}</a>
        {T.UsageTail}
      </Note>
      <nav aria-label={F.Groups} className="flex flex-wrap gap-3 text-sm">
        <span className="text-muted-foreground">{F.JumpTo}</span>
        {groups.map((g) => (
          <a key={g.ID} href={`#lim-${g.ID}`}>
            {g.Name}
          </a>
        ))}
      </nav>
      {groups.map((g, gi) => {
        return (
          <section key={g.ID} aria-labelledby={`lim-${g.ID}`} className={cn(PANEL, "space-y-2 p-3")}>
            <h2 id={`lim-${g.ID}`} className="font-semibold">
              {g.Name}
            </h2>
            {g.Reserved && <Note>{T.ReservedNote}</Note>}
            <div>
              {g.Rows.map((r, ri) => {
                const editor = x.editor_hrefs[gi]?.[ri];
                return (
                  <div key={r.Key} id={`set-${r.Key}`}>
                    <FRow
                      id={`f-${r.Key}`}
                      name={r.Name}
                      edit={false}
                      helpId={`h-${r.Key}`}
                      help={
                        (r.Help || editor) && (
                          <>
                            {r.Help}
                            {editor && (
                              <>
                                {" "}
                                <a href={editor}>{r.EditorLabel}</a>
                              </>
                            )}
                          </>
                        )
                      }
                      ctl={
                        <>
                          <KeyEdit k={r.Key} label={r.Name} value={r.Value} shown={r.Shown} secret={r.Secret} isSet={r.Secret && r.Shown === F.Set} changed={r.Changed} help={!!r.Help} />
                          {signed && r.Unit && <span className={muted}>{r.Unit === Src.Dollar ? F.Usd : r.Unit}</span>}
                          {r.Changed ? (
                            <span title={F.DefaultTitle(r.Default)} className="rounded border border-primary px-1 text-xs text-primary">
                              {F.Set}
                            </span>
                          ) : (
                            <span className="rounded border px-1 text-xs text-muted-foreground">{F.Default}</span>
                          )}
                        </>
                      }
                      err={r.Err}
                      errId={`e-${r.Key}`}
                      extra={r.Why ? <p className="text-xs text-muted-foreground md:col-span-2">{r.Why}</p> : undefined}
                    />
                  </div>
                );
              })}
            </div>
          </section>
        );
      })}
    </Panels>
  );
}
