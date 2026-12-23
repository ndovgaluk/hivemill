import type { Envelope } from "../api.ts";
import { StateBadge } from "./pieces.tsx";
import { Tone } from "./text.ts";

/** derived.gate of the Task page (fork_project_gate.go): the code-review state and the hand-merge mark. */
export const GATE_DERIVED = "gate";
export const ReviewState = { Required: "required", NotRequired: "not_required", Unknown: "unknown" } as const;
type ReviewStateName = (typeof ReviewState)[keyof typeof ReviewState];

export interface GateDerived {
  review: ReviewStateName;
  hand_merge: { verified: boolean; why: string } | null;
}

export const GateText = {
  HandMerge: "Merged by hand",
  HandMergeOk: (why: string) => `Merged by hand on GitHub: ${why}.`,
  HandMergeBad: (why: string) => `Merged by hand on GitHub, not verified: ${why}.`,
  Review: { [ReviewState.Required]: "Code review: required", [ReviewState.NotRequired]: "Code review: not required" } as Partial<Record<ReviewStateName, string>>,
} as const;

export function gateOf(env: Envelope): GateDerived | undefined {
  return env.derived[GATE_DERIVED] as GateDerived | undefined;
}

/** The amber "Merged by hand" chip (with the reason when not verified) and the code-review line; nothing without derived.gate. */
export function GateMarks({ gate }: { gate?: GateDerived }) {
  if (!gate) return null;
  const hm = gate.hand_merge;
  const review = GateText.Review[gate.review];
  if (!hm && !review) return null;
  return (
    <p className="flex flex-wrap items-center gap-2 text-sm">
      {hm && (
        <span title={hm.verified ? GateText.HandMergeOk(hm.why) : undefined}>
          <StateBadge tone={Tone.Warn}>{GateText.HandMerge}</StateBadge>
        </span>
      )}
      {hm && !hm.verified && (
        <span role="status" className="text-amber-700 dark:text-amber-400">
          {GateText.HandMergeBad(hm.why)}
        </span>
      )}
      {review && <span className="text-muted-foreground">{review}</span>}
    </p>
  );
}
