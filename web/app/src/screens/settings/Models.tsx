import { StateBadge } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { Table, td, tdNum } from "../task/parts.tsx";
import { zip } from "../work/common.tsx";
import { Note, Panels, Section, type SetProps } from "./parts.tsx";
import { ModelsText as T } from "./text.ts";
import { SetLink } from "./types.ts";
import { Tone } from "../../components/text.ts";

/** /settings/models (models.html): the models with their roles and this week's usage, then the reference prices. */
export function Models({ c, x }: SetProps) {
  const m = c.Models;
  if (!m) return null;
  const rows = zip(m.Rows, x.models, T.Table);
  return (
    <Panels>
      <Section id="models-h" title={T.Title} extra={<a href={m.SpendURL}>{T.Spend}</a>}>
        <Note>{T.Week(m.Week)}</Note>
        {!m.Sessions && (
          <div className={cn(PANEL, "space-y-1 p-3")}>
            <h3 className="font-medium">{T.NoActivity}</h3>
            <p>
              {T.NoActivityText}
              <a href={x.links[SetLink.Tasks]}>{T.OpenTasks}</a>
              {T.Or}
              <a href={T.Last30Href}>{T.Last30}</a>.
            </p>
          </div>
        )}
        <Table label={T.Table} heads={[...T.Col]} numeric={[3, 4]}>
          {rows.map(({ a: r, b: v }) => (
            <tr key={r.Name}>
              <th scope="row" className={cn(td, "text-left font-normal")}>
                <code>{r.Name}</code>
                {!r.Allowed && (
                  <span className="block">
                    <StateBadge tone={Tone.Warn}>{T.NotAllowed}</StateBadge>
                  </span>
                )}
              </th>
              <td className={td}>
                {(r.Roles ?? []).length ? (
                  <span className="flex flex-wrap gap-2">
                    {zip(r.Roles ?? [], v.role_hrefs, T.Table).map(({ a: role, b: href }) => (
                      <a key={role.Name} href={href}>
                        {role.Name}
                      </a>
                    ))}
                  </span>
                ) : (
                  <span className="text-muted-foreground">{T.NoRole}</span>
                )}
              </td>
              <td className={td}>{r.Allowed ? r.Efforts : <span className="text-muted-foreground">{T.NotAvailable}</span>}</td>
              <td className={tdNum}>{v.tokens}</td>
              <td className={tdNum}>{v.cost}</td>
            </tr>
          ))}
        </Table>
        <Note>{T.UsageNote}</Note>
      </Section>
      <Section id="model-prices-h" title={T.Prices}>
        <Note>{T.PricesNote(m.PricesAsOf)}</Note>
        <Table label={T.PricesTable} heads={[...T.PricesCol]} numeric={[1, 2, 3, 4, 5]}>
          {m.Rows.map((r) => (
            <tr key={r.Name}>
              <th scope="row" className={cn(td, "text-left font-normal")}>
                <code>{r.Name}</code>
                {r.Fast && <span className="block text-muted-foreground">{r.Fast}</span>}
              </th>
              {(r.Rates ?? []).length ? (
                (r.Rates ?? []).map((rate, i) => (
                  <td key={i} className={tdNum}>
                    {rate}
                  </td>
                ))
              ) : (
                <td colSpan={5} className={tdNum}>
                  {T.NotPriced}
                </td>
              )}
            </tr>
          ))}
        </Table>
      </Section>
    </Panels>
  );
}
