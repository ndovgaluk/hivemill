import type { Envelope } from "../api.ts";
import { JSON_TYPE } from "../constants.ts";

/** Fields of upstream's console forms the app sets itself (docs/fork-console-api.md "Writes"). */
export const PostField = { Csrf: "csrf", Confirm: "confirm", Yes: "yes", Back: "back", Id: "id", Answer: "answer", Task: "task", HoldAsk: "hold_ask", Head: "head", Round: "round", Words: "words", Reason: "reason" } as const;

export const FORM_TYPE = "application/x-www-form-urlencoded";
export const POST = "POST";

/** The four answers of a console post that asked for JSON. */
export const SubmitKind = { Saved: "saved", Confirm: "confirm", Invalid: "invalid", Refused: "refused" } as const;

export const HTTP = { Unauthorized: 401, Conflict: 409 } as const;

export interface ConfirmChange {
  Key: string;
  Name: string;
  Old: string;
  New: string;
  Effect: string;
}

/** A confirm step: what the page would show, and the fields to post again (the token is added on send). */
export interface ConfirmStep {
  title: string;
  text: string;
  fields: Record<string, string>;
  danger: boolean;
  action: string;
  changes?: ConfirmChange[];
  release?: string;
  words?: string;
  stale?: boolean;
  error?: string;
}

export type SubmitResult =
  | { kind: typeof SubmitKind.Saved; location: string; flash: string; flashBad: boolean }
  | { kind: typeof SubmitKind.Confirm; confirm: ConfirmStep }
  | { kind: typeof SubmitKind.Invalid; status: number; error: string; page: Envelope; confirm?: ConfirmStep }
  | { kind: typeof SubmitKind.Refused; status: number; error: string };

interface Answer {
  ok?: boolean;
  location?: string;
  flash?: string;
  flash_bad?: boolean;
  status?: number;
  error?: string;
  page?: Envelope;
  confirm?: ConfirmStep;
}

/** Posts a console form urlencoded, with the page's token, and reads the JSON answer. A value is sent once and not kept. */
export async function submitForm(action: string, fields: [string, string][], csrf: string, fetchImpl: typeof fetch = fetch): Promise<SubmitResult> {
  const body = new URLSearchParams(fields.filter(([k]) => k !== PostField.Csrf));
  body.set(PostField.Csrf, csrf);
  let res: Response;
  try {
    res = await fetchImpl(action, { method: POST, headers: { Accept: JSON_TYPE, "Content-Type": FORM_TYPE }, body, credentials: "same-origin" });
  } catch (e) {
    return { kind: SubmitKind.Refused, status: 0, error: String(e) };
  }
  let a: Answer;
  try {
    a = (await res.json()) as Answer;
  } catch {
    return { kind: SubmitKind.Refused, status: res.status, error: `${res.status} ${res.statusText}` };
  }
  if (a.ok) return { kind: SubmitKind.Saved, location: a.location ?? "", flash: a.flash ?? "", flashBad: !!a.flash_bad };
  if (a.page) return { kind: SubmitKind.Invalid, status: a.status ?? res.status, error: a.error ?? "", page: a.page, confirm: a.confirm };
  if (a.confirm) return { kind: SubmitKind.Confirm, confirm: a.confirm };
  return { kind: SubmitKind.Refused, status: a.status ?? res.status, error: a.error ?? "" };
}
