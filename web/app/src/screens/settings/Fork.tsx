import { useEffect, useRef, useState } from "react";

import { inputCls, muted, Panels, primaryCls, Section, SetForm, type SetProps } from "./parts.tsx";
import { ForkText as T } from "./text.ts";
import { CIGate, SetAction, FORK_SWITCH_OFF, FORK_SWITCH_ON, ForkField, ForkKind, ProjectGateField, type CIGateName, type ForkPage, type ForkProjectGates, type ForkRow } from "./types.ts";
import { Ctl } from "@/lib/controls";

/** One fork setting: label, key, help, value and default, the control of its kind and a Save of its own. */
function Row({ r, signed, action }: { r: ForkRow; signed: boolean; action: string }) {
  const [v, setV] = useState(r.err ? r.entered : r.value);
  const ctl = useRef<HTMLInputElement & HTMLSelectElement>(null);
  const saving = useRef(false);
  useEffect(() => setV(r.err ? r.entered : r.value), [r.value, r.err, r.entered]);
  useEffect(() => {
    if (saving.current) ctl.current?.focus(); // the save re-rendered the page: focus goes back to the row
    saving.current = false;
  }, [r.value, r.err]);
  const id = `f-${r.key}`;
  const errId = `e-${r.key}`;
  const helpId = `h-${r.key}`;
  const common = { id, disabled: !signed, "aria-invalid": r.err ? true : undefined, "aria-describedby": r.err ? `${errId} ${helpId}` : helpId };
  let control;
  switch (r.kind) {
    case ForkKind.Switch:
      control = (
        <>
          <input ref={ctl} type="checkbox" role="switch" {...common} checked={v === FORK_SWITCH_ON} onChange={(e) => setV(e.target.checked ? FORK_SWITCH_ON : FORK_SWITCH_OFF)} />
          <input type="hidden" name={ForkField.Value} value={v} />
        </>
      );
      break;
    case ForkKind.Int:
      control = <input ref={ctl} type="number" name={ForkField.Value} min={r.min} max={r.max} {...common} value={v} onChange={(e) => setV(e.target.value)} className={inputCls} />;
      break;
    case ForkKind.Choice:
      control = (
        <select ref={ctl} name={ForkField.Value} {...common} value={v} onChange={(e) => setV(e.target.value)} className={inputCls}>
          {(r.options ?? []).map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
      );
      break;
    default:
      control = <input ref={ctl} type={r.kind === ForkKind.Url ? "url" : "text"} name={ForkField.Value} {...common} value={v} onChange={(e) => setV(e.target.value)} autoComplete="off" spellCheck={false} className={`${inputCls} w-full max-w-md`} />;
  }
  return (
    <div id={`set-${r.key}`} className={`space-y-1 border-b py-3 last:border-b-0 ${Ctl.Row}`} onSubmitCapture={() => (saving.current = true)}>
      <SetForm signed={signed} action={action} hidden={[[ForkField.Key, r.key]]} className="space-y-1">
        <div className="flex flex-wrap items-baseline gap-2">
          <label htmlFor={id} className="font-medium">
            {r.label}
          </label>
          <code className="text-xs">{r.key}</code>
        </div>
        <p id={helpId} className={muted}>
          {r.help} {T.Current(r.value)} · {r.changed ? T.DefaultIs(r.default) : T.Default}
        </p>
        <div className="flex flex-wrap items-center gap-2">
          {control}
          {signed && (
            <button type="submit" className={primaryCls} disabled={v === r.value && !r.err} aria-label={T.SaveLabel(r.label)}>
              {T.Save}
            </button>
          )}
        </div>
        {r.err && (
          <p id={errId} role="alert" className="text-sm text-destructive">
            {r.err}
          </p>
        )}
        {!signed && <code className="block text-xs">{r.cmd}</code>}
      </SetForm>
    </div>
  );
}

/** One project's merge gate: a select and its own Save, posted to /act/fork/project-gate. */
function GateRow({ row, factory, action, signed }: { row: NonNullable<ForkProjectGates["rows"]>[number]; factory: string; action: string; signed: boolean }) {
  const [v, setV] = useState<CIGateName>(row.mode);
  useEffect(() => setV(row.mode), [row.mode]);
  const id = `pg-${row.project}`;
  return (
    <div id={`set-${id}`} className="border-b py-3 last:border-b-0">
      <SetForm signed={signed} action={action} hidden={[[ProjectGateField.Project, row.project]]} className="flex flex-wrap items-center gap-2">
        <label htmlFor={id} className="font-medium">
          {row.name || row.project}
        </label>
        {row.name && row.name !== row.project && <code className="text-xs">{row.project}</code>}
        <select id={id} name={ProjectGateField.Mode} disabled={!signed} value={v} onChange={(e) => setV(e.target.value as CIGateName)} className={inputCls} aria-label={T.GateLabel(row.project)}>
          <option value={CIGate.Follow}>{T.GateFollow(factory)}</option>
          <option value={CIGate.PR}>{T.GatePR}</option>
          <option value={CIGate.Local}>{T.GateLocal}</option>
        </select>
        {signed ? (
          <button type="submit" className={primaryCls} disabled={v === row.mode} aria-label={T.SaveLabel(T.GateLabel(row.project))}>
            {T.Save}
          </button>
        ) : (
          <code className="block text-xs">{T.GateCmd(row.project)}</code>
        )}
      </SetForm>
    </div>
  );
}

/** /settings/fork (fork_settings.go): the fork's settings by group, then main's replaced switches, read-only. */
export function Fork({ c, x, signed }: SetProps) {
  const f: ForkPage | null | undefined = c.Fork;
  if (!f) return null;
  return (
    <Panels>
      <p className={muted}>{T.Lede}</p>
      {!signed && <p className={muted}>{T.SignedOut}</p>}
      {(f.groups ?? []).map((g, i) => (
        <Section key={g.name} id={`fork-g${i}`} title={g.name}>
          {g.help && <p className={muted}>{g.help}</p>}
          {(g.rows ?? []).map((r) => (
            <Row key={r.key} r={r} signed={signed} action={x.actions[SetAction.Fork]!} />
          ))}
        </Section>
      ))}
      {f.project_gates && (f.project_gates.rows ?? []).length > 0 && (
        <Section id="fork-gates" title={T.GateTitle}>
          <p className={muted}>{T.GateHelp}</p>
          {(f.project_gates.rows ?? []).map((r) => (
            <GateRow key={r.project} row={r} factory={f.project_gates!.factory} action={f.project_gates!.action} signed={signed} />
          ))}
        </Section>
      )}
      <Section id="fork-replaced" title={f.replaced_title}>
        <p className={muted}>{T.ReplacedNote}</p>
        <dl className="space-y-2 text-sm">
          {(f.replaced ?? []).map((r) => (
            <div key={r.key}>
              <dt className="font-medium">
                {r.label} <code className="text-xs">{r.key}</code>
              </dt>
              <dd className={muted}>{r.now}</dd>
            </div>
          ))}
        </dl>
      </Section>
    </Panels>
  );
}
