import { StateBadge } from "../../components/pieces.tsx";
import { cn } from "@/lib/utils";
import { Table, td } from "../task/parts.tsx";
import {
  dangerCls,
  FRow,
  inputCls,
  Note,
  Panels,
  primaryCls,
  Section,
  SetForm,
  type SetProps,
} from "./parts.tsx";
import { KeysText as T } from "./text.ts";
import { SetAction, type SecretRow, SetField } from "./types.ts";
import { Tone } from "../../components/text.ts";
import { SignInNote } from "../../components/SignInNote.tsx";

const State = ({ s }: { s: SecretRow }) =>
  s.Set ? (
    <StateBadge tone={Tone.Ok}>{T.Set}</StateBadge>
  ) : (
    <StateBadge>{T.NotSet}</StateBadge>
  );

/** /settings/keys (settings_more.html "set-keys"): secrets by name only; a value is never sent to the page, and the add form's value field is a password field. */
export function Keys({ c, x, signed }: SetProps) {
  const k = c.Ext?.Keys;
  if (!k) return null;
  const act = x.actions[SetAction.Keys];
  if (!signed) {
    return (
      <div className="space-y-3">
        <Note>{T.Note}</Note>
        <Note>
          <SignInNote text={T.SignIn} />
        </Note>
      </div>
    );
  }
  const stored = k.Stored ?? [];
  return (
    <Panels>
      <Note>{T.Note}</Note>
      <Section id="k-factory" title={T.Factory}>
        <Table label={T.FactoryTable} heads={[...T.FactoryCol]}>
          {(k.Factory ?? []).map((s) => (
            <tr key={s.Name}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {s.Name}
              </th>
              <td className={td}>{s.Use}</td>
              <td className={td}>
                <State s={s} />
              </td>
              <td className={td}>{s.Source}</td>
              <td className={td}>{s.Changed}</td>
            </tr>
          ))}
        </Table>
      </Section>
      <Section id="k-asc" title={T.Asc}>
        <Note>
          {(k.IOS ?? []).length ? T.Ios((k.IOS ?? []).join(", ")) : T.NoIos}
        </Note>
        {(k.Env ?? []).length > 0 && (
          <>
            <Table label={T.EnvTable} heads={[...T.EnvCol]}>
              {(k.Env ?? []).map((s) => (
                <tr key={s.Name}>
                  <th scope="row" className={cn(td, "text-left font-normal")}>
                    <code>{s.Name}</code>
                  </th>
                  <td className={td}>{s.Use}</td>
                  <td className={td}>
                    {s.Set ? (
                      <StateBadge tone={Tone.Ok}>{T.Set}</StateBadge>
                    ) : (
                      <StateBadge tone={Tone.Warn}>{T.Missing}</StateBadge>
                    )}
                  </td>
                  <td className={td}>{s.Changed}</td>
                </tr>
              ))}
            </Table>
            <Note>{T.EnvNote}</Note>
          </>
        )}
      </Section>
      <Section id="k-stored" title={T.Stored}>
        <Note>{T.StoredWhere(k.StoreWhere)}</Note>
        <Note>{k.Readers}</Note>
        {k.StoreErr && (
          <p role="alert" className="text-destructive">
            {k.StoreErr}
          </p>
        )}
        {stored.length ? (
          <Table label={T.StoredTable} heads={[...T.StoredCol, ""]}>
            {stored.map((s) => (
              <tr key={s.Name}>
                <th scope="row" className={cn(td, "text-left font-normal")}>
                  <code>{s.Name}</code>
                </th>
                <td className={td}>{s.Use}</td>
                <td className={td}>
                  <State s={s} />
                </td>
                <td className={td}>{s.Source}</td>
                <td className={td}>{s.Changed}</td>
                <td className={td}>
                  <SetForm
                    signed
                    action={act}
                    hidden={[
                      [SetField.Op, T.Op.Delete],
                      [SetField.Name, s.Name],
                    ]}
                  >
                    <button
                      type="submit"
                      className={dangerCls}
                      aria-label={T.DeleteOf(s.Name)}
                    >
                      {T.Delete}
                    </button>
                  </SetForm>
                </td>
              </tr>
            ))}
          </Table>
        ) : (
          <Note>{T.NoStored}</Note>
        )}
        <h3 className="font-medium">{T.AddTitle}</h3>
        <SetForm
          signed
          action={act}
          hidden={[[SetField.Op, T.Op.Set]]}
          label={T.AddTitle}
          resetOnSave
        >
          <FRow
            id="k-name"
            name={T.Name}
            edit
            help={T.NameHelp}
            helpId="k-name-h"
            err={k.NameErr}
            errId="k-name-e"
            ctl={
              <input
                id="k-name"
                name={SetField.Name}
                defaultValue={k.Name}
                maxLength={64}
                autoComplete="off"
                spellCheck={false}
                aria-invalid={k.NameErr ? true : undefined}
                aria-describedby="k-name-h"
                className={inputCls}
              />
            }
          />
          {/* The value is never prefilled: a secret does not come back to the page. */}
          <FRow
            id="k-value"
            name={T.Value}
            edit
            help={T.ValueHelp}
            helpId="k-value-h"
            err={k.ValueErr}
            errId="k-value-e"
            ctl={
              <input
                id="k-value"
                name={SetField.Value}
                type="password"
                autoComplete="new-password"
                aria-invalid={k.ValueErr ? true : undefined}
                aria-describedby="k-value-h"
                className={inputCls}
              />
            }
          />
          <div className="pt-2">
            <button type="submit" className={primaryCls}>
              {T.Save}
            </button>
          </div>
        </SetForm>
      </Section>
    </Panels>
  );
}
