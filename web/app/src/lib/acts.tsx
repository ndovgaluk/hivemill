import { Button } from "@/ui";
import { ButtonVariant } from "@/ui/constants";
import { PostField } from "./submit.ts";
import { WriteForm } from "./writes.tsx";

/** Upstream's action posts (obs_home.go act): answer a question, approve a held run, keep it held. */
export const ActPath = { Answer: "/act/answer", Approve: "/act/approve", Hold: "/act/hold" } as const;

/** The hold a page showed (home.html "holdbind"): an approval names it, and the server compares it with the hold that stands. */
export interface HoldBind {
  HoldAsk: number;
  Head: string;
  Round: number;
}

export function holdFields(b: HoldBind): [string, string][] {
  return b.Head ? [[PostField.HoldAsk, String(b.HoldAsk)], [PostField.Head, b.Head], [PostField.Round, String(b.Round)]] : [];
}

/** Approve merge (when the hold allows it) and Keep holding, as upstream's two inline forms. */
export function HoldActs({ run, back, bind, canApprove, approveLabel, keepLabel }: { run: string; back: string; bind: HoldBind; canApprove: boolean; approveLabel: string; keepLabel: string }) {
  const base: [string, string][] = [
    [PostField.Back, back],
    [PostField.Task, run],
  ];
  return (
    <>
      {canApprove && (
        <WriteForm action={ActPath.Approve} hidden={[...base, ...holdFields(bind)]} className="inline">
          <Button size="sm" type="submit">
            {approveLabel}
          </Button>
        </WriteForm>
      )}
      <WriteForm action={ActPath.Hold} hidden={base} className="inline">
        <Button size="sm" type="submit" variant={ButtonVariant.Outline}>
          {keepLabel}
        </Button>
      </WriteForm>
    </>
  );
}

/** One of the question's offered answers, posted as upstream's inline form. */
export function OptionAnswer({ ask, back, answer, label }: { ask: number; back: string; answer: string; label: string }) {
  return (
    <WriteForm
      action={ActPath.Answer}
      hidden={[
        [PostField.Back, back],
        [PostField.Id, String(ask)],
        [PostField.Answer, answer],
      ]}
      className="inline"
    >
      <Button size="sm" type="submit" variant={ButtonVariant.Outline}>
        {label}
      </Button>
    </WriteForm>
  );
}

/** A free-text answer; a held question's answer carries the hold it was shown. The text is reset after a save. */
export function TextAnswer({ ask, back, bind, idPrefix, label, send }: { ask: number; back: string; bind?: HoldBind; idPrefix: string; label: string; send: string }) {
  const id = `${idPrefix}-${ask}`;
  return (
    <WriteForm action={ActPath.Answer} hidden={[[PostField.Back, back], [PostField.Id, String(ask)], ...(bind ? holdFields(bind) : [])]} className="flex flex-col gap-1 text-sm" resetOnSave>
      <label htmlFor={id}>{label}</label>
      <textarea id={id} name={PostField.Answer} rows={3} required className="rounded border bg-background p-2" />
      <div>
        <Button size="sm" type="submit">
          {send}
        </Button>
      </div>
    </WriteForm>
  );
}
