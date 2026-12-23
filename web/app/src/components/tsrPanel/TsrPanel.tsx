// HM-160: the goal page's floating Taskosaur panel. Markup and class lists are Orca's (TaskosaurSessionPanel.tsx,
// TaskosaurPanelGroupSection.tsx); Orca's translate calls are TsrPanelText, its Button and IconButton the UI kit's
// Button, its terminal-pane wrapper and event stoppers are dropped. Orca's quick-command buttons are not ported.
import { memo, useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { ChevronRight, Circle, CircleCheck, ListChecks, Plus, RefreshCw, X } from "lucide-react";

import { Button, Input } from "@/ui";
import { cn } from "@/lib/utils";
import { SubmitKind, submitForm } from "../../lib/submit.ts";
import { useWrites } from "../../lib/writes.tsx";
import { currentHref } from "../../router.ts";
import { Theme, getTheme } from "../../theme.ts";
import { taskKeyDisplayColor } from "./keyColor.ts";
import { TSR_KEY_PATTERN, TSR_MAX_KEYS, TsrAction, TsrApi, TsrError, TsrField, TsrState, type TsrGroup, type TsrList, type TsrRow } from "./types.ts";
import { useTsrList } from "./useTsrList.ts";

export const TsrPanelText = {
  Region: "Taskosaur tasks",
  Title: "Taskosaur",
  Live: "Live: updates as Taskosaur changes",
  NotLive: "Not live: read again every 30 seconds",
  Refresh: "Read again from Taskosaur",
  Fold: "Fold the Taskosaur panel",
  Unfold: "Unfold the Taskosaur panel",
  Collapse: "Collapse",
  Expand: "Expand",
  LooseHeading: "Tasks",
  RemoveKey: (key: string) => `Remove ${key} from this goal`,
  ConfirmRemove: (key: string) => `Remove ${key} from this goal?`,
  Missing: "not found in Taskosaur",
  InReview: "In review",
  AllInReview: "All in review",
  AddRow: "Add story or task",
  AddInput: "Task key",
  AddPlaceholder: "Task key, e.g. DVDG-407",
  Add: "Add",
  Cancel: "Cancel",
  InvalidKey: "Enter a task key like DVDG-407",
  NotConfigured: "Taskosaur is not set up on this factory",
  Unauthorized: "Taskosaur refused the factory's token",
  Unreachable: "Taskosaur does not answer",
  Retry: "Retry",
  Truncated: `Showing the first ${TSR_MAX_KEYS}`,
} as const;
const T = TsrPanelText;

/** The fold state, next to the sidebar's NavStore keys (layout/SidebarLists.tsx). */
export const TSR_PANEL_STORE = "factory-tsr-panel";
/** What the panel stores: folded or open. */
export const TsrFold = { Folded: "0", Open: "1" } as const;
const WEB_PREFIX = /^https?:\/\//;
const TSR_TASKS_PATH = "/tasks/";
const KEY_FIELD_RE = /\s+/g;

const isDarkTheme = () => getTheme() !== Theme.Light;
// the owner's stored choice wins over the page's default
const readFolded = (byDefault: boolean) => {
  try {
    const v = localStorage.getItem(TSR_PANEL_STORE);
    return v === null ? byDefault : v === TsrFold.Folded;
  } catch {
    return byDefault;
  }
};
const ESCAPE = "Escape";

/** Orca's CrewRowView IconButton, on the kit's Button: a 24 px ghost square with a name. */
function IconBtn({ label, onClick, children, expanded }: { label: string; onClick: () => void; children: ReactNode; expanded?: boolean }) {
  return (
    <Button
      variant="ghost"
      size="icon"
      className="size-6 shrink-0 text-muted-foreground [&_svg]:size-3.5"
      aria-label={label}
      title={label}
      aria-expanded={expanded}
      onClick={onClick}
    >
      {children}
    </Button>
  );
}

function TaskKey({ value, color, webUrl }: { value: string; color: string | null; webUrl: string }) {
  const display = taskKeyDisplayColor(color, isDarkTheme());
  const href = WEB_PREFIX.test(webUrl) ? webUrl + TSR_TASKS_PATH + encodeURIComponent(value) : undefined;
  const cls = cn("shrink-0 font-mono text-2xs select-all", display ? null : "text-muted-foreground");
  const style = display ? { color: display } : undefined;
  // select-all: one click selects exactly the key for copying
  return href ? (
    <a href={href} target="_blank" rel="noreferrer" className={cls} style={style}>
      {value}
    </a>
  ) : (
    <span className={cls} style={style}>
      {value}
    </span>
  );
}

function RowIcon({ row }: { row: TsrRow }) {
  if (row.state === TsrState.Done) {
    // In Review is only partly done: grey tick; Done (committed) is green
    return row.in_review ? (
      <CircleCheck role="img" aria-label={row.status || T.InReview} className="size-3.5 shrink-0 text-muted-foreground" />
    ) : (
      <CircleCheck role="img" aria-label={row.status} className="size-3.5 shrink-0 text-status-success" />
    );
  }
  if (row.state === TsrState.Active) return <Circle role="img" aria-label={row.status} className="size-3.5 shrink-0 fill-current text-status-warning" />;
  return <Circle role="img" aria-label={row.status} className="size-3.5 shrink-0 text-muted-foreground" />;
}

function TaskRow({ row, webUrl, onRemove }: { row: TsrRow; webUrl: string; onRemove?: (key: string) => void }) {
  return (
    <li className="flex min-w-0 items-center gap-2 px-3 py-1 text-xs">
      <RowIcon row={row} />
      <TaskKey value={row.key} color={row.color || null} webUrl={webUrl} />
      <span
        className={cn(
          "min-w-0 flex-1 truncate",
          row.state === TsrState.Done && "text-muted-foreground",
          row.state === TsrState.Done && !row.in_review && "line-through",
          row.state === TsrState.Active && "font-semibold text-foreground",
          row.state === TsrState.Todo && "text-muted-foreground",
        )}
        title={row.title}
      >
        {row.title}
      </span>
      {onRemove && (
        <IconBtn label={T.RemoveKey(row.key)} onClick={() => onRemove(row.key)}>
          <X />
        </IconBtn>
      )}
    </li>
  );
}

const startsExpanded = (g: TsrGroup, count: number) => count === 1 || g.rows.some((r) => r.state === TsrState.Active);
const groupId = (g: TsrGroup) => g.key;

const GroupSection = memo(function GroupSection({
  group,
  expanded,
  webUrl,
  onToggle,
  onRemove,
}: {
  group: TsrGroup;
  expanded: boolean;
  webUrl: string;
  onToggle: (id: string) => void;
  onRemove?: (key: string) => void;
}) {
  const done = group.rows.filter((r) => r.state === TsrState.Done).length;
  const inReview = group.rows.filter((r) => r.state === TsrState.Done && r.in_review).length;
  const total = group.rows.length;
  const story = group.key !== "";
  return (
    <section className="border-b border-border last:border-b-0">
      <div className="flex min-w-0 items-center gap-1.5 py-1.5 pr-1.5 pl-3 text-xs">
        <ListChecks aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
        {story ? (
          <>
            <TaskKey value={group.key} color={group.color || null} webUrl={webUrl} />
            <span
              className={cn("min-w-0 flex-1 truncate font-medium", group.missing && "text-muted-foreground")}
              title={group.missing ? T.Missing : group.title}
            >
              {group.missing ? T.Missing : group.title}
            </span>
          </>
        ) : (
          <span className="min-w-0 flex-1 truncate font-medium">{T.LooseHeading}</span>
        )}
        {!group.missing && (
          <span className="shrink-0 text-2xs text-muted-foreground tabular-nums">
            {done}/{total}
          </span>
        )}
        {!group.missing && (
          <IconBtn label={expanded ? T.Collapse : T.Expand} expanded={expanded} onClick={() => onToggle(groupId(group))}>
            <ChevronRight className={cn("transition-transform", expanded && "rotate-90")} />
          </IconBtn>
        )}
        {story && onRemove && (
          <IconBtn label={T.RemoveKey(group.key)} onClick={() => onRemove(group.key)}>
            <X />
          </IconBtn>
        )}
      </div>
      {!group.missing && (
        <>
          {/* The track uses the border color so a group with nothing done still shows its bar. */}
          <div className="mx-3 flex h-0.5 overflow-hidden rounded-full bg-border">
            <div
              className="h-full bg-status-success"
              style={{
                width: total ? `${((done - inReview) / total) * 100}%` : "0%",
              }}
            />
            <div className="h-full bg-muted-foreground" style={{ width: total ? `${(inReview / total) * 100}%` : "0%" }} />
          </div>
          {expanded ? (
            <ul className="py-1">
              {group.rows.map((row) => (
                <TaskRow key={row.key} row={row} webUrl={webUrl} onRemove={story ? undefined : onRemove} />
              ))}
            </ul>
          ) : (
            <div className="h-1" />
          )}
          {total > 0 && done === total && inReview > 0 && (
            <div className="flex flex-wrap items-center gap-1.5 px-3 pb-2">
              <span className="text-2xs text-muted-foreground">{T.AllInReview}</span>
            </div>
          )}
        </>
      )}
    </section>
  );
});

function AddRow({ onAdd, typing }: { onAdd: (key: string) => Promise<string>; typing: (on: boolean) => void }) {
  const [adding, setAdding] = useState(false);
  const [value, setValue] = useState("");
  const [error, setError] = useState("");
  const close = () => {
    setAdding(false);
    setValue("");
    setError("");
    typing(false);
  };
  const submit = async () => {
    const key = value.replace(KEY_FIELD_RE, "").toUpperCase();
    if (!TSR_KEY_PATTERN.test(key)) {
      setError(T.InvalidKey);
      return;
    }
    const refused = await onAdd(key);
    if (refused) setError(refused);
    else close();
  };
  if (!adding) {
    return (
      <button
        type="button"
        className="flex w-full items-center gap-2 px-3 py-2 text-left text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        onClick={() => setAdding(true)}
      >
        <Plus aria-hidden className="size-3.5" />
        {T.AddRow}
      </button>
    );
  }
  return (
    <div className="flex flex-col gap-1 px-3 py-2">
      <div className="flex items-center gap-1.5">
        <Input
          autoFocus
          className="h-6 min-w-0 flex-1 font-mono text-xs"
          aria-label={T.AddInput}
          aria-invalid={error ? true : undefined}
          placeholder={T.AddPlaceholder}
          value={value}
          onChange={(e) => {
            setValue(e.target.value);
            setError("");
            typing(e.target.value !== "");
          }}
          onBlur={() => typing(false)}
          onFocus={() => typing(value !== "")}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              void submit();
            } else if (e.key === "Escape") {
              e.preventDefault();
              close();
            }
          }}
        />
        <Button size="sm" className="h-6 px-2 text-xs" onClick={() => void submit()}>
          {T.Add}
        </Button>
        <IconBtn label={T.Cancel} onClick={close}>
          <X />
        </IconBtn>
      </div>
      {error ? <span className="text-2xs text-destructive">{error}</span> : null}
    </div>
  );
}

