import { useContext, useMemo } from "react";

import { FRow, KeyEdit, muted, Section, SetActionsContext, type SetProps } from "./parts.tsx";
import { FilesText as T } from "./text.ts";
import { FILE_NOT_SET, FileKind, SetAction, type FileRow } from "./types.ts";

/** One Files row: what it is, where it lives, and its control (a link when it is changed on another row). */
function Row({ r }: { r: FileRow }) {
  const id = `file-${r.key}`;
  const help = (
    <>
      {r.help} {T.Where(r.where)} {r.env_note}
    </>
  );
  const ctl =
    r.kind === FileKind.Link ? (
      <>
        {r.value && <code className="text-sm">{r.value}</code>}
        <a href={r.link}>{T.ChangeThere}</a>
      </>
    ) : (
      <KeyEdit k={r.key} label={r.label} value={r.value} shown={r.shown} secret={r.kind === FileKind.Secret} isSet={r.shown !== FILE_NOT_SET} changed={r.changed} options={r.options} help />
    );
  return (
    <div id={id}>
      <FRow id={`k-${r.key}`} name={r.label} edit={r.kind !== FileKind.Link} help={help} helpId={`h-${r.key}`} ctl={ctl} />
    </div>
  );
}

/** Settings tab "Files" (HM-173): every owner setting kept outside hm_config, saved to its own file. */
export function Files({ c }: SetProps) {
  const actions = useContext(SetActionsContext);
  // the rows' controls post to the files routes instead of /settings/set
  const fileActions = useMemo(() => (actions[SetAction.Set] ? { ...actions, [SetAction.Set]: actions[SetAction.FileSet] ?? "", [SetAction.Reset]: actions[SetAction.FileReset] ?? "" } : actions), [actions]);
  const rows = c.Files?.rows ?? [];
  return (
    <Section id="files-title" title={T.Title}>
      <p className={muted}>{T.Lede}</p>
      {c.Files?.flash && <p role="status">{c.Files.flash}</p>}
      <SetActionsContext.Provider value={fileActions}>
        {rows.length ? rows.map((r) => <Row key={r.key} r={r} />) : <p className={muted}>{T.Empty}</p>}
      </SetActionsContext.Provider>
    </Section>
  );
}
