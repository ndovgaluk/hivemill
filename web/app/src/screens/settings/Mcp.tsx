import { StateBadge } from "../../components/pieces.tsx";
import { cn } from "@/lib/utils";
import { Table, td } from "../task/parts.tsx";
import { zip } from "../work/common.tsx";
import { Note, Panels, Section, type SetProps, SysSrc } from "./parts.tsx";
import { FrameText as F, McpText as T } from "./text.ts";
import { Src } from "./types.ts";
import { Tone } from "../../components/text.ts";

/** /settings/mcp (settings_sys.html "set-mcp"): each role's effective MCP configuration, then the declared (inactive) servers. */
export function Mcp({ c, x }: SetProps) {
  const m = c.MCP;
  if (!m) return null;
  const servers = m.Servers ?? [];
  return (
    <Panels>
      <Note>{T.Note}</Note>
      <Section id="mr-h" title={T.Title}>
        <Table label={T.Table} heads={[...T.Col]}>
          {m.Roles.map((r) => (
            <tr key={r.Role}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {r.Role}
              </th>
              <td className={td}>
                <code>{r.Template}</code> <SysSrc s={r.Src} />
              </td>
              <td className={td}>{r.Err ? <StateBadge tone={Tone.Bad}>{r.Err}</StateBadge> : F.None}</td>
              <td className={td}>
                {r.Connectors === Src.Off ? <StateBadge tone={Tone.Ok}>{Src.Off}</StateBadge> : r.Connectors === Src.On ? <StateBadge tone={Tone.Warn}>{Src.On}</StateBadge> : <StateBadge>{F.Unknown}</StateBadge>}
              </td>
            </tr>
          ))}
        </Table>
        <Note>{T.Strict(m.Strict)}</Note>
      </Section>
      <details id="ms-h" className="space-y-2">
        <summary className="cursor-pointer">{T.Advanced}</summary>
        {servers.length ? (
          <>
            <Note>{T.ServersNote}</Note>
            <Table label={T.ServersTable} heads={[...T.ServersCol]}>
              {zip(servers, x.mcp, T.ServersTable).map(({ a: s, b: v }) => (
                <tr key={`${s.Name}/${s.From}`}>
                  <th scope="row" className={cn(td, "text-left font-normal")}>
                    <code>{s.Name}</code>
                  </th>
                  <td className={td}>{s.Transport}</td>
                  <td className={td}>
                    <code>{s.Target}</code>
                    <span className="block text-xs text-muted-foreground">{v.args}</span>
                  </td>
                  <td className={td}>{v.env}</td>
                  <td className={td}>{v.headers}</td>
                  <td className={td}>
                    <code>{s.From}</code> <SysSrc s={s.Src} />
                  </td>
                  <td className={td}>{(s.Roles ?? []).join(", ")}</td>
                  <td className={td}>
                    <StateBadge tone={s.Tone}>{s.State}</StateBadge>
                  </td>
                </tr>
              ))}
            </Table>
          </>
        ) : (
          <Note>{T.NoServer}</Note>
        )}
      </details>
    </Panels>
  );
}