const ERROR_TEXT: Record<string, string> = {
  [TsrError.NotConfigured]: T.NotConfigured,
  [TsrError.Unauthorized]: T.Unauthorized,
  [TsrError.Unreachable]: T.Unreachable,
};

function ErrorRow({ error, onRetry }: { error: string; onRetry: () => void }) {
  if (error === TsrError.Unreachable) {
    return (
      <div className="flex items-center gap-2 border-b border-border px-3 py-2 text-2xs text-muted-foreground">
        <span className="min-w-0 flex-1">{T.Unreachable}</span>
        <Button size="sm" variant="outline" className="h-6 px-2 text-xs" onClick={onRetry}>
          {T.Retry}
        </Button>
      </div>
    );
  }
  return <div className="border-b border-border px-3 py-2 text-2xs text-muted-foreground">{ERROR_TEXT[error]}</div>;
}

/** The goal's Taskosaur stories and tasks, live. Floating: its header row sits in the page head and the list drops down
 *  over the page when opened (Esc or the fold button closes it); otherwise a block under the head. */
export function TsrPanel({
  goal,
  signed,
  linked,
  floating,
  foldedByDefault = false,
}: {
  goal: string;
  signed: boolean;
  linked: number;
  floating: boolean;
  foldedByDefault?: boolean;
}) {
  const w = useWrites();
  const typingRef = useRef(false);
  const { list, failed, reload } = useTsrList(goal, () => typingRef.current);
  const [folded, setFolded] = useState(() => readFolded(foldedByDefault));
  const foldRef = useRef<HTMLElement | null>(null);
  const [toggled, setToggled] = useState<Record<string, boolean>>({});
  const groups = list?.groups ?? [];
  const count = groups.length;

  const onToggle = useCallback(
    (id: string) =>
      setToggled((prev) => {
        const g = groups.find((x) => groupId(x) === id);
        return {
          ...prev,
          [id]: !(prev[id] ?? (g ? startsExpanded(g, count) : false)),
        };
      }),
    [groups, count],
  );

  const post = async (key: string, action: string): Promise<string> => {
    const r = await submitForm(
      TsrApi.Act,
      [
        [TsrField.Goal, goal],
        [TsrField.Key, key],
        [TsrField.Action, action],
        [TsrField.Back, currentHref()],
      ],
      w.csrf,
      w.fetchImpl,
    );
    if (r.kind !== SubmitKind.Saved) return r.kind === SubmitKind.Refused ? r.error || String(r.status) : "";
    if (r.flashBad) return r.flash;
    typingRef.current = false;
    reload();
    w.saved(r.location, r.flash, r.flashBad);
    return "";
  };
  const remove = (key: string) => {
    if (window.confirm(T.ConfirmRemove(key))) void post(key, TsrAction.Unlink);
  };

  const any = list ? count > 0 : linked > 0;
  if (!any && !signed) return null;
  const isFolded = folded || !any;
  const fold = (now: boolean) => {
    setFolded(now);
    try {
      localStorage.setItem(TSR_PANEL_STORE, now ? TsrFold.Folded : TsrFold.Open);
    } catch {
      /* private mode: the fold lasts for the page */
    }
  };
  const done = groups.reduce((n, g) => n + g.rows.filter((r) => r.state === TsrState.Done).length, 0);
  const total = groups.reduce((n, g) => n + g.rows.length, 0);
  const error = failed ? TsrError.Unreachable : (list?.error ?? TsrError.None);
  const webUrl = list?.web_url ?? "";
  const live = !!list?.live;

  return (
    <aside
      aria-label={T.Region}
      onKeyDown={(e) => {
        // the add field handles its own Escape
        if (e.key !== ESCAPE || !floating || isFolded || e.target instanceof HTMLInputElement) return;
        fold(true);
        (foldRef.current?.querySelector("[aria-expanded]") as HTMLElement | null)?.focus();
      }}
      className={cn(
        "flex flex-col overflow-hidden rounded-[12px] border border-border bg-card text-card-foreground",
        floating ? "pointer-events-auto absolute top-0 right-2.5 max-h-[50vh] w-75 max-w-[calc(100%-var(--spacing)*5)] shadow-floating" : "w-full",
      )}
    >
      <div className={cn("flex min-w-0 shrink-0 items-center gap-1.5 py-1.5 pr-1.5 pl-3 text-xs", !isFolded && "border-b border-border")}>
        <span className="min-w-0 flex-1 truncate font-medium">{T.Title}</span>
        {total > 0 && (
          <span className="shrink-0 text-2xs text-muted-foreground tabular-nums">
            {done}/{total}
          </span>
        )}
        <span
          role="img"
          aria-label={live ? T.Live : T.NotLive}
          title={live ? T.Live : T.NotLive}
          className={cn("size-2 shrink-0 rounded-full", live ? "bg-status-success" : "bg-muted-foreground")}
        />
        <IconBtn label={T.Refresh} onClick={() => reload(true)}>
          <RefreshCw />
        </IconBtn>
        {any && (
          <span ref={foldRef} className="contents">
            <IconBtn label={isFolded ? T.Unfold : T.Fold} expanded={!isFolded} onClick={() => fold(!isFolded)}>
              <ChevronRight className={cn("transition-transform", !isFolded && "rotate-90")} />
            </IconBtn>
          </span>
        )}
      </div>
      {!isFolded && (
        <div className="scrollbar-sleek min-h-0 overflow-y-auto">
          {error ? (
            <div className="flex flex-wrap gap-1.5 px-3 py-2">
              {groups.map((g) => (
                <TaskKey key={g.key || g.rows.map((r) => r.key).join()} value={g.key || g.rows.map((r) => r.key).join(" ")} color={null} webUrl={webUrl} />
              ))}
            </div>
          ) : (
            groups.map((g) => (
              <GroupSection
                key={g.key}
                group={g}
                expanded={toggled[groupId(g)] ?? startsExpanded(g, count)}
                webUrl={webUrl}
                onToggle={onToggle}
                onRemove={signed ? remove : undefined}
              />
            ))
          )}
        </div>
      )}
      {(error || list?.truncated || signed) && !(floating && folded && any) && (
        <div className={any && !isFolded ? "shrink-0 border-t border-border" : "shrink-0"}>
          {error && !isFolded && <ErrorRow error={error} onRetry={() => reload(true)} />}
          {list?.truncated && !isFolded && <div className="border-b border-border px-3 py-2 text-2xs text-muted-foreground">{T.Truncated}</div>}
          {signed && <AddRow onAdd={(k) => post(k, TsrAction.Link)} typing={(on) => (typingRef.current = on)} />}
        </div>
      )}
    </aside>
  );
}

/** Below this content width the panel is a block under the goal's head, not floating. */
export const TSR_FLOAT_MIN_PX = 900;

/** A callback ref and whether that element is at least TSR_FLOAT_MIN_PX wide (false until measured, and in jsdom). */
export function useFloatWide(): [(el: HTMLElement | null) => void, boolean] {
  const [el, setEl] = useState<HTMLElement | null>(null);
  const [wide, setWide] = useState(false);
  useEffect(() => {
    if (!el || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(([e]) => setWide((e?.contentRect.width ?? 0) >= TSR_FLOAT_MIN_PX));
    ro.observe(el);
    return () => ro.disconnect();
  }, [el]);
  return [setEl, wide];
}

export type { TsrList };
