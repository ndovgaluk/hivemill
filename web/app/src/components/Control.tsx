import type { Envelope } from "../api.ts";
import { useHref } from "../router.ts";
import { PostField } from "../lib/submit.ts";
import { WriteForm } from "../lib/writes.tsx";
import { Button } from "@/ui";
import { IdChip, StateBadge } from "./pieces.tsx";
import { Tone } from "./text.ts";

/** derived.control (go/internal/hm/fork_control_post.go): the halt, the goals' holds, how many runs are active. */
export interface HaltView {
  on: boolean;
  reason: string;
  since: string;
  by: string;
  closing: number;
}

export interface HoldView {
  hold: string;
  reason: string;
  since: string;
}

export interface ControlDerived {
  halt: HaltView | null;
  holds: Record<string, HoldView>;
  running: number;
}

export const CONTROL_DERIVED = "control";

/** The three routes and their fields (docs/fork-stop-and-pause.md "In the console"). */
export const ControlRoute = { Halt: "/act/fork/halt", Start: "/act/fork/start", Goal: "/act/fork/goal" } as const;
export const ControlField = { Goal: "goal", Action: "action", Reason: "reason" } as const;
export const GoalAction = { Pause: "pause", Resume: "resume", Stop: "stop", Restart: "restart" } as const;
/** The CLI words shown signed out (go/cmd/hivemill/fork_halt_cmd.go, fork_goal_cmd.go). */
export const CliWord = { Start: "start", Goal: "goal" } as const;
export const Hold = { Paused: "paused", Stopped: "stopped" } as const;

/** Goal states that take no control (go/internal/hm/fork_nav.go). */
const CLOSED = new Set(["done", "cancelled"]);

export const ControlText = {
  Halted: "Factory halted",
  HaltedLine: (h: HaltView) => `Since ${h.since} by ${h.by}: ${h.reason}.`,
  Closing: (n: number) => (n ? ` ${n} session(s) still closing.` : ""),
  StartAgain: "Start again",
  UrgentStop: "Urgent stop",
  BannerLabel: "Factory halt",
  Controls: "Goal controls",
  Pause: "Pause",
  Resume: "Resume",
  Stop: "Stop",
  Restart: "Restart from scratch",
  PausedLine: (h: HoldView) => `Paused since ${h.since}: ${h.reason}.`,
  SignedOut: "Sign in to use the buttons, or run on the factory's machine:",
  Cmd: (...w: string[]) => ["hivemill", ...w].join(" "),
} as const;

const EMPTY: ControlDerived = { halt: null, holds: {}, running: 0 };

export function controlOf(env: Envelope): ControlDerived {
  return (env.derived[CONTROL_DERIVED] as ControlDerived | undefined) ?? EMPTY;
}

/** A goal's hold as a badge: paused or stopped; nothing when the goal has none. */
export function HoldBadge({ hold }: { hold?: HoldView }) {
  if (!hold) return null;
  return <StateBadge tone={hold.hold === Hold.Paused ? Tone.Warn : Tone.Bad}>{hold.hold}</StateBadge>;
}

function Commands({ cmds }: { cmds: string[] }) {
  return (
    <p className="flex flex-wrap items-center gap-2 text-sm">
      <span className="text-muted-foreground">{ControlText.SignedOut}</span>
      {cmds.map((c) => (
        <IdChip key={c} id={c} />
      ))}
    </p>
  );
}

/** One control: a form with only its button; the server answers the confirm step (with the reason) first where it needs one. */
function ControlButton({ action, hidden, label, danger }: { action: string; hidden: [string, string][]; label: string; danger?: boolean }) {
  const back = useHref();
  return (
    <WriteForm action={action} hidden={[...hidden, [PostField.Back, back]]} className="inline-block">
      <Button type="submit" size="sm" className={danger ? "bg-destructive text-white hover:bg-destructive/90" : undefined}>
        {label}
      </Button>
    </WriteForm>
  );
}

/** The banner above every screen while the factory is halted; Start again when signed in, the command when not. */
export function HaltBanner({ env }: { env: Envelope }) {
  const h = controlOf(env).halt;
  if (!h) return null;
  return (
    <section role="alert" aria-label={ControlText.BannerLabel} className="rounded-md border border-destructive bg-destructive/10 p-3 space-y-2">
      <p>
        <b>{ControlText.Halted}.</b> {ControlText.HaltedLine(h)}
        {ControlText.Closing(h.closing)}
      </p>
      {env.signed ? <ControlButton action={ControlRoute.Start} hidden={[]} label={ControlText.StartAgain} /> : <Commands cmds={[ControlText.Cmd(CliWord.Start)]} />}
    </section>
  );
}

/** The top bar's urgent stop: signed in and not halted only. */
export function HaltButton({ env }: { env: Envelope }) {
  if (!env.signed || controlOf(env).halt) return null;
  return <ControlButton action={ControlRoute.Halt} hidden={[]} label={ControlText.UrgentStop} danger />;
}

/** Pause, Resume, Stop and Restart on a goal's screen: an open goal only; signed out, the commands. */
export function GoalControls({ env, goal, status }: { env: Envelope; goal: string; status: string }) {
  const hold = controlOf(env).holds[goal];
  if (CLOSED.has(status) || hold?.hold === Hold.Stopped) return null;
  const paused = hold?.hold === Hold.Paused;
  // a restart discards the goal's open work, so it is offered only once the goal is paused (refused if anything merged)
  const acts = paused ? [GoalAction.Resume, GoalAction.Stop, GoalAction.Restart] : [GoalAction.Pause, GoalAction.Stop];
  const label = {
    [GoalAction.Pause]: ControlText.Pause,
    [GoalAction.Resume]: ControlText.Resume,
    [GoalAction.Stop]: ControlText.Stop,
    [GoalAction.Restart]: ControlText.Restart,
  };
  return (
    <section aria-label={ControlText.Controls} className="space-y-1">
      {paused && hold && <p className="text-sm">{ControlText.PausedLine(hold)}</p>}
      {env.signed ? (
        <div className="flex gap-2">
          {acts.map((a) => (
            <ControlButton
              key={a}
              action={ControlRoute.Goal}
              hidden={[
                [ControlField.Goal, goal],
                [ControlField.Action, a],
              ]}
              label={label[a]}
              danger={a === GoalAction.Stop || a === GoalAction.Restart}
            />
          ))}
        </div>
      ) : (
        <Commands cmds={acts.map((a) => ControlText.Cmd(CliWord.Goal, a, goal))} />
      )}
    </section>
  );
}
