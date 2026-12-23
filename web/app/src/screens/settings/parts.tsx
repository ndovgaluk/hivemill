import { PANEL } from "@/components/panel";
import { Children, createContext, isValidElement, useContext, useState, type KeyboardEvent, type ReactNode } from "react";

import { cn } from "@/lib/utils";
import { useSubmit, WriteError, WriteForm } from "../../lib/writes.tsx";
import { FrameText as T } from "./text.ts";
import { SetAction, SetField, Src, type ConsoleView, type SetSrc, type SettingsDerived } from "./types.ts";
import { Ctl } from "@/lib/controls";

/** What every settings page gets: upstream's console view, derived.settings and whether a session is open. */
export interface SetProps {
  c: ConsoleView;
  x: SettingsDerived;
  signed: boolean;
  tz: number; // the envelope's tz_offset_min, for upstream's when
}

export const muted = "text-sm text-muted-foreground";
export const inputCls = "rounded border bg-background px-2 py-1 text-sm";
export const btnCls = Ctl.Button;
export const primaryCls = Ctl.Primary;
export const dangerCls = Ctl.Danger;

export function Note({ children, id }: { children: ReactNode; id?: string }) {
  return (
    <p id={id} className={muted}>
      {children}
    </p>
  );
}

/** A settings section with its h2 (settings pages' plain sections and .panel/.card ones alike). */
export function Section({ id, title, extra, children }: { id: string; title: ReactNode; extra?: ReactNode; children: ReactNode }) {
  return (
    <section aria-labelledby={id} className={cn(PANEL, "space-y-3 p-3")}>
      <div className="flex flex-wrap items-baseline gap-2">
        <h2 id={id} className="font-semibold">
          {title}
        </h2>
        {extra}
      </div>
      {children}
    </section>
  );
}

/** "Jump to" links of a page's sections. */
export function Toc({ label, items }: { label: string; items: readonly (readonly [string, string])[] }) {
  return (
    <nav aria-label={label} className="flex flex-wrap gap-3 text-sm">
      <span className="text-muted-foreground">{T.JumpTo}</span>
      {items.map(([id, name]) => (
        <a key={id} href={`#${id}`}>
          {name}
        </a>
      ))}
    </nav>
  );
}

/** settings_agents.html "setsrc": where a value comes from; marked when it is not the default. */
export function SrcMark({ word, title = T.SrcTitle }: { word: string; title?: string }) {
  return (
    <span title={title} className={cn("rounded border px-1 text-xs", word !== Src.Default ? "border-primary text-primary" : "text-muted-foreground")}>
      {word}
    </span>
  );
}

/** settings_sys.html "set-src": a SetSrc, marked when it comes from config. */
export function SysSrc({ s }: { s: SetSrc }) {
  return (
    <span title={s.Title} className={cn("rounded border px-1 text-xs", s.Word === Src.Config ? "border-primary text-primary" : "text-muted-foreground")}>
      {s.Word}
    </span>
  );
}

/** One .frow: the label (a <label> when the row has a control) with its help, the control column and the error. */
export function FRow({ id, name, edit, help, helpId, ctl, err, errId, extra }: { id?: string; name: string; edit: boolean; help?: ReactNode; helpId?: string; ctl: ReactNode; err?: string; errId?: string; extra?: ReactNode }) {
  return (
    <div className={cn("grid gap-x-4 gap-y-1 border-b py-2 last:border-b-0 md:grid-cols-[1fr_auto]", Ctl.Row)}>
      <div className="space-y-0.5">
        {edit && id ? (
          <label htmlFor={id} className="font-medium">
            {name}
          </label>
        ) : (
          <span className="font-medium">{name}</span>
        )}
        {help && (
          <span id={helpId} className="block text-xs text-muted-foreground">
            {help}
          </span>
        )}
      </div>
      <div className="flex flex-wrap items-center gap-2">{ctl}</div>
      {extra}
      {err && (
        <p id={errId} className="text-sm text-destructive md:col-span-2">
          {err}
        </p>
      )}
    </div>
  );
}

/** A text or select control with upstream's ids: f-KEY, help h-KEY, error e-KEY. */
export function Control({ k, name = k, value, options, numeric, err, help, wide }: { k: string; name?: string; value: string; options?: string[] | null; numeric?: boolean; err?: string; help?: boolean; wide?: boolean }) {
  const described = [err ? `e-${k}` : "", help ? `h-${k}` : ""].filter(Boolean).join(" ") || undefined;
  if (options?.length) {
    return (
      <select id={`f-${k}`} name={name} defaultValue={value} aria-invalid={err ? true : undefined} aria-describedby={described} className={inputCls}>
        {options.map((o) => (
          <option key={o}>{o}</option>
        ))}
      </select>
    );
  }
  return <input id={`f-${k}`} name={name} defaultValue={value} inputMode={numeric ? "numeric" : undefined} autoComplete="off" spellCheck={false} aria-invalid={err ? true : undefined} aria-describedby={described} className={cn(inputCls, wide && "w-full max-w-xl")} />;
}

export function Val({ children }: { children: ReactNode }) {
  return <span className="tabular-nums">{children}</span>;
}

/** HM-156: panels go side by side from a 1100 px content width (Settings.tsx makes the content area the container). */
export const PanelsCls = {
  Many: "gap-3 [&>*]:mb-3 [&>*]:break-inside-avoid [&>:not(section)]:[column-span:all] @min-[1100px]:columns-2",
  /** A single panel is not stretched past 900 px. */
  One: "max-w-[900px] space-y-3",
} as const;
const SECTION_TAG = "section";

