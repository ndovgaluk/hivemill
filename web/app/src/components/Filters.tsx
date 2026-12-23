import { type FormEvent, useId } from "react";

import type { FiltersDerived } from "../api.ts";
import { navigate } from "../router.ts";
import { encode } from "../lib/query.ts";
import { Button } from "@/ui";
import { ButtonVariant } from "@/ui/constants";
import { FilterField, FilterText } from "./text.ts";
import { cn } from "@/lib/utils";
import { Ctl } from "@/lib/controls";

export const FIELD = "h-8 rounded-md border border-input bg-background px-2 text-sm";

/**
 * The shell's filter bar: page.html's filters block, drawn from derived.filters (shown, hidden fields, presets and
 * Reset are the server's). Submitting reads the form as a GET would and navigates inside the app.
 */
export function Filters({ f }: { f: FiltersDerived }) {
  const id = useId();
  if (!f.show) return null;
  const fieldId = (name: string) => `${id}-${name}`;
  return (
    <details className="text-sm" open={f.open || undefined}>
      <summary className={cn(Ctl.Disclosure, "-mx-2 inline-block")}>
        {FilterText.Summary} <span className={f.on ? "font-semibold" : "text-muted-foreground"}>{f.summary}</span>
      </summary>
      <form method="get" action={f.action} onSubmit={submitGet(f.action)} className="mt-2 flex flex-wrap items-end gap-3" aria-label={FilterText.Summary}>
        {f.hidden?.map((h, i) => <input key={`${h.K}-${i}`} type="hidden" name={h.K} value={h.V} />)}
        {f.date_filters ? (
          <DateRange f={f} id={id} />
        ) : (
          <label htmlFor={fieldId(FilterField.Days)} className="flex flex-col gap-1">
            {FilterText.Range}
            <select id={fieldId(FilterField.Days)} name={FilterField.Days} defaultValue={String(f.days)} className={FIELD}>
              {f.ranges?.map((d) => (
                <option key={d} value={d}>
                  {FilterText.RangeOption(d)}
                </option>
              ))}
            </select>
          </label>
        )}
        <Choice id={fieldId(FilterField.Machine)} name={FilterField.Machine} label={FilterText.Machine} all={FilterText.AllMachines} options={f.machines} value={f.machine} />
        <Choice id={fieldId(FilterField.Harness)} name={FilterField.Harness} label={FilterText.Harness} all={FilterText.AllHarnesses} options={f.harnesses} value={f.harness} />
        <p className="flex items-center gap-2">
          {f.reset && <a href={f.reset}>{FilterText.Reset}</a>}
          <Button type="submit" size="sm" variant={ButtonVariant.Default}>
            {FilterText.Apply}
          </Button>
        </p>
        <p className="w-full text-muted-foreground">{FilterText.ScopeHint}</p>
      </form>
    </details>
  );
}

/** A GET form's submit inside the app: the fields as a browser would send them, then an in-app navigation. */
export function submitGet(action: string) {
  return (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const v = new URLSearchParams();
    for (const [k, x] of new FormData(e.currentTarget)) v.append(k, String(x));
    // an empty field is sent by a browser GET too; the server reads "" as unset
    const q = encode(v);
    navigate(q ? `${action}?${q}` : action);
  };
}

/** page.html's date-range block: the server's presets, the hidden days field, From and To with the help and error. */
export function DateRange({ f, id }: { f: FiltersDerived; id: string }) {
  const fieldId = (name: string) => `${id}-${name}`;
  const described = `${fieldId("help")}${f.range_err ? ` ${fieldId("err")}` : ""}`;
  return (
    <>
      <div role="group" aria-label={FilterText.Presets} className="flex gap-2">
        {f.presets?.map((p) => (
          <a key={p.href} href={p.href} aria-current={p.current ? "true" : undefined} className={p.current ? "font-semibold" : undefined}>
            {p.label}
          </a>
        ))}
      </div>
      {f.preset_days && <input type="hidden" name={FilterField.Days} value={f.preset_days} />}
      <DateField id={fieldId(FilterField.From)} name={FilterField.From} label={FilterText.From} value={f.from} invalid={!!f.range_err} describedBy={described} />
      <DateField id={fieldId(FilterField.To)} name={FilterField.To} label={FilterText.To} value={f.to} invalid={!!f.range_err} describedBy={described} />
      <p id={fieldId("help")} className="w-full text-muted-foreground">
        {FilterText.RangeHelp}
      </p>
      {f.range_err && (
        <p id={fieldId("err")} className="w-full text-destructive">
          {f.range_err}
        </p>
      )}
    </>
  );
}

function DateField(p: { id: string; name: string; label: string; value: string; invalid: boolean; describedBy: string }) {
  return (
    <label htmlFor={p.id} className="flex flex-col gap-1">
      {p.label}
      <input id={p.id} type="date" name={p.name} defaultValue={p.value} aria-invalid={p.invalid || undefined} aria-describedby={p.describedBy} className={FIELD} />
    </label>
  );
}

export function Choice(p: { id: string; name: string; label: string; all: string; options: string[] | null; value: string }) {
  return (
    <label htmlFor={p.id} className="flex flex-col gap-1">
      {p.label}
      <select id={p.id} name={p.name} defaultValue={p.value} className={FIELD}>
        <option value="">{p.all}</option>
        {p.options?.map((o) => (
          <option key={o}>{o}</option>
        ))}
      </select>
    </label>
  );
}
