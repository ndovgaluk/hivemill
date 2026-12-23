import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Envelope } from "../../api.ts";
import { AppShell } from "../../layout/AppShell.tsx";
import { ActPath } from "../../lib/acts.tsx";
import { HTTP, PostField } from "../../lib/submit.ts";
import { WriteText } from "../../lib/writes.tsx";
import { HomeText } from "../../screens/overview/text.ts";
import type { HomePage, InboxRow } from "../../screens/overview/types.ts";
import { Fixture } from "../screens/fixtures.ts";
import { FIXTURE_CSRF, rig, sent, tokenOf } from "./rig.ts";

const HOME = "/";
const RUN = "run-7";
const HEAD = "0123456789abcdef";
const HOLD_ASK = 2;
const ROUND = 3;
const APPROVE_TITLE = "Approve merge?";
const APPROVE_TEXT = "T3: this merges a change the owner must approve.";
const STALE_TEXT = "The hold changed since this page was drawn.";

function homeWith(edit: (r: InboxRow) => void): Envelope {
  const env = Fixture.home();
  const h = env.page.HomePg as HomePage;
  h.Signed = true;
  env.csrf = FIXTURE_CSRF;
  edit(h.Inbox!.find((r) => r.kind === "question")!);
  return env;
}

const heldT3 = (r: InboxRow) => Object.assign(r, { Held: true, Approve: true, T3: true, Open: false, Run: RUN, Head: HEAD, HoldAsk: HOLD_ASK, Round: ROUND });

async function open(env: Envelope, answers: unknown[], href = HOME) {
  history.replaceState(null, "", href);
  const r = rig(env, answers);
  render(<AppShell fetchImpl={r.fetchImpl} />);
  return r;
}

describe("console writes: answers and decisions", () => {
  it("an offered answer posts id and answer to /act/answer with the token", async () => {
    const r = await open(homeWith((q) => Object.assign(q, { Open: true, Options: [{ Label: "yes", Answer: "yes" }] })), [{ ok: true, location: HOME, flash: "Answer recorded 0." }]);
    fireEvent.click(await screen.findByRole("button", { name: HomeText.AnswerOption("yes") }));
    await screen.findByText("Answer recorded 0.");
    expect(r.posts[0]!.url).toBe(ActPath.Answer);
    expect(sent(r).get(PostField.Id)).toBe("1");
    expect(sent(r).get(PostField.Answer)).toBe("yes");
    expect(tokenOf(r)).toBe(FIXTURE_CSRF);
  });

  it("approving a T3 hold names the hold shown, asks to confirm, then posts confirm=yes", async () => {
    const fields = { task: RUN, hold_ask: String(HOLD_ASK), head: HEAD, round: String(ROUND), confirm: PostField.Yes, back: HOME };
    const r = await open(homeWith(heldT3), [
      { ok: false, confirm: { title: APPROVE_TITLE, text: APPROVE_TEXT, fields, danger: true, action: ActPath.Approve } },
      { ok: true, location: HOME, flash: "Approved 2." },
    ]);
    fireEvent.click(await screen.findByRole("button", { name: HomeText.ApproveT3 }));
    expect(r.posts[0]!.url).toBe(ActPath.Approve);
    expect(sent(r).get(PostField.Task)).toBe(RUN);
    expect(sent(r).get(PostField.Head)).toBe(HEAD);
    expect(sent(r).get(PostField.HoldAsk)).toBe(String(HOLD_ASK));
    expect(sent(r).get(PostField.Round)).toBe(String(ROUND));
    expect(sent(r).get(PostField.Confirm)).toBeNull();
    const dialog = await screen.findByRole("dialog", { name: APPROVE_TITLE });
    expect(within(dialog).getByText(APPROVE_TEXT)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Approve merge" }));
    await screen.findByText("Approved 2.");
    expect(sent(r, 1).get(PostField.Confirm)).toBe(PostField.Yes);
    expect(sent(r, 1).get(PostField.Head)).toBe(HEAD);
    expect(tokenOf(r, 1)).toBe(FIXTURE_CSRF);
  });

  it("keep holding posts the run to /act/hold", async () => {
    const r = await open(homeWith(heldT3), [{ ok: true, location: HOME, flash: "Still held 3." }]);
    fireEvent.click(await screen.findByRole("button", { name: HomeText.KeepHolding }));
    await screen.findByText("Still held 3.");
    expect(r.posts[0]!.url).toBe(ActPath.Hold);
    expect(sent(r).get(PostField.Task)).toBe(RUN);
    expect(sent(r).get(PostField.Head)).toBeNull();
  });

  it("a stale hold (409) says so, offers only Back, and reads the page again", async () => {
    const env = homeWith(heldT3);
    const r = await open(env, [{ ok: false, status: HTTP.Conflict, error: STALE_TEXT, page: env, confirm: { title: APPROVE_TITLE, text: STALE_TEXT, fields: {}, danger: false, action: ActPath.Approve, stale: true } }]);
    fireEvent.click(await screen.findByRole("button", { name: HomeText.ApproveT3 }));
    const dialog = await screen.findByRole("dialog", { name: APPROVE_TITLE });
    expect(within(dialog).getAllByText(STALE_TEXT).length).toBeGreaterThan(0);
    expect(within(dialog).queryByRole("button", { name: "Approve merge" })).toBeNull();
    const before = r.gets.length;
    fireEvent.click(within(dialog).getByRole("button", { name: WriteText.Back }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await screen.findByRole("button", { name: HomeText.ApproveT3 });
    expect(r.gets.length).toBe(before + 1);
  });
});
