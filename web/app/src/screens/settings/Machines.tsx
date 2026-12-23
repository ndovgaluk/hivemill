import { IdChip, StateBadge } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { when } from "../../lib/format.ts";
import { Table, td, tdNum } from "../task/parts.tsx";
import { btnCls, Cmd, Control, dangerCls, Foot, FRow, KeyEdit, muted, Note, Panels, Section, SetForm, type SetProps, SysSrc } from "./parts.tsx";
import { FrameText as F, MachinesText as T } from "./text.ts";
import { SetAction, Src, type MachRow, type PeerRole, SetField } from "./types.ts";
import { Tone } from "../../components/text.ts";

function CapRow({ r }: { r: MachRow }) {
  return (
    <FRow
      id={`f-${r.Key}`}
      name={r.Name}
      edit={false}
      help={r.Help}
      helpId={`h-${r.Key}`}
      ctl={
        <>
          <KeyEdit k={r.Key} label={r.Name} value={r.Value} shown={r.Value || F.NotSet} changed={r.Src.Word !== Src.Default} help={!!r.Help} />
          {r.Unit && <span className={muted}>{r.Unit}</span>}
          <SysSrc s={r.Src} />
        </>
      }
      err={r.Err}
      errId={`e-${r.Key}`}
    />
  );
}

const Role = ({ r }: { r: PeerRole }) => <StateBadge tone={r.Tone}>{r.Word}</StateBadge>;