/** HM-156: a settings page's panels in two columns on a wide content area, one below that. CSS columns keep the DOM
 *  order (top to bottom, then the second column) for keyboard and screen readers; a panel is never split, and what is
 *  not a panel (a note, the jump links) spans both columns. */
export function Panels({ children }: { children: ReactNode }) {
  const panels = Children.toArray(children).filter((c) => isValidElement(c) && (c.type === Section || c.type === SECTION_TAG)).length;
  return <div className={panels < 2 ? PanelsCls.One : PanelsCls.Many}>{children}</div>;
}

/** A console form: rendered only when signed in (otherwise its rows sit in a plain block), with the page's hidden fields. */
export function SetForm({ signed, action, hidden = [], label, className, resetOnSave, children }: { signed: boolean; action: string; hidden?: [string, string][]; label?: string; className?: string; resetOnSave?: boolean; children: ReactNode }) {
  if (!signed) return <div className={className}>{children}</div>;
  return (
    <WriteForm action={action} hidden={hidden} label={label} className={className} resetOnSave={resetOnSave}>
      {children}
    </WriteForm>
  );
}

/** A form's footer with its submit button. */
export function Foot({ children, cls = primaryCls, name, value, label }: { children: ReactNode; cls?: string; name?: string; value?: string; label?: string }) {
  return (
    <div className="pt-2">
      <button type="submit" className={cls} name={name} value={value} aria-label={label}>
        {children}
      </button>
    </div>
  );
}

export function Cmd({ children }: { children: ReactNode }) {
  return (
    <pre className="overflow-x-auto rounded bg-muted p-2 text-xs">
      <code>{children}</code>
    </pre>
  );
}

/** settings_agents.html "setrow": a setRow with its control (select with options, else a numeric input) or its shown value. */
export function SetRowView({ r }: { r: import("./types.ts").SetRow }) {
  const help = (r.Help || r.Cmd || r.Link) && (
    <>
      {r.Help}
      {r.Cmd && (
        <>
          {" "}
          <code>{r.Cmd}</code>
        </>
      )}
      {r.Link && (
        <>
          {" "}
          <a href={r.Link}>{r.LinkText}</a>
        </>
      )}
    </>
  );
  return (
    <FRow
      id={`f-${r.Key}`}
      name={r.Name}
      edit={false}
      help={help}
      helpId={`h-${r.Key}`}
      ctl={
        <>
          {r.Link && !r.Edit ? (
            <code className="text-sm">{r.Shown}</code> // the same key as another row's: changed there, so one place per setting
          ) : (
            <KeyEdit k={r.Key} label={r.Name} value={r.Value} shown={r.Shown} options={r.Options} changed={r.Src !== Src.Default} help={!!help} />
          )}
          <SrcMark word={r.Src} />
        </>
      }
      err={r.Err}
      errId={`e-${r.Key}`}
    />
  );
}

/** The page's form actions, for controls that sit outside a page's own forms (KeyEdit). */
export const SetActionsContext = createContext<Record<string, string>>({});

const ENTER = "Enter";

/**
 * HM-166/HM-167: one setting's own control. It posts to /settings/set (Save) and /settings/reset (Reset to default)
 * without a form element, so it may sit inside a page's group form. A secret is a password field that starts empty.
 */
export function KeyEdit({ k, label = k, value, shown, secret, isSet, changed = true, options, help }: { k: string; label?: string; value: string; shown?: string; secret?: boolean; isSet?: boolean; changed?: boolean; options?: string[] | null; help?: boolean }) {
  const actions = useContext(SetActionsContext);
  const s = useSubmit();
  const [v, setV] = useState(secret ? "" : value);
  if (!actions[SetAction.Set]) return <code className="text-sm">{shown ?? value}</code>; // signed out: read-only
  const save = () => void s.send(actions[SetAction.Set] ?? "", [[SetField.Key, k], [SetField.Value, v]]);
  const reset = () => void s.send(actions[SetAction.Reset] ?? "", [[SetField.Key, k]]);
  const onKey = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key !== ENTER) return;
    e.preventDefault(); // inside a group form Enter would post the group instead
    save();
  };
  const id = `k-${k}`;
  const described = help ? `h-${k}` : undefined; // the row's help (FRow helpId)
  return (
    <span className="inline-flex flex-wrap items-center gap-2" aria-busy={s.busy}>
      {options?.length ? (
        <select id={id} value={v} onChange={(e) => setV(e.target.value)} aria-label={label} aria-describedby={described} className={inputCls}>
          {options.map((o) => (
            <option key={o}>{o}</option>
          ))}
        </select>
      ) : (
        <input id={id} type={secret ? "password" : "text"} value={v} onChange={(e) => setV(e.target.value)} onKeyDown={onKey} aria-label={label} aria-describedby={described} autoComplete={secret ? "new-password" : "off"} spellCheck={false} placeholder={secret ? (isSet ? T.SecretSet : T.SecretUnset) : undefined} className={inputCls} />
      )}
      <button type="button" className={btnCls} onClick={save} disabled={s.busy || (!secret && v === value)} aria-label={T.SaveOne(k)}>
        {T.SaveWord}
      </button>
      {changed && (
        <button type="button" className={btnCls} onClick={reset} disabled={s.busy} aria-label={T.ResetLabel(k)}>
          {T.Reset}
        </button>
      )}
      {s.error && (
        <span role="alert" className="text-sm text-destructive">
          <WriteError error={s.error} />
        </span>
      )}
    </span>
  );
}
