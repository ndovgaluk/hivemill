import { StateBadge } from "../../components/pieces.tsx";
import { Tone } from "../../components/text.ts";
import { Role } from "../../constants.ts";
import { cn } from "@/lib/utils";
import { Table, td } from "../task/parts.tsx";
import { btnCls, dangerCls, FRow, inputCls, Panels, primaryCls, Section, SetForm, type SetProps } from "./parts.tsx";
import { UsersText as T } from "./text.ts";
import { SetAction, SetField, type UserRow, type UsersView } from "./types.ts";

const F = T.Field;

function State({ u }: { u: UserRow }) {
  if (u.disabled) return <StateBadge tone={Tone.Muted}>{T.Disabled}</StateBadge>;
  if (u.locked) return <StateBadge tone={Tone.Warn}>{T.Locked}</StateBadge>;
  return <StateBadge tone={Tone.Ok}>{T.Active}</StateBadge>;
}

function RoleSelect({ id, name, roles, value, disabled, label }: { id: string; name: string; roles: UsersView["roles"]; value: string; disabled?: boolean; label?: string }) {
  return (
    <select id={id} name={name} defaultValue={value} disabled={disabled} aria-label={label} className={inputCls}>
      {roles.map((r) => (
        <option key={r.id} value={r.id}>
          {r.label}
        </option>
      ))}
    </select>
  );
}

/** The actions of one user's row: each its own form, so a server error shows next to the action that failed. */
function RowActions({ u, act, roles }: { u: UserRow; act: string; roles: UsersView["roles"] }) {
  const one = (op: string): [string, string][] => [
    [F.Name, u.name],
    [SetField.Op, op],
  ];
  return (
    <div className="flex flex-wrap items-center gap-2">
      <SetForm signed action={act} hidden={one(T.Op.Role)} className="flex items-center gap-1">
        <RoleSelect id={`u-role-${u.name}`} name={F.Role} roles={roles} value={u.role} disabled={u.last_super} label={T.RoleOf(u.name)} />
        <button type="submit" className={btnCls} disabled={u.last_super}>
          {T.ChangeRole}
        </button>
      </SetForm>
      {!u.self && !u.last_super && (
        <SetForm signed action={act} hidden={one(u.disabled ? T.Op.Enable : T.Op.Disable)}>
          <button type="submit" className={btnCls}>
            {u.disabled ? T.Enable : T.Disable}
          </button>
        </SetForm>
      )}
      <SetForm signed action={act} hidden={one(T.Op.Password)} className="flex items-center gap-1" resetOnSave>
        <input name={F.Password} type="password" autoComplete="new-password" aria-label={T.NewPassOf(u.name)} className={inputCls} />
        <button type="submit" className={btnCls}>
          {T.SetPassword}
        </button>
      </SetForm>
      {!u.self && !u.last_super && (
        <SetForm signed action={act} hidden={one(T.Op.Delete)}>
          <button type="submit" className={dangerCls} aria-label={T.DeleteOf(u.name)}>
            {T.Delete}
          </button>
        </SetForm>
      )}
      {u.last_super && <span className="text-xs text-muted-foreground">{T.LastSuper}</span>}
    </div>
  );
}

/** /settings/users (HM-183): the console's users, for a super admin; the server sends the page to nobody else. */
export function Users({ c, x }: SetProps) {
  const v = c.Users;
  const act = x.actions[SetAction.Users];
  if (!v || !act) return null;
  return (
    <Panels>
      <Section id="u-list" title={T.Title}>
        <Table label={T.Table} heads={[...T.Col]}>
          {v.rows.map((u) => (
            <tr key={u.name}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {u.name}
                {u.self && <span className="ml-1 font-normal text-muted-foreground">{T.You}</span>}
              </th>
              <td className={td}>{v.roles.find((r) => r.id === u.role)?.label ?? u.role}</td>
              <td className={td}>
                <State u={u} />
              </td>
              <td className={td}>{u.created.slice(0, 10)}</td>
              <td className={td}>
                <RowActions u={u} act={act} roles={v.roles} />
              </td>
            </tr>
          ))}
        </Table>
      </Section>
      <Section id="u-add" title={T.AddTitle}>
        <SetForm signed action={act} hidden={[[SetField.Op, T.Op.Add]]} label={T.AddTitle} resetOnSave>
          <FRow id="u-name" name={T.Name} edit help={v.rules[0] ?? ""} helpId="u-name-h" ctl={<input id="u-name" name={F.Name} maxLength={64} autoComplete="off" spellCheck={false} aria-describedby="u-name-h" className={inputCls} />} />
          <FRow id="u-new-role" name={T.Role} edit ctl={<RoleSelect id="u-new-role" name={F.Role} roles={v.roles} value={Role.Admin} />} />
          <FRow id="u-pass" name={T.Password} edit help={v.rules[1] ?? ""} helpId="u-pass-h" ctl={<input id="u-pass" name={F.Password} type="password" autoComplete="new-password" aria-describedby="u-pass-h" className={inputCls} />} />
          <div className="pt-2">
            <button type="submit" className={primaryCls}>
              {T.Add}
            </button>
          </div>
        </SetForm>
      </Section>
    </Panels>
  );
}
