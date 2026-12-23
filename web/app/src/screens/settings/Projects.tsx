import { StateBadge } from "../../components/pieces.tsx";
import { cn } from "@/lib/utils";
import { Table, td } from "../task/parts.tsx";
import { WorkText } from "../work/text.ts";
import { btnCls, Note, Panels, Section, SetForm, type SetProps } from "./parts.tsx";
import { ProjectsText as T } from "./text.ts";
import { SetAction, SetField } from "./types.ts";
import { Tone } from "../../components/text.ts";

/** /settings/projects (settings.html "projects"): which registered projects run picks; a Turn on/off form per row when signed in. */
export function Projects({ c, x, signed }: SetProps) {
  const ps = c.Projects ?? [];
  return (
    <Panels>
      <Section id="prj-h" title={T.Title} extra={<a href={WorkText.SetupGuideHref}>{T.SetupGuide}</a>}>
        <Note>{T.Note}</Note>
        {!ps.length ? (
          <Note>{T.Empty}</Note>
        ) : (
          <Table label={T.Table} heads={[...T.Col, ...(signed ? [T.Change] : [])]}>
            {ps.map((p) => (
              <tr key={p.ID}>
                <th scope="row" className={cn(td, "text-left font-medium")}>
                  <code>{p.ID}</code> {!p.Registered && <StateBadge tone={Tone.Warn}>{T.NotRegistered}</StateBadge>}
                </th>
                <td className={td}>{p.On ? <StateBadge tone={Tone.Ok}>{T.On}</StateBadge> : <StateBadge>{T.Off}</StateBadge>}</td>
                {signed && (
                  <td className={td}>
                    <SetForm signed action={x.actions[SetAction.Projects]} hidden={[[SetField.Id, p.ID]]}>
                      {p.On ? (
                        <button type="submit" className={btnCls} name={SetField.Op} value={T.Op.Disable} aria-label={`${p.Registered ? T.TurnOff : T.Remove} ${p.ID}`}>
                          {p.Registered ? T.TurnOff : T.Remove}
                        </button>
                      ) : (
                        <button type="submit" className={btnCls} name={SetField.Op} value={T.Op.Enable} aria-label={`${T.TurnOn} ${p.ID}`}>
                          {T.TurnOn}
                        </button>
                      )}
                    </SetForm>
                  </td>
                )}
              </tr>
            ))}
          </Table>
        )}
      </Section>
    </Panels>
  );
}
