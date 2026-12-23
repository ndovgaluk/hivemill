import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { StackedBars } from "../../components/charts/Charts.tsx";
import { CHART_COLORS } from "../../components/charts/types.ts";
import { IdChip, StateBadge } from "../../components/pieces.tsx";
import { Tone } from "../../components/text.ts";
import { tokens, usd } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { Card, Fold, Table, td, tdNum } from "../task/parts.tsx";
import { derivedOf, pageOf, zip } from "../work/common.tsx";
import { Note } from "./Flow.tsx";
import { FlowText, SpendText as T } from "./text.ts";
import { InsightsDerived, InsightsPage, SpendBy, type SpendDerived, type SpendMeter, type SpendPage } from "./types.ts";
import { Ctl } from "@/lib/controls";

const warn = "text-amber-700 dark:text-amber-400";

function Meter({ m, xs }: { m: SpendMeter; xs: string[] }) {
  const ticks = m.ticks ?? [];
  return (
    <div className="grid grid-cols-[9rem_1fr_auto] items-center gap-x-3 gap-y-1 text-sm">
      <span>{m.name}</span>
      {m.has_reading ? (
        <span className="relative">
          <meter min={0} max={m.max} value={m.value} aria-label={m.name} className="w-full">
            {m.text}
          </meter>
          {ticks.map((t, i) => (
            <span key={i} aria-hidden="true" className={cn("absolute top-0 h-full w-px", t.full_stop ? "bg-destructive" : "bg-foreground")} style={{ left: `${xs[i] ?? 0}%` }} />
          ))}
        </span>
      ) : (
        <span aria-hidden="true" />
      )}
      <span>
        {m.has_reading && `${m.text} `}
        <StateBadge tone={m.state}>{m.word}</StateBadge>
      </span>
      <span className="col-start-2 col-end-4 text-xs text-muted-foreground">
        {ticks.map((t, i) => `${i ? " · " : ""}${t.pct}% ${t.label}`).join("")}
        {m.reset && `${ticks.length ? " · " : ""}${T.Resets(m.reset)}`}
      </span>
      {!m.has_reading && (
        <span className="col-start-2 col-end-4 text-xs">
          {T.NoMeter}
          <a href="/limits">{T.CheckSettings}</a>
          {T.NoMeterTail}
        </span>
      )}
    </div>
  );
}

function Key({ items, label }: { items: { name: string; n: number; text: string }[]; label: string }) {
  return (
    <ul aria-label={label} className="flex flex-wrap gap-3 text-sm">
      {items.map((k) => (
        <li key={k.name} className="flex items-center gap-1">
          <i className="inline-block size-3 rounded-sm" style={{ background: CHART_COLORS[k.n] }} />
          {k.name} <span className="tabular-nums text-muted-foreground">{k.text}</span>
        </li>
      ))}
    </ul>
  );
}

