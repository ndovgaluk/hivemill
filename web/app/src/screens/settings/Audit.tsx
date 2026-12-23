import { StateBadge } from "../../components/pieces.tsx";
import { cn } from "@/lib/utils";
import { when } from "../../lib/format.ts";
import { Table, td } from "../task/parts.tsx";
import { Note, Panels, Section, type SetProps } from "./parts.tsx";
import { AuditText as T } from "./text.ts";
import { SignInNote } from "../../components/SignInNote.tsx";

/** /settings/audit (settings.html "audit"): the console.change events, signed in only. */
export function Audit({ c, signed, tz }: SetProps) {
  const ch = c.Changes ?? [];
  return (
    <Panels>
      <Section id="aud-h" title={T.Title}>
        {!signed ? (
          <Note>
            <SignInNote text={T.SignIn} />
          </Note>
        ) : ch.length ? (
          <>
            <Note>{T.Note}</Note>
            <Table label={T.Table} heads={[...T.Col]}>
              {ch.map((e, i) => (
                <tr key={i}>
                  <td className={td}>
                    <code>{when(e.When, tz)}</code>
                  </td>
                  <th scope="row" className={cn(td, "text-left font-normal")}>
                    <code>{e.What}</code>
                  </th>
                  {e.Secret ? (
                    <td colSpan={2} className={td}>
                      <StateBadge>{T.NotLogged}</StateBadge>
                    </td>
                  ) : (
                    <>
                      <td className={cn(td, "break-all")}>
                        {e.Old || T.Empty}
                      </td>
                      <td className={cn(td, "break-all")}>
                        {e.New || T.Empty}
                      </td>
                    </>
                  )}
                  <td className={td}>
                    <code>{e.IP}</code>
                  </td>
                </tr>
              ))}
            </Table>
          </>
        ) : (
          <Note>{T.None}</Note>
        )}
      </Section>
    </Panels>
  );
}