/** /settings/machines (settings_sys.html "set-machines"): capacity, the machines and other factories, a card per machine, the add checklist. */
export function Machines({ c, x, signed, tz }: SetProps) {
  const m = c.Machines;
  if (!m) return null;
  const act = x.actions[SetAction.Machines];
  return (
    <Panels>
      <Note>{T.Note}</Note>
      {m.NoReading && <Note>{m.NoReading}</Note>}
      <Section id="cap-h" title={T.Capacity}>
        {m.Cap.map((r) => (
          <CapRow key={r.Key} r={r} />
        ))}
        <Note>{T.FloorNote}</Note>
      </Section>
      {!m.Solo && (
        <Section id="mach-h" title={T.Machines}>
          <Note>
            {T.Placement}
            {m.Placement ? <code>{m.List}</code> : T.PlacementEmpty}.
          </Note>
          <Table label={T.Machines} heads={[...T.Col]} numeric={[4]}>
            {m.Machines.map((k) => (
              <tr key={k.ID}>
                <th scope="row" className={cn(td, "text-left font-medium")}>
                  <a href={`#${k.ID}`}>{k.Name}</a>
                </th>
                <td className={td}>{k.Mode}</td>
                <td className={td}>{k.Listed ? <StateBadge tone={Tone.Ok}>{T.Place(k.Order)}</StateBadge> : k.Coordinator ? <StateBadge>{T.Fallback}</StateBadge> : <StateBadge tone={Tone.Warn}>{T.NotListed}</StateBadge>}</td>
                <td className={td}>
                  <StateBadge tone={k.Tone}>{k.State}</StateBadge>
                </td>
                <td className={tdNum}>{k.Running}</td>
                <td className={td}>{k.LastSeen ? <code>{when(k.LastSeen, tz)}</code> : F.None}</td>
              </tr>
            ))}
          </Table>
        </Section>
      )}
      {(m.Peers ?? []).length > 0 && (
        <Section id="peers-h" title={T.Peers}>
          <Note>{T.PeersNote}</Note>
          <Table label={T.Peers} heads={[...T.PeersCol]}>
            {(m.Peers ?? []).map((p) => (
              <tr key={p.ID} id={p.ID}>
                <th scope="row" className={cn(td, "text-left font-medium")}>
                  {p.Name}
                </th>
                {p.Stale ? (
                  <td colSpan={3} className={td}>
                    <StateBadge tone={Tone.Warn}>{p.Stale}</StateBadge>
                  </td>
                ) : (
                  <>
                    <td className={td}>
                      {(p.Tasks ?? []).length
                        ? (p.Tasks ?? []).map((t, i) => (
                            <span key={t.Task}>
                              {i > 0 && ", "}
                              <IdChip id={t.Task} /> <StateBadge>{t.State}</StateBadge>
                            </span>
                          ))
                        : T.NoneRunning}
                    </td>
                    <td className={td}>
                      <Role r={p.Planner} />
                    </td>
                    <td className={td}>
                      <Role r={p.Boss} />
                    </td>
                  </>
                )}
                <td className={td}>{p.Pulled ? T.Ago(p.Pulled) : F.Never}</td>
              </tr>
            ))}
          </Table>
        </Section>
      )}
      {m.Machines.map((k) => (
        <section key={k.ID} aria-labelledby={k.ID} className={cn(PANEL, "space-y-2 p-3")}>
          <h2 id={k.ID} className="font-semibold">
            {k.Title}
            {k.Title !== k.Name && (
              <>
                {" "}
                <code className="font-normal">{k.Name}</code>
              </>
            )}{" "}
            <StateBadge tone={k.Tone}>{k.State}</StateBadge>
          </h2>
          <SetForm signed={signed} action={act} hidden={[[SetField.Op, T.Op.Label], [SetField.Name, k.Name]]} label={k.Title}>
            <FRow name={T.Mode} edit={false} help={k.ModeHelp} ctl={<><span>{k.Mode}</span><SysSrc s={k.ModeSrc} /></>} />
            {(k.Facts ?? []).map((f) => (
              <FRow key={f.Name} name={f.Name} edit={false} ctl={f.Tone ? <StateBadge tone={f.Tone}>{f.Value}</StateBadge> : <span>{f.Value}</span>} />
            ))}
            {k.Label && (
              <FRow
                id={`f-${k.Label.Key}`}
                name={k.Label.Name}
                edit={signed}
                help={k.Label.Help}
                helpId={`h-${k.Label.Key}`}
                ctl={<>{signed ? <Control k={k.Label.Key} name={SetField.Label} value={k.Label.Value} err={k.Label.Err} help /> : <span>{k.Label.Value || F.NotSet}</span>}<SysSrc s={k.Label.Src} /></>}
                err={k.Label.Err}
                errId={`e-${k.Label.Key}`}
              />
            )}
            {signed && (
              <Foot cls={btnCls} label={T.SaveLabelOf(k.Name)}>
                {T.SaveLabel}
              </Foot>
            )}
          </SetForm>
          {signed && (k.CanUnlist || k.CanList) && (
            <SetForm signed action={act} hidden={[[SetField.Name, k.Name], [SetField.Op, k.CanUnlist ? T.Op.Unlist : T.Op.List]]} label={k.CanUnlist ? T.Unlist(k.Name) : T.List(k.Name)}>
              <div className="flex flex-wrap items-center gap-2">
                <button type="submit" className={k.CanUnlist ? dangerCls : btnCls}>
                  {k.CanUnlist ? T.Unlist(k.Name) : T.List(k.Name)}
                </button>
                <span className={muted}>{T.PlaceHelp}</span>
              </div>
            </SetForm>
          )}
        </section>
      ))}
      <Section id="add-h" title={m.Solo ? T.AddSecond : T.Add}>
        {m.Solo && <Note>{T.SoloNote}</Note>}
        <ol className="list-decimal space-y-2 pl-5 text-sm">
          {T.Steps.map((s) => (
            <li key={s}>{s}</li>
          ))}
          <li>
            {T.StepAdd}
            <Cmd>{m.AddCmd}</Cmd>
          </li>
          <li>
            {T.StepList}
            <Cmd>{m.ListCmd}</Cmd>
          </li>
        </ol>
        <Note>{T.Replace}</Note>
      </Section>
    </Panels>
  );
}
