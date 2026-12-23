import { StateBadge } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { Table, td, tdNum } from "../task/parts.tsx";
import { btnCls, Cmd, inputCls, Note, primaryCls, Section, SysSrc, type SetProps } from "./parts.tsx";
import { FrameText, SkillsText as T } from "./text.ts";
import { SetLink, SKILLS_ACTION, type Plugin, SetField } from "./types.ts";

function Plugins({ label, ps }: { label: string; ps: Plugin[] }) {
  return (
    <Table label={label} heads={[...T.PluginCol]} numeric={[2]}>
      {ps.map((p) => (
        <tr key={p.Name}>
          <th scope="row" className={cn(td, "text-left font-normal")}>
            <code>{p.Name}</code>
          </th>
          <td className={td}>{p.Version || FrameText.None}</td>
          <td className={tdNum}>{p.Skills}</td>
          <td className={td}>
            <code>{p.Where}</code>
          </td>
          <td className={td}>{p.Description}</td>
        </tr>
      ))}
    </Table>
  );
}

/** /settings/skills (settings_sys.html "set-skills"): the registered third-party skills with their search, then the role and kit plugins. */
export function Skills({ c, x }: SetProps) {
  const s = c.Skills;
  if (!s) return null;
  const skills = s.Skills ?? [];
  const role = s.RolePlugins ?? [];
  const kit = s.KitPlugins ?? [];
  const all = x.links[SetLink.Skills];
  return (
    <div className="space-y-3">
      <Note>{T.Note}</Note>
      <Section id="sk-h" title={<>{T.Title} <SysSrc s={s.Src} /></>}>
        <form method="get" action={SKILLS_ACTION} role="search" aria-label={T.SearchForm} className="flex flex-wrap items-center gap-2">
          {x.context.map((f) => (
            <input key={f.K} type="hidden" name={f.K} value={f.V} />
          ))}
          <label htmlFor="skill-query">{T.Search}</label>
          <input id="skill-query" type="search" name={SetField.Query} defaultValue={s.Query} aria-describedby="skill-search-help" className={inputCls} />
          <button type="submit" className={primaryCls}>
            {T.Search}
          </button>
          {s.Query && (
            <a className={btnCls} href={all}>
              {T.Clear}
            </a>
          )}
        </form>
        <Note id="skill-search-help">{T.Help(skills.length, s.Total)}</Note>
        {!s.Total ? (
          <Note>{T.NoneRegistered}</Note>
        ) : !skills.length ? (
          <div className={cn(PANEL, "space-y-2 p-3")}>
            <h3 className="font-medium">{T.NoMatch(s.Query)}</h3>
            <p>{T.NoMatchText}</p>
            <a className={btnCls} href={all}>
              {T.ShowAll}
            </a>
          </div>
        ) : (
          <>
            {s.Missing > 0 && <Note>{T.Missing(s.Missing)}</Note>}
            <Table label={T.Table} heads={[...T.Col]}>
              {skills.map((k) => (
                <tr key={k.Name}>
                  <th scope="row" className={cn(td, "text-left font-normal")}>
                    <code>{k.Name}</code>
                    <span className="block text-xs">{k.Description || T.NoDescription}</span>
                    {k.DescriptionMore && (
                      <details>
                        <summary className="cursor-pointer text-xs">{T.More}</summary>
                        <p className="text-xs">{k.DescriptionMore}</p>
                      </details>
                    )}
                  </th>
                  <td className={td}>
                    {k.Repo ? (
                      <a href={k.Repo} rel="noreferrer">
                        {k.Author || k.Repo}
                      </a>
                    ) : (
                      k.Author
                    )}
                  </td>
                  <td className={td}>
                    <code title={k.Commit}>{k.Short}</code>
                  </td>
                  <td className={td}>
                    {k.License} <SysSrc s={k.LicSrc} />
                  </td>
                  <td className={td}>{k.Roles}</td>
                  <td className={td}>{k.UseWhen}</td>
                  <td className={td}>
                    <StateBadge tone={k.Tone}>{k.State}</StateBadge>
                    {k.Why && <span className="block text-xs text-muted-foreground">{k.Why}</span>}
                  </td>
                </tr>
              ))}
            </Table>
            <Note>{T.AccessNote}</Note>
            {skills
              .filter((k) => k.Install)
              .map((k) => (
                <div key={k.Name} id={`inst-${k.Name}`} className="space-y-1">
                  <h3 className="font-medium">{T.Install(k.Name, k.Short)}</h3>
                  {k.Unlink && (
                    <>
                      <Note>{T.Unlink}</Note>
                      <Cmd>{k.Unlink}</Cmd>
                    </>
                  )}
                  <Cmd>{k.Install}</Cmd>
                </div>
              ))}
          </>
        )}
      </Section>
      <Section id="rp-h" title={T.RolePlugins}>
        {role.length ? (
          <>
            <Note>{T.RolePluginsNote}</Note>
            <Plugins label={T.RolePlugins} ps={role} />
          </>
        ) : (
          <Note>{s.NoRepo ? T.NoRepoRole : T.NoRolePlugin}</Note>
        )}
      </Section>
      <Section id="kp-h" title={T.KitPlugins}>
        {kit.length ? <Plugins label={T.KitPlugins} ps={kit} /> : <Note>{s.NoRepo ? T.NoRepoKit : T.NoKitPlugin}</Note>}
      </Section>
    </div>
  );
}
