import { StateBadge } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { Fold, Pre } from "../task/parts.tsx";
import { btnCls, FRow, Note, Panels, SetForm, type SetProps, SetRowView, SrcMark, Toc } from "./parts.tsx";
import { AgentsText as T } from "./text.ts";
import { SetAction, Src, SetField } from "./types.ts";
import { Tone } from "../../components/text.ts";

/** /settings/agents (settings_agents.html "setagents"): per role its session switch, model and effort rows, and the read-only facts. */
export function Agents({ c, x, signed }: SetProps) {
  const a = c.Agents;
  if (!a) return null;
  return (
    <Panels>
      <Note>{T.Note}</Note>
      {a.Err && (
        <p role="alert" className="rounded border border-destructive p-2">
          {a.Err}
        </p>
      )}
      <Toc label={T.Roles} items={a.Roles.map((r) => [`agent-${r.ID}`, r.Name] as const)} />
      {a.Roles.map((r) => {
        const boss = r.ID === Src.Boss;
        const sess = `sess-${r.ID}`;
        return (
          <section key={r.ID} aria-labelledby={`agent-${r.ID}`} className={cn(PANEL, "space-y-2 p-3")}>
            <h2 id={`agent-${r.ID}`} className="font-semibold">
              {r.Name}{" "}
              {r.Boss ? <StateBadge tone={r.Boss.Tone}>{r.Boss.Text}</StateBadge> : r.Session && <StateBadge tone={r.On ? Tone.Ok : Tone.None}>{r.On ? T.On : T.Off}</StateBadge>}
            </h2>
            <Note>{r.Purpose}</Note>
            {r.Session && signed && (
              <SetForm signed action={x.actions[SetAction.Session]} hidden={[[SetField.Who, r.ID]]} label={T.Session}>
                <FRow
                  name={T.Session}
                  edit={false}
                  help={r.Boss ? r.Boss.Reason : `${r.On ? T.OnHelp : T.OffHelp}${T.Term(r.Term)}`}
                  ctl={
                    <>
                      <button id={sess} type="submit" className={btnCls} name={SetField.Op} value={r.On ? T.Op.Stop : T.Op.Start}>
                        {r.On ? T.Stop(boss) : T.Start(boss)}
                      </button>
                      <SrcMark word={T.State} />
                    </>
                  }
                />
              </SetForm>
            )}
            {r.Session && !signed && (
              <FRow
                name={T.Session}
                edit={false}
                help={r.Boss ? r.Boss.Reason : `${r.On ? T.OnHelp : T.OffHelp}${T.Term(r.Term)}`}
                ctl={
                  <>
                    <StateBadge tone={r.Boss?.Tone}>{r.Boss ? r.Boss.Text : r.On ? T.On : T.Off}</StateBadge>
                    <SrcMark word={T.State} />
                  </>
                }
              />
            )}
            <div>
              {(r.Rows ?? []).map((row) => (
                <SetRowView key={row.Key} r={row} />
              ))}
              <FRow name={T.Concurrency} edit={false} help={r.ConcHelp} ctl={<><span>{r.Conc}</span><SrcMark word={r.ConcSrc} /></>} />
              <FRow
                name={T.Prompt}
                edit={false}
                help={T.PromptHelp(r.PromptSrc === Src.Default)}
                ctl={<><code className="text-sm">{r.Prompt}</code><SrcMark word={r.PromptSrc} /></>}
                extra={r.PromptHead ? <Fold className="md:col-span-2" summary={T.PromptPeek(r.PromptShown, r.PromptLines)}>{() => <Pre>{r.PromptHead}</Pre>}</Fold> : undefined}
              />
              <FRow name={T.Template} edit={false} help={T.TemplateHelp} ctl={<><code className="text-sm">{r.Template}</code><SrcMark word={r.TplSrc} /></>} />
              <FRow name={T.Allowed} edit={false} help={r.Allowed || T.NoAllow} ctl={<><span>{T.AllowCount(r.Allow, r.Deny)}</span><SrcMark word={r.TplSrc} /></>} />
            </div>
          </section>
        );
      })}
    </Panels>
  );
}
