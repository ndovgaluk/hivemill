import { StateBadge } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { Facts, Table, td } from "../task/parts.tsx";
import {
  Control,
  FRow,
  KeyEdit,
  Note,
  Panels,
  primaryCls,
  Section,
  SetForm,
  type SetProps,
  Toc,
} from "./parts.tsx";
import { FrameText, GuardText as T } from "./text.ts";
import { SetAction, Src, type GuardRuleGroup, SetField } from "./types.ts";

const GuardKindName = { Deny: "deny", Allow: "allow" } as const;
type GuardKind = (typeof GuardKindName)[keyof typeof GuardKindName];
import { Tone } from "../../components/text.ts";
import { SignInNote } from "../../components/SignInNote.tsx";

function RuleGroups({
  groups,
  kind,
}: {
  groups: GuardRuleGroup[];
  kind: GuardKind;
}) {
  const deny = kind === GuardKindName.Deny;
  return (
    <>
      {groups.map((g) => (
        <details key={g.ID} id={`${kind}-${g.ID}`} className={cn(PANEL, "p-2")}>
          <summary className="cursor-pointer">
            {g.Name}{" "}
            <span className="text-muted-foreground">
              {T.Rules(g.Rules.length)}
            </span>
          </summary>
          {g.Why && <Note>{g.Why}</Note>}
          <Table
            label={deny ? T.DenyOf(g.Name) : T.AllowOf(g.Name)}
            heads={[...(deny ? T.RuleCol : T.AllowCol)]}
          >
            {g.Rules.map((r) => (
              <tr key={r.Rule}>
                <th scope="row" className={cn(td, "text-left font-normal")}>
                  <code className="break-all">{r.Rule}</code>
                </th>
                <td className={td}>{r.Roles}</td>
                {deny && (
                  <td className={td}>
                    {r.Added ? (
                      <StateBadge tone={Tone.Ok}>{T.AddedHere}</StateBadge>
                    ) : (
                      T.Template
                    )}
                  </td>
                )}
              </tr>
            ))}
          </Table>
        </details>
      ))}
    </>
  );
}

/** /settings/guardrails (settings_more.html "set-guard"): permission modes, deny and allow rules, the worker guard, usage stops. Only tightening is offered. */
export function Guardrails({ c, x, signed }: SetProps) {
  const g = c.Ext?.Guard;
  if (!g) return null;
  const act = x.actions[SetAction.Guardrails];
  const deny = g.Deny ?? [];
  const allow = g.Allow ?? [];
  const err = g.RuleErr || g.TemplateErr || g.OverlayErr;
  return (
    <Panels>
      <Note>{T.Note}</Note>
      <Toc label={T.Parts} items={T.Toc} />
      <Section id="g-modes" title={T.Modes}>
        <Table label={T.Modes} heads={[...T.ModesCol]}>
          {g.Roles.map((r) => (
            <tr key={r.Role}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {r.Name}
              </th>
              <td className={td}>
                <code>{T.TemplatePath(r.Role)}</code>
              </td>
              <td className={td}>
                <code>{r.Mode}</code>
              </td>
              <td className={td}>{r.DefaultMode}</td>
            </tr>
          ))}
        </Table>
        {g.Roles[0] && <Note>{T.ModesNote(g.Roles[0].Mode)}</Note>}
      </Section>
      <Section id="g-add" title={T.Add}>
        {signed ? (
          <SetForm
            signed
            action={act}
            hidden={[[SetField.Op, T.Op.Deny]]}
            label={T.Add}
          >
            <FRow
              id="f-deny_rule"
              name={T.Rule}
              edit
              help={T.RuleHelp}
              helpId="h-deny_rule"
              ctl={
                <>
                  <Control
                    k="deny_rule"
                    name={SetField.Rule}
                    value={g.Entered}
                    err={g.RuleErr}
                    help
                    wide
                  />
                  <StateBadge>{T.Overlay}</StateBadge>
                </>
              }
              err={err}
              errId="e-deny_rule"
            />
            <div className="pt-2">
              <button type="submit" className={primaryCls}>
                {T.ReviewRule}
              </button>
            </div>
          </SetForm>
        ) : (
          <Note>
            <SignInNote text={T.SignIn} />
          </Note>
        )}
        <Note>{T.OverlayNote(g.OverlayPath)}</Note>
      </Section>
      <Section
        id="g-deny"
        title={T.Deny}
        extra={
          <span className="text-muted-foreground tabular-nums">{g.DenyN}</span>
        }
      >
        <Note>{T.DenyNote((g.Overlay ?? []).length)}</Note>
        {deny.length ? (
          <RuleGroups groups={deny} kind={GuardKindName.Deny} />
        ) : (
          <Note>{T.NoDeny}</Note>
        )}
      </Section>
      <Section
        id="g-allow"
        title={T.Allow}
        extra={
          <span className="text-muted-foreground tabular-nums">{g.AllowN}</span>
        }
      >
        <Note>{T.AllowNote}</Note>
        {allow.length ? (
          <RuleGroups groups={allow} kind={GuardKindName.Allow} />
        ) : (
          <Note>{T.NoAllow}</Note>
        )}
      </Section>
      <Section id="g-guard" title={T.Worker}>
        <Note>{T.WorkerNote}</Note>
        <Facts rows={(g.Checks ?? []).map((k) => [k.K, k.V])} />
        <h3 className="font-medium">{T.Protected}</h3>
        <Note>{T.ProtectedNote}</Note>
        <ul className="flex flex-wrap gap-2">
          {(g.Protected ?? []).map((p) => (
            <li key={p}>
              <code>{p}</code>
            </li>
          ))}
        </ul>
        <h3 className="font-medium">{T.Export}</h3>
        <p>
          <StateBadge>{g.ExportState}</StateBadge> {g.ExportLine}
        </p>
        {(g.Export ?? []).length > 0 && (
          <Table label={T.ExportTable} heads={[...T.ExportCol]}>
            {(g.Export ?? []).map((e) => (
              <tr key={e.K}>
                <th scope="row" className={cn(td, "text-left font-medium")}>
                  {e.K}
                </th>
                <td className={td}>
                  {e.V}
                  {e.Note && (
                    <span className="block text-xs text-muted-foreground">
                      {e.Note}
                    </span>
                  )}
                </td>
              </tr>
            ))}
          </Table>
        )}
        <h3 className="font-medium">{T.Network}</h3>
        <Note>{g.Network}</Note>
      </Section>
      <Section id="g-stops" title={T.Stops}>
        <Note>{T.StopsNote(g.HaltPct)}</Note>
        <FRow
          name={T.Halt}
          edit={false}
          help={T.HaltHelp}
          ctl={
            <>
              <span>{g.HaltPct}%</span>
              <StateBadge>{FrameText.Fixed}</StateBadge>
            </>
          }
        />
        {(g.Stops ?? []).map((s) => (
          <FRow
            key={s.Key}
            id={`f-${s.Key}`}
            name={s.Name}
            edit={false}
            help={s.Help}
            helpId={`h-${s.Key}`}
            ctl={
              <>
                <KeyEdit
                  k={s.Key}
                  label={s.Name}
                  value={s.Input}
                  shown={s.Value}
                  changed={s.Source !== Src.Default}
                  help={!!s.Help}
                />
                {s.Unit && (
                  <span className="text-sm text-muted-foreground">
                    {s.Unit}
                  </span>
                )}
                <StateBadge>{s.Source}</StateBadge>
              </>
            }
            err={s.Err}
            errId={`e-${s.Key}`}
          />
        ))}
        <Note>{T.StopsTail}</Note>
      </Section>
    </Panels>
  );
}
