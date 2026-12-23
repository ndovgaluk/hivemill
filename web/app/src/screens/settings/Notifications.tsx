import { StateBadge } from "../../components/pieces.tsx";
import { cn } from "@/lib/utils";
import { Table, td } from "../task/parts.tsx";
import { FRow, KeyEdit, muted, Note, Panels, Section, type SetProps, SrcMark } from "./parts.tsx";
import { FrameText, NotifyText as T } from "./text.ts";
import { Src } from "./types.ts";
import { Tone } from "../../components/text.ts";

/** /settings/notifications (settings_more.html "set-notify"): channels (set or not, never their values), alerting events, intervals, digest and integrations. */
export function Notifications({ c }: SetProps) {
  const n = c.Ext?.Notify;
  if (!n) return null;
  const repos = n.Repos ?? [];
  const setChip = (on: boolean) => (on ? <StateBadge tone={Tone.Ok}>{FrameText.Set}</StateBadge> : <StateBadge>{FrameText.NotSet}</StateBadge>);
  return (
    <Panels>
      <Note>{T.Note}</Note>
      <Section id="n-ch" title={T.Channels}>
        <FRow name={T.AlertCmd} edit={false} help={T.AlertHelp} ctl={<>{setChip(n.AlertCmd)}<SrcMark word={n.AlertSource} /></>} />
        <FRow name={T.Ntfy} edit={false} help={T.NtfyHelp} ctl={<>{setChip(n.Ntfy)}<SrcMark word={n.NtfyChanged ? T.Changed(n.NtfyChanged) : T.File} /></>} />
        <Note>{n.Delivery}</Note>
      </Section>
      <Section id="n-ev" title={T.Events}>
        <Table label={T.Events} heads={[...T.EventsCol]}>
          {(n.Events ?? []).map(([a, w]) => (
            <tr key={a}>
              <th scope="row" className={cn(td, "text-left font-normal")}>
                <code>{a}</code>
              </th>
              <td className={td}>{w}</td>
            </tr>
          ))}
        </Table>
        <Note>{T.EventsNote}</Note>
      </Section>
      <Section id="n-int" title={T.HowOften}>
        {(n.Rows ?? []).map((r) => (
            <FRow
              key={r.Key}
              id={`f-${r.Key}`}
              name={r.Name}
              edit={false}
              help={r.Help}
              helpId={`h-${r.Key}`}
              ctl={
                <>
                  <KeyEdit k={r.Key} label={r.Name} value={r.Value} changed={r.Source !== Src.Default} help={!!r.Help} />
                  {r.Unit && <span className={muted}>{r.Unit}</span>}
                  <SrcMark word={r.Source} />
                </>
              }
              err={r.Err}
              errId={`e-${r.Key}`}
            />
          ))}
        <FRow name={T.Digest} edit={false} help={T.DigestHelp} ctl={<><span>{n.Digest}</span><SrcMark word={n.DigestFrom} /></>} />
      </Section>
      <Section id="n-intg" title={T.Integrations}>
        <Table label={T.Integrations} heads={[...T.IntCol]}>
          <tr>
            <th scope="row" className={cn(td, "text-left font-medium")}>
              {T.GitHub}
            </th>
            <td className={td}>{repos.length ? <StateBadge tone={Tone.Ok}>{T.InUse}</StateBadge> : <StateBadge>{T.NoProject}</StateBadge>}</td>
            <td className={td}>
              {repos.length
                ? repos.map((r, i) => (
                    <span key={r.Project}>
                      {i > 0 && ", "}
                      {r.Project}: <code>{r.Repo}</code>
                    </span>
                  ))
                : T.Register}
            </td>
          </tr>
          {T.Later2.map((name) => (
            <tr key={name}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {name}
              </th>
              <td className={td}>
                <StateBadge>{T.Later}</StateBadge>
              </td>
              <td className={td}>{T.NotBuilt}</td>
            </tr>
          ))}
        </Table>
        <Note>{T.IntNote}</Note>
      </Section>
    </Panels>
  );
}
