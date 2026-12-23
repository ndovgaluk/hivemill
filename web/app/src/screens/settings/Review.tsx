import { StateBadge } from "../../components/pieces.tsx";
import { cn } from "@/lib/utils";
import { Table, td, tdNum } from "../task/parts.tsx";
import { FRow, Note, Panels, Section, type SetProps, SetRowView, SrcMark, Toc } from "./parts.tsx";
import { FrameText, ReviewText as T } from "./text.ts";
import { Src, type SetRow } from "./types.ts";
import { Tone } from "../../components/text.ts";

function Group({ id, title, rows }: { id: string; title: string; rows: SetRow[] }) {
  return (
    <Section id={id} title={title}>
      {rows.map((r) => (
        <SetRowView key={r.Key} r={r} />
      ))}
    </Section>
  );
}

/** /settings/review (settings_agents.html "setreview"): rounds, judge, merging, who merges each tier, tier rules, CI and merge timing. */
export function Review({ c }: SetProps) {
  const r = c.Review;
  if (!r) return null;
  const lessons = r.Lessons ?? [];
  return (
    <Panels>
      <Note>{T.Note}</Note>
      <Toc label={FrameText.Groups} items={T.Toc} />
      <Group id="rv-rounds" title={T.Rounds} rows={r.Rounds} />
      <Section id="rv-judge" title={T.Judge}>
        {r.Judge.map((row) => (
          <SetRowView key={row.Key} r={row} />
        ))}
        <FRow name={T.Rules} edit={false} help={T.RulesHelp} ctl={<><code className="text-sm">{r.JudgePrompt}</code><SrcMark word={r.JudgeSrc} /></>} />
        <FRow
          name={T.Lessons}
          edit={false}
          help={r.LessonsErr ? T.LessonsErr(r.LessonsErr) : lessons.length ? T.LessonsSome : T.LessonsNone}
          ctl={<><span>{lessons.length}</span><SrcMark word={T.Db} /></>}
          extra={
            lessons.length > 0 ? (
              <details className="md:col-span-2">
                <summary className="cursor-pointer">{T.ShowLessons(lessons.length)}</summary>
                <ul className="list-disc pl-5">
                  {lessons.map((l) => (
                    <li key={l.ID}>
                      <code>{l.ID}</code> {l.Title} <StateBadge tone={l.Status === Src.Verified ? Tone.Ok : Tone.None}>{l.Status}</StateBadge>
                    </li>
                  ))}
                </ul>
              </details>
            ) : undefined
          }
        />
      </Section>
      <Group id="rv-merge" title={T.Merging} rows={r.Merge} />
      <Section id="rv-tiers" title={T.Tiers}>
        <Note>{T.TiersNote(r.MaxTier)}</Note>
        <Table label={T.Tiers} heads={[...T.TiersCol]}>
          {r.Tiers.map((t) => (
            <tr key={t.Tier}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {t.Tier}
              </th>
              <td className={td}>{t.What}</td>
              <td className={td}>{t.Merges}</td>
            </tr>
          ))}
        </Table>
        <Note>{T.HardNote}</Note>
        <Table label={T.Hard} heads={[...T.HardCol]}>
          {r.Limits.map((l) => (
            <tr key={l.ID}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {l.ID}
              </th>
              <td className={td}>{l.What}</td>
            </tr>
          ))}
        </Table>
      </Section>
      <Section id="rv-rules" title={T.TierRules}>
        <Note>{T.TierRulesNote}</Note>
        <Table label={T.TierRules} heads={[...T.RulesCol]} numeric={[2, 3, 4]}>
          {r.Rules.map((rr) => (
            <tr key={rr.Project}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {rr.Project}
              </th>
              <td className={td}>
                <code>{rr.From}</code> <SrcMark word={rr.Src} />
              </td>
              {rr.Err ? (
                <td colSpan={3} className={td}>
                  <StateBadge tone={Tone.Bad}>{rr.Err}</StateBadge>
                </td>
              ) : (
                <>
                  <td className={tdNum}>{rr.Small}</td>
                  <td className={tdNum}>{rr.Large}</td>
                  <td className={tdNum}>{rr.Sensitive}</td>
                </>
              )}
            </tr>
          ))}
        </Table>
      </Section>
      <Section id="rv-timing" title={T.Timing}>
        <Note>{T.TimingNote}</Note>
        <div>
          {r.Timing.map((row) => (
            <SetRowView key={row.Key} r={row} />
          ))}
        </div>
      </Section>
    </Panels>
  );
}