/** /spend (spend.html): limits, cost patterns, short-output estimates, totals, the two charts and the breakdowns. */
export function Spend({ env }: ScreenProps) {
  const s = pageOf<SpendPage>(env, InsightsPage.Spend);
  const x = derivedOf<SpendDerived>(env, InsightsDerived.Spend);
  if (!s || !x) return null;
  const pf = pageOf<string>(env, InsightsPage.PFilter) ?? "";
  const l = s.limits;
  const w = s.waste;
  const rows = s.rows ?? [];
  const named = s.by === SpendBy.Goal || s.by === SpendBy.Task;
  const byGoal = s.by === SpendBy.Goal;
  const wider = x.wider_href ? (
    <>
      . <a href={x.wider_href}>{FlowText.ShowWider(x.range.wider)}</a>
    </>
  ) : null;
  const heads = [s.by, ...(named ? [T.Title] : []), ...(byGoal ? [T.Project] : []), ...T.ColTail, ...(x.per_merged ? [T.PerMergedCol] : [])];
  const lead = 1 + (named ? 1 : 0) + (byGoal ? 1 : 0);
  const findings = w?.findings ?? [];
  return (
    <div className="space-y-3">
      <p>{T.Lede}</p>
      {l && (
        <section aria-labelledby="sp-lim" className={cn(PANEL, "space-y-2 p-3")}>
          <div className="flex items-baseline gap-2">
            <h2 id="sp-lim" className="font-semibold">
              {T.Limits}
            </h2>
            {l.has_reading && l.age && <span className="text-muted-foreground">{T.ReadAgo(l.age)}</span>}
            <a className="ml-auto" href={x.limits_href}>
              {T.Change}
            </a>
          </div>
          {l.halted && (
            <p role="status" className="rounded border border-destructive p-2">
              {T.Halted(l.halt_at_pct ? l.halt_at_pct.toFixed(0) : "", l.halt_since ?? "", l.halt_until || T.WeeklyReset)}
            </p>
          )}
          {l.override && <p className={cn(PANEL, "p-2")}>{T.Override(l.override_pct ?? 0, l.override_until ?? "")}</p>}
          {!l.has_reading ? (
            <Note>
              {T.NoReading}
              <a href={x.limits_href}>{T.LimitsLink}</a>.
            </Note>
          ) : (
            l.stale && <p className="rounded border border-destructive p-2">{T.Stale(l.age ?? "")}</p>
          )}
          <div className="space-y-3">
            <Meter m={l.five_hour} xs={x.tick_x[0] ?? []} />
            <Meter m={l.seven_day} xs={x.tick_x[1] ?? []} />
            {l.has_day_cap && <Meter m={l.day_cap} xs={x.tick_x[2] ?? []} />}
          </div>
          <Note>
            {T.HaltLine}
            <StateBadge tone={l.halted ? Tone.Bad : Tone.Ok}>{l.halted ? T.Fired : T.NotFired}</StateBadge>
            {T.HaltAt(l.halt_pct, l.override)}
            {T.Today(x.today_cost, pf)}
            {l.has_day_cap ? T.Cap(usd(l.day_cap_usd), l.top_project ?? "") : T.NoCap}
            {l.day_cap_on && (
              <>
                {T.DayCap}
                {l.day_problem ? <span className={warn}>{l.day_problem}</span> : l.day_ready ? T.DayPts(l.day_points.toFixed(1), l.day_limit_points.toFixed(1)) : T.DayWait}.
              </>
            )}
            {T.WatchesWeekly}
          </Note>
        </section>
      )}
      {w && (
        <section aria-labelledby="sp-waste" className={cn(PANEL, "space-y-2 p-3")}>
          <div className="flex items-baseline gap-2">
            <h2 id="sp-waste" className="font-semibold">
              {T.Waste}
            </h2>
            {w.found && <span className="text-muted-foreground">{T.WasteN(usd(w.waste_usd), usd(w.spend_usd), w.window ?? "", w.spend_usd ? ` (${w.waste_pct.toFixed(0)}%)` : "")}</span>}
          </div>
          {!w.found ? (
            <Note>{T.NoWaste}</Note>
          ) : (
            <>
              <Note>{T.WasteNote(x.waste_window_end)}</Note>
              {w.old && <p className={warn}>{T.OldWaste(w.age ?? "")}</p>}
              {!w.waste_usd && <Note>{T.NoFlagged(w.window ?? "", w.context > 0)}</Note>}
              {findings.length > 0 && (
                <Table label={T.Waste} heads={T.WasteCol(w.window ?? "")} numeric={[1]}>
                  {zip(findings, x.waste, T.Waste).map(({ a: f, b: v }, i) => (
                    <tr key={i}>
                      <td className={td}>
                        {v.kind}
                        {f.soft && <span className="ml-1 rounded border px-1 text-xs">{T.Context}</span>}
                      </td>
                      <td className={tdNum}>{f.soft ? <span className="text-muted-foreground">{T.NotCounted}</span> : usd(f.usd)}</td>
                      <td className={td}>
                        {v.href ? (
                          <a href={v.href}>
                            <code>{f.subject}</code>
                          </a>
                        ) : (
                          <code>{f.subject}</code>
                        )}
                        {f.count > 1 && <span className="text-muted-foreground"> ×{f.count}</span>}
                        {v.investigate_href && (
                          <a className="ml-2 text-xs" href={v.investigate_href}>
                            {T.Investigate}
                          </a>
                        )}
                      </td>
                      <td className={td}>{f.hint}</td>
                    </tr>
                  ))}
                </Table>
              )}
            </>
          )}
        </section>
      )}
      <section aria-labelledby="sp-estimates" className={cn(PANEL, "space-y-2 p-3")}>
        <h2 id="sp-estimates" className="font-semibold">
          {T.Short}
        </h2>
        {(s.banners ?? []).map((b) => (
          <p key={b} className="rounded border border-amber-500 p-2">
            {b}
            {T.BannerTail(x.range.period, x.estimate_scope)}
          </p>
        ))}
        {(s.banners ?? []).length > 0 && <Note>{T.NoBreakdown}</Note>}
        <Note>
          {T.ShortNote}
          {x.polling_how}
        </Note>
        <Fold id="sp-estimate-sessions" summary={T.Inspect}>
          {() => (
            <div className="space-y-2">
              {s.polling && <Note>{T.Ended(usd(s.polling.usd), s.polling.requests, s.polling.runs, x.range.period, pf, s.polling.sessions)}</Note>}
              {s.polling && s.polling.unpriced_requests > 0 && <p className={warn}>{T.Unpriced(s.polling.unpriced_requests)}</p>}
              {s.polling_note && <Note>{s.polling_note}</Note>}
              {s.polling && (
                <Table label={T.Short} heads={[...T.PollCol]} numeric={[1, 2, 3]}>
                  {(s.polling.tools ?? []).length ? (
                    zip(s.polling.tools ?? [], x.poll_top, T.Short).map(({ a: t, b: tops }) => (
                      <tr key={t.tool}>
                        <td className={td}>{t.tool}</td>
                        <td className={tdNum}>{t.count}</td>
                        <td className={tdNum}>{usd(t.usd)}</td>
                        <td className={tdNum}>{t.share_pct.toFixed(1)}%</td>
                        <td className={td}>
                          {zip(t.top_sessions ?? [], tops, T.Short).map(({ a: ss, b: v }, i) => (
                            <span key={ss.session}>
                              {i > 0 && "; "}
                              <IdChip id={ss.task} href={v.task_href || undefined} /> {ss.role}{" "}
                              {v.session_href ? (
                                <a href={v.session_href}>
                                  {T.InspectSession} <code>{ss.session}</code>
                                </a>
                              ) : (
                                <>
                                  <code>{ss.session}</code> <span className="text-muted-foreground">{T.NoEvidence}</span>
                                </>
                              )}{" "}
                              {usd(ss.usd)}
                            </span>
                          ))}
                        </td>
                      </tr>
                    ))
                  ) : (
                    <tr>
                      <td colSpan={5} className={cn(td, "text-muted-foreground")}>
                        {T.NoShort}
                      </td>
                    </tr>
                  )}
                </Table>
              )}
            </div>
          )}
        </Fold>
      </section>
      {x.pending ? (
        <Card id="sp-totals" title={T.Totals}>
          <Note>{T.Calculating(x.failed)}</Note>
        </Card>
      ) : (
        <>
          <section id="sp-totals" aria-labelledby="sp-totals-h" className={cn(PANEL, "space-y-2 p-3")}>
            <div className="flex items-baseline gap-2">
              <h2 id="sp-totals-h" className="font-semibold">
                {T.Totals}
              </h2>
              <span className="text-muted-foreground">{T.Days(s.days)}</span>
            </div>
            <dl className="grid gap-3 md:grid-cols-4">
              {(
                [
                  [T.CostIn(s.days), usd(s.usd), s.cost_pending ? <span className={warn}>{T.Pending(s.cost_pending)}</span> : x.range.custom ? T.Selected : T.TodayUTC(usd(s.today_usd))],
                  [T.TokensIn(s.days), tokens(s.tokens.input_tokens + s.tokens.output_tokens + s.tokens.cache_read_tokens + s.tokens.cache_write_tokens), T.Sessions(s.sessions)],
                  [T.PerPR, s.merged_prs ? usd(s.per_merged_pr_usd) : T.NoneMerged, T.MergedN(s.merged_prs)],
                  [T.CacheShare, x.cache_share, T.OfAll],
                ] as const
              ).map(([k, v, sub]) => (
                <div key={k}>
                  <dt className="text-xs text-muted-foreground">{k}</dt>
                  <dd>
                    <span className="text-lg font-semibold tabular-nums">{v}</span> <span className="text-xs text-muted-foreground">{sub}</span>
                  </dd>
                </div>
              ))}
            </dl>
          </section>
          <Card id="sp-daily" title={T.Daily}>
            {x.chart ? (
              <>
                <p>{x.takeaway}</p>
                <Key label={T.ByRole} items={x.key.map((k) => ({ name: k.Role, n: k.N, text: usd(k.USD) }))} />
                <StackedBars c={x.chart} series={T.Series.map((name) => ({ name }))} />
                {x.chart.note && <Note>{x.chart.note}</Note>}
                <Fold summary={T.Values}>
                  {() => (
                    <Table label={T.Values} heads={[...T.DailyCol]} numeric={[1, 2, 3]}>
                      {s.daily.map((d) => (
                        <tr key={d.day}>
                          <th scope="row" className={cn(td, "text-left font-normal")}>
                            {d.day}
                          </th>
                          <td className={tdNum}>{usd(d.task)}</td>
                          <td className={tdNum}>{usd(d.judge)}</td>
                          <td className={tdNum}>{usd(d.planner)}</td>
                        </tr>
                      ))}
                    </Table>
                  )}
                </Fold>
              </>
            ) : (
              <Note>
                {T.NoCost}
                {wider}.
              </Note>
            )}
          </Card>
          <Card id="sp-tokens" title={T.Tokens}>
            {x.token_chart ? (
              <>
                <p>{x.token_takeaway}</p>
                <Key label={T.ByKind} items={x.token_key.map((k) => ({ name: k.Name, n: k.N, text: tokens(k.Tok) }))} />
                <StackedBars c={x.token_chart} series={T.TokSeries.map((name) => ({ name }))} />
                {x.token_chart.note && <Note>{x.token_chart.note}</Note>}
                <Fold summary={T.TokDays}>
                  {() => (
                    <Table label={T.TokDays} heads={[...T.TokCol]} numeric={[1, 2, 3, 4, 5, 6]}>
                      {zip(s.daily, x.day_tokens, T.TokDays).map(({ a: d, b: n }, i) => (
                        <tr key={d.day}>
                          <th scope="row" className={cn(td, "text-left font-normal")}>
                            {d.day}
                          </th>
                          <td className={tdNum}>{tokens(d.input_tokens)}</td>
                          <td className={tdNum}>{tokens(d.output_tokens)}</td>
                          <td className={tdNum}>{tokens(d.cache_read_tokens)}</td>
                          <td className={tdNum}>{tokens(d.cache_write_tokens)}</td>
                          <td className={tdNum}>{tokens(n)}</td>
                          <td className={tdNum}>{usd(x.day_usd[i] ?? 0)}</td>
                        </tr>
                      ))}
                    </Table>
                  )}
                </Fold>
              </>
            ) : (
              <Note>
                {T.NoTokens}
                {wider}.
              </Note>
            )}
          </Card>
          <section id="sp-groups" aria-labelledby="sp-groups-h" className={cn(PANEL, "space-y-2 p-3")}>
            <h2 id="sp-groups-h" className="font-semibold">
              {T.GroupsTitle(x.group_label)}
            </h2>
            <p className="flex flex-wrap items-center gap-2 text-sm">
              <span id="spend-by">{T.GroupBy}</span>
              <span role="group" aria-labelledby="spend-by" className="flex gap-1">
                {x.groups.map((g) => (
                  <a key={g.by} href={g.href} aria-current={g.current ? "true" : undefined} className={cn(Ctl.Pill, g.current && Ctl.PillOn)}>
                    {g.label}
                  </a>
                ))}
              </span>
            </p>
            <Table label={T.GroupsTitle(x.group_label)} heads={heads} numeric={heads.map((_, i) => i).filter((i) => i >= lead)}>
              {rows.length ? (
                zip(rows, x.rows, T.GroupsTitle(x.group_label)).map(({ a: r, b: v }) => (
                  <tr key={r.key}>
                    <td className={td}>
                      {v.href ? <a href={v.href}>{r.key}</a> : r.key}
                      {v.investigate_href && (
                        <a className="ml-2 text-xs" href={v.investigate_href}>
                          {T.Investigate}
                        </a>
                      )}
                    </td>
                    {named && <td className={td}>{r.title}</td>}
                    {byGoal && <td className={td}>{r.project}</td>}
                    <td className={tdNum}>{r.sessions}</td>
                    <td className={tdNum}>{tokens(v.tokens)}</td>
                    <td className={tdNum}>{v.share}</td>
                    <td className={tdNum}>{tokens(r.input_tokens)}</td>
                    <td className={tdNum}>{tokens(r.output_tokens)}</td>
                    <td className={tdNum}>{tokens(r.cache_read_tokens)}</td>
                    <td className={tdNum}>{tokens(r.cache_write_tokens)}</td>
                    <td className={tdNum}>
                      {usd(r.usd)}
                      {r.cost_pending > 0 && <span className={warn}>{T.PendingRow(r.cost_pending)}</span>}
                    </td>
                    {x.per_merged && (
                      <td className={tdNum}>
                        {r.merged_prs ? (
                          <>
                            {usd(r.per_merged_pr_usd)} <span className="text-muted-foreground">({r.merged_prs})</span>
                          </>
                        ) : (
                          <span className="text-muted-foreground">{T.NoneMerged}</span>
                        )}
                      </td>
                    )}
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={heads.length} className={cn(td, "text-muted-foreground")}>
                    {T.NoSessions}
                    {x.wider_href && (
                      <>
                        {" "}
                        <a href={x.wider_href}>{FlowText.ShowWider(x.range.wider)}</a>.
                      </>
                    )}
                  </td>
                </tr>
              )}
              <tr className="border-t font-medium">
                <td className={td}>{T.Total}</td>
                {named && <td />}
                {byGoal && <td />}
                <td className={tdNum}>{s.sessions}</td>
                <td className={tdNum}>{tokens(s.tokens.input_tokens + s.tokens.output_tokens + s.tokens.cache_read_tokens + s.tokens.cache_write_tokens)}</td>
                <td className={tdNum}>{s.tokens.input_tokens + s.tokens.output_tokens + s.tokens.cache_read_tokens + s.tokens.cache_write_tokens ? T.All : ""}</td>
                <td className={tdNum}>{tokens(s.tokens.input_tokens)}</td>
                <td className={tdNum}>{tokens(s.tokens.output_tokens)}</td>
                <td className={tdNum}>{tokens(s.tokens.cache_read_tokens)}</td>
                <td className={tdNum}>{tokens(s.tokens.cache_write_tokens)}</td>
                <td className={tdNum}>{usd(s.usd)}</td>
                {x.per_merged && (
                  <td className={tdNum}>
                    {s.merged_prs > 0 && (
                      <>
                        {usd(s.per_merged_pr_usd)} <span className="text-muted-foreground">({s.merged_prs})</span>
                      </>
                    )}
                  </td>
                )}
              </tr>
            </Table>
            <Note>
              {T.Unattributed(usd(s.unattributed_usd), s.unattributed_pct.toFixed(1))}
              {s.unattributed_cost_pending > 0 && <span className={warn}>{T.UnattributedPending(s.unattributed_cost_pending)}</span>}
              {T.UnattributedTail}
              {x.per_merged ? T.PerMergedNote : T.NoPerMerged(x.group_label)}
            </Note>
          </section>
          <Card id="sp-models" title={T.Models}>
            {(s.project_model ?? []).length ? (
              <Table label={T.Models} heads={[...T.ModelCol]} numeric={[2, 3, 4]}>
                {(s.project_model ?? []).map((m) => (
                  <tr key={`${m.project}/${m.model}`}>
                    <td className={td}>{m.project}</td>
                    <td className={td}>
                      <code>{m.model}</code>
                    </td>
                    <td className={tdNum}>{m.sessions}</td>
                    <td className={tdNum}>{tokens(m.tokens)}</td>
                    <td className={tdNum}>{usd(m.usd)}</td>
                  </tr>
                ))}
              </Table>
            ) : (
              <Note>
                {T.NoModels}
                {wider}.
              </Note>
            )}
          </Card>
        </>
      )}
    </div>
  );
}
