import { Fragment, useContext, useState } from "react";

import { btnCls, FRow, inputCls, KeyEdit, muted, Section, SetActionsContext, type SetProps } from "./parts.tsx";
import { BuiltinText as T, FrameText } from "./text.ts";
import { BUILTIN_LIST_SEP, BuiltinKind, PriceField, SetAction, SetField, type BuiltinRow, type PriceFieldName } from "./types.ts";
import { useSubmit, WriteError } from "@/lib/writes";

type Prices = Record<string, Record<PriceFieldName, number>>;
const FIELDS = Object.values(PriceField);

/** model_prices as a table: one number field per model and price kind, one Save for the table. */
function PricesEdit({ r }: { r: BuiltinRow }) {
  const actions = useContext(SetActionsContext);
  const s = useSubmit();
  const [p, setP] = useState<Prices>(() => JSON.parse(r.value) as Prices);
  const models = Object.keys(p).sort();
  if (!actions[SetAction.Set]) return <code className="text-sm">{r.value}</code>;
  const set = (m: string, f: PriceFieldName, v: string) => setP({ ...p, [m]: { ...p[m]!, [f]: Number(v) } });
  return (
    <div className="space-y-2" aria-busy={s.busy}>
      <table className="text-sm">
        <thead>
          <tr>
            <th className="pr-2 text-left">{T.Model}</th>
            {FIELDS.map((f) => (
              <th key={f} className="pr-2 text-left">
                {T.Price[f]}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {models.map((m) => (
            <tr key={m}>
              <td className="pr-2">
                <code>{m}</code>
              </td>
              {FIELDS.map((f) => (
                <td key={f} className="pr-2">
                  <input type="number" min={0} step="any" value={p[m]![f]} onChange={(e) => set(m, f, e.target.value)} aria-label={T.PriceLabel(m, T.Price[f]!)} className={`${inputCls} w-24`} />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      <SaveReset r={r} s={s} save={T.SavePrices} value={JSON.stringify(p)} />
    </div>
  );
}

/** One Save of a whole value, Reset to default once it is changed, and the server's refusal. */
function SaveReset({ r, s, save, value }: { r: BuiltinRow; s: ReturnType<typeof useSubmit>; save: string; value: string }) {
  const actions = useContext(SetActionsContext);
  return (
    <span className="inline-flex flex-wrap items-center gap-2">
      <button type="button" className={btnCls} disabled={s.busy} onClick={() => void s.send(actions[SetAction.Set] ?? "", [[SetField.Key, r.key], [SetField.Value, value]])}>
        {save}
      </button>
      {r.changed && (
        <button type="button" className={btnCls} disabled={s.busy} onClick={() => void s.send(actions[SetAction.Reset] ?? "", [[SetField.Key, r.key]])} aria-label={FrameText.ResetLabel(r.key)}>
          {FrameText.Reset}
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

/** A list key (cursor_models): its entries in order, each movable and removable, a field to add one, one Save. */
function ListEdit({ r }: { r: BuiltinRow }) {
  const actions = useContext(SetActionsContext);
  const s = useSubmit();
  const [items, setItems] = useState<string[]>(() => r.value.split(BUILTIN_LIST_SEP).filter(Boolean));
  const [draft, setDraft] = useState("");
  if (!actions[SetAction.Set]) return <code className="text-sm">{items.join(", ")}</code>;
  const move = (i: number, d: number) => {
    const next = [...items];
    [next[i], next[i + d]] = [next[i + d]!, next[i]!];
    setItems(next);
  };
  const add = () => {
    const v = draft.trim();
    if (v && !items.includes(v)) setItems([...items, v]);
    setDraft("");
  };
  return (
    <div className="space-y-2" aria-busy={s.busy}>
      <ol className="space-y-1 text-sm">
        {items.map((v, i) => (
          <li key={v} className="flex items-center gap-2">
            <code aria-label={T.Entry(r.key, i)}>{v}</code>
            <button type="button" className={btnCls} disabled={i === 0} onClick={() => move(i, -1)} aria-label={T.Up(v)}>
              ↑
            </button>
            <button type="button" className={btnCls} disabled={i === items.length - 1} onClick={() => move(i, 1)} aria-label={T.Down(v)}>
              ↓
            </button>
            <button type="button" className={btnCls} onClick={() => setItems(items.filter((_, j) => j !== i))} aria-label={T.Remove(v)}>
              ×
            </button>
          </li>
        ))}
      </ol>
      <span className="inline-flex items-center gap-2">
        <input value={draft} onChange={(e) => setDraft(e.target.value)} aria-label={T.NewEntry(r.key)} className={`${inputCls} w-48`} />
        <button type="button" className={btnCls} onClick={add}>
          {T.Add}
        </button>
      </span>
      <SaveReset r={r} s={s} save={T.SaveList} value={items.join(BUILTIN_LIST_SEP)} />
    </div>
  );
}

function Row({ r }: { r: BuiltinRow }) {
  const numeric = r.kind === BuiltinKind.Int || r.kind === BuiltinKind.Float;
  const whole = r.kind === BuiltinKind.Prices || r.kind === BuiltinKind.List; // edited as a whole, one Save
  const help = (
    <>
      {r.help} {numeric && T.Range(r.min, r.max)} {!whole && T.DefaultIs(r.default)}
    </>
  );
  const ctl =
    r.kind === BuiltinKind.Prices ? <PricesEdit r={r} /> : r.kind === BuiltinKind.List ? <ListEdit r={r} /> : <KeyEdit k={r.key} label={r.label} value={r.value} changed={r.changed} options={r.options} help />;
  return (
    <div id={`set-${r.key}`}>
      <FRow id={`k-${r.key}`} name={r.label} edit={!whole} help={help} helpId={`h-${r.key}`} ctl={ctl} />
    </div>
  );
}

/** Settings tab "Built-in" (HM-174): values that were hard-coded, by group, each with Reset to default. */
export function Builtin({ c }: SetProps) {
  const groups = c.Builtin?.groups ?? [];
  return (
    <div className="space-y-3">
      <p className={muted}>{T.Lede}</p>
      {c.Builtin?.flash && <p role="status">{c.Builtin.flash}</p>}
      {groups.map((g) => (
        <Section key={g.name} id={`bi-${g.name}`} title={T.Group[g.name] ?? g.name}>
          {g.rows.map((r) => (
            <Row key={r.key} r={r} />
          ))}
        </Section>
      ))}
      {c.Builtin?.pinned && c.Builtin.pinned.length > 0 && (
        <Section id="bi-pinned" title={T.PinnedTitle}>
          <p className={muted}>{T.PinnedNote}</p>
          <dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-sm">
            {c.Builtin.pinned.map((p) => (
              <Fragment key={p.name}>
                <dt>{p.name}</dt>
                <dd>
                  <code>{p.version}</code>
                </dd>
              </Fragment>
            ))}
          </dl>
        </Section>
      )}
    </div>
  );
}
