import { PANEL } from "@/components/panel";
import { SessionFlowLink } from "../../flow/FlowSummary.tsx";
import { cn } from "@/lib/utils";
import { when } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { derivedOf, zip } from "../work/common.tsx";
import { Muted, Toned } from "../work/TaskTable.tsx";
import { Card, Events, Facts, Fold, OriginNote, Pre } from "./parts.tsx";
import { TaskText } from "./text.ts";
import { TaskDerivedKey, TurnKind, type SessionDerived, type SessionPage, type Turn } from "./types.ts";
import { Ctl } from "@/lib/controls";

function Time({ ts, tz }: { ts: string; tz: number }) {
  return (
    <time dateTime={ts} title={ts}>
      {when(ts, tz)}
    </time>
  );
}

function ToolTurn({ t, status, elapsed, tz }: { t: Turn; status: string; elapsed: string; tz: number }) {
  return (
    <Fold
      className={cn(PANEL, "p-2")}
      summary={
        <span className="inline-flex flex-wrap items-baseline gap-2">
          <b>{t.Tool}</b>
          {t.Clip && <code className="truncate text-xs">{t.Clip}</code>}
          <span className={cn("text-xs", t.Error ? "text-destructive" : "text-muted-foreground")}>
            {t.TS ? <Time ts={t.TS} tz={tz} /> : TaskText.NoTime} · {status}
            {elapsed && ` · ${elapsed}`}
          </span>
        </span>
      }
    >
      {() => (
        <div className="space-y-2 pt-2">
          <h4 className="font-medium">{TaskText.Input}</h4>
          <Pre>{t.Input}</Pre>
          {t.InputCut && <Muted>{TaskText.InputCut}</Muted>}
          <h4 className="font-medium">
            {TaskText.Result}
            {t.ResultTS && <> · {when(t.ResultTS, tz)}</>}
          </h4>
          {t.HasResult ? (
            <>
              <Pre>{t.Result}</Pre>
              {t.ResultCut && <Muted>{TaskText.ResultCut}</Muted>}
            </>
          ) : (
            <Muted>{TaskText.NoResult}</Muted>
          )}
        </div>
      )}
    </Fold>
  );
}

/** /session?s= (drill.html, kind session): its facts, the transcript (conversation or tool calls) and its events. */
export function Session({ env }: ScreenProps) {
  const p = env.page as unknown as SessionPage;
  const x = derivedOf<SessionDerived>(env, TaskDerivedKey.Session);
  if (!p.Session || !x) return null;
  const s = p.Session;
  const tz = env.tz_offset_min;
  const tr = p.Transcript;
  const turns = tr?.Turns ?? [];
  return (
    <div className="space-y-3">
      <Card title={TaskText.Session}>
        <Facts
          rows={[
            [TaskText.RoleModelEffort, `${s.role ?? ""} / ${s.model ?? ""} / ${s.effort ?? ""}`],
            [TaskText.MachineHarness, `${s.machine ?? ""} / ${s.harness ?? ""}`],
            [
              TaskText.Span,
              <>
                {when(s.start, tz)}
                {TaskText.To}
                {s.end ? when(s.end, tz) : TaskText.Open}
              </>,
            ],
            [TaskText.Cost, <Toned key="c" cell={x.cost} />],
            [TaskText.Tokens, TaskText.TokensLine(x.tokens_in, x.tokens_out, x.tokens_cache_read, x.tokens_cache_write)],
          ]}
        />
      </Card>
      {p.Task && (
        <p className="text-sm">
          <SessionFlowLink taskKey={p.Task.key} session={s.id} />
        </p>
      )}
      <OriginNote o={p.OriginView} allHref={x.all_href} />
      <Card id="transcript" title={TaskText.Transcript}>
        {x.back_href && (
          <p>
            <a href={`${x.back_href}#steps`}>{TaskText.BackToTask}</a>
            {x.pr_href && (
              <>
                {" · "}
                <a href={x.pr_href} rel="noreferrer">
                  {TaskText.OpenPRShort}
                </a>
              </>
            )}
          </p>
        )}
        {p.TermsNote && <Muted>{p.TermsNote}</Muted>}
        {tr &&
          (tr.Missing ? (
            <Muted>{tr.Missing}</Muted>
          ) : (
            <>
              <nav aria-label={TaskText.TxView} className="flex gap-1 text-sm">
                {(
                  [
                    [TaskText.Conversation, x.conversation_href, !x.tools],
                    [TaskText.ToolCallsN(x.tool_count), x.tools_href, x.tools],
                  ] as const
                ).map(([label, href, on]) => (
                  <a key={href} href={href} aria-current={on ? "true" : undefined} className={cn(Ctl.Pill, on && Ctl.PillOn)}>
                    {label}
                  </a>
                ))}
              </nav>
              <p className="text-sm text-muted-foreground">{TaskText.TxNote}</p>
              {tr.Omitted > 0 && <p className="text-sm text-muted-foreground">{TaskText.Omitted(tr.Omitted, turns.length)}</p>}
              {x.tools && !x.tool_count && <p role="status">{TaskText.NoToolCalls}</p>}
              <div className="space-y-2">
                {zip(turns, x.turns, TaskText.Transcript).map(({ a: t, b: v }, i) =>
                  t.Kind === TurnKind.Tool ? (
                    <ToolTurn key={i} t={t} status={v.status} elapsed={v.elapsed} tz={tz} />
                  ) : x.tools ? null : (
                    <div key={i} className={cn("rounded border p-2", t.Kind === TurnKind.User && "bg-muted")}>
                      <span className="text-xs font-medium uppercase text-muted-foreground">{t.Kind}</span>
                      <div className="whitespace-pre-wrap break-words">
                        {t.TS && (
                          <span className="block text-xs text-muted-foreground">
                            <Time ts={t.TS} tz={tz} />
                          </span>
                        )}
                        {t.Text}
                      </div>
                      {t.Cut && <Muted>{TaskText.TurnCut}</Muted>}
                    </div>
                  ),
                )}
              </div>
            </>
          ))}
      </Card>
      <Card id="timeline" title={TaskText.Timeline}>
        <Events events={p.Events} views={x.events} tz={tz} />
      </Card>
    </div>
  );
}
