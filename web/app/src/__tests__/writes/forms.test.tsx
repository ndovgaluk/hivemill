import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { JSON_TYPE, LOGIN_PATH } from "../../constants.ts";
import { AppShell } from "../../layout/AppShell.tsx";
import { FORM_TYPE, HTTP } from "../../lib/submit.ts";
import { WriteText } from "../../lib/writes.tsx";
import { FrameText } from "../../screens/settings/text.ts";
import type { Envelope } from "../../api.ts";
import { Fixture } from "../screens/fixtures.ts";
import { FIXTURE_CSRF, SAVED_FLASH, rig, sent, tokenOf } from "./rig.ts";

const LIMITS = "/settings/limits";
const SET = "/settings/set";
const RESET = "/settings/reset";
const KEY = "max_concurrent";
const CAP = "Capacity";
const SESSIONS = "Sessions at one time";
const BAD = "9";
const ROW_ERR = "only tightens";
const INVALID = "Nothing was saved: fix the values the page marks.";

type Row = { Key: string; Name: string; Value: string; Err: string };
const capRows = (env: Envelope) => (env.page.Console as { Groups: { Name: string; Rows: Row[] }[] }).Groups.find((g) => g.Name === CAP)!.Rows;

async function openLimits(answers: unknown[], env = Fixture.settingsLimits()) {
  history.replaceState(null, "", LIMITS);
  const r = rig(env, answers);
  render(<AppShell fetchImpl={r.fetchImpl} />);
  const input = (await screen.findByLabelText(SESSIONS)) as HTMLInputElement;
  return { r, input, save: () => fireEvent.click(screen.getByRole("button", { name: FrameText.SaveOne(KEY) })) };
}

describe("console writes: settings forms", () => {
  it("a save posts the form urlencoded, with the page's token and a JSON Accept", async () => {
    const { r, input, save } = await openLimits([{ ok: true, location: LIMITS, flash: SAVED_FLASH + " 0" }]);
    fireEvent.change(input, { target: { value: "3" } });
    save();
    await screen.findByText(SAVED_FLASH + " 0");
    const p = r.posts[0]!;
    expect(p.url).toBe(SET);
    expect(p.headers.Accept).toBe(JSON_TYPE);
    expect(p.headers["Content-Type"]).toBe(FORM_TYPE);
    expect(tokenOf(r)).toBe(FIXTURE_CSRF);
    expect([sent(r).get("key"), sent(r).get("value")]).toEqual([KEY, "3"]);
  });

  it("success shows the flash and reads the page again", async () => {
    const { r, input, save } = await openLimits([{ ok: true, location: LIMITS, flash: SAVED_FLASH + " 1" }]);
    expect(r.gets.length).toBe(1);
    fireEvent.change(input, { target: { value: "4" } });
    save();
    expect(await screen.findByText(SAVED_FLASH + " 1")).toBeTruthy();
    expect(r.gets.length).toBe(2);
  });

  it("422 shows the page sent back: the row's error, the entered value kept, nothing reported as saved", async () => {
    const back = Fixture.settingsLimits();
    const row = capRows(back).find((x) => x.Name === SESSIONS)!;
    row.Value = BAD;
    row.Err = ROW_ERR;
    const { input, save } = await openLimits([{ ok: false, status: 422, error: INVALID, page: back }]);
    fireEvent.change(input, { target: { value: BAD } });
    save();
    expect(await screen.findByText(ROW_ERR)).toBeTruthy();
    expect(screen.getByText(INVALID).getAttribute("role")).toBe("alert");
    expect((screen.getByLabelText(SESSIONS) as HTMLInputElement).value).toBe(BAD);
    expect(screen.queryByText(SAVED_FLASH + " 2")).toBeNull();
  });

  it("Reset to default posts only the key to /settings/reset, with no confirm step", async () => {
    const env = Fixture.settingsLimits();
    const groups = (env.page.Console as { Groups: { Rows: (Row & { Changed: boolean })[] }[] }).Groups;
    groups.flatMap((g) => g.Rows).find((x) => x.Key === "task_budget_usd")!.Changed = true; // a stored value
    const { r } = await openLimits([{ ok: true, location: LIMITS, flash: SAVED_FLASH + " 3" }], env);
    fireEvent.click(screen.getAllByRole("button", { name: FrameText.ResetLabel("task_budget_usd") })[0]!);
    await screen.findByText(SAVED_FLASH + " 3");
    expect(r.posts.length).toBe(1);
    expect(r.posts[0]!.url).toBe(RESET);
    expect(sent(r).get("key")).toBe("task_budget_usd");
    expect(sent(r).get("value")).toBeNull();
    expect(tokenOf(r)).toBe(FIXTURE_CSRF);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("401 shows the sign-in hint", async () => {
    const { input, save } = await openLimits([{ ok: false, status: HTTP.Unauthorized, error: "sign in" }]);
    fireEvent.change(input, { target: { value: "5" } });
    save();
    const alert = (await screen.findByText(WriteText.SignIn)).closest("[role=alert]") as HTMLElement;
    expect(within(alert).getByRole("link", { name: WriteText.SignInAgain }).getAttribute("href")).toMatch(new RegExp(`^${LOGIN_PATH}\\?`));
  });
});
