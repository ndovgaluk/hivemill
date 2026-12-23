import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { FrameText } from "../../../screens/settings/text.ts";
import { FILE_NOT_SET, SetField, SetTab } from "../../../screens/settings/types.ts";
import { PostField } from "../../../lib/submit.ts";
import { Fixture } from "../fixtures.ts";
import { renderSettings, rowOf } from "./helpers.tsx";

const URL_KEY = "tsr-url";
const URL_LABEL = "Taskosaur API address";
const TOKEN_LABEL = "Taskosaur API token";

describe("Settings: Files (HM-173)", () => {
  it("the tab is listed and every file setting has a row with its control and Reset to default", () => {
    const env = Fixture.settingsFiles();
    renderSettings(env);
    expect(screen.getByRole("link", { name: "Files" }).getAttribute("href")).toMatch(new RegExp(`/settings/${SetTab.Files}`));
    const rows = (env.page.Console as { Files: { rows: { key: string; kind: string }[] } }).Files.rows;
    for (const r of rows) expect(document.getElementById(`file-${r.key}`), r.key).toBeTruthy();
    expect(within(rowOf(URL_LABEL)).getByRole("button", { name: FrameText.SaveOne(URL_KEY) })).toBeTruthy();
    // the fixture home keeps no tsr-url file: nothing to reset
    expect(within(rowOf(URL_LABEL)).queryByRole("button", { name: FrameText.ResetLabel(URL_KEY) })).toBeNull();
    const stored = rowOf("judge_ci_gate");
    expect(within(stored).getByRole("combobox", { name: "judge_ci_gate" })).toBeTruthy();
  });

  it("a secret row is an empty password field that says set or not set, never the value", () => {
    renderSettings(Fixture.settingsFiles());
    const pw = within(rowOf(TOKEN_LABEL)).getByLabelText(TOKEN_LABEL) as HTMLInputElement;
    expect(pw.type).toBe("password");
    expect(pw.value).toBe("");
    expect(pw.placeholder).toBe(FrameText.SecretUnset);
    expect(FILE_NOT_SET).toBe("not set");
  });

  it("saving a row posts key, value and csrf to the files route", async () => {
    const posts: [string, string][] = [];
    const fetchImpl = (async (url: string, init: RequestInit) => {
      posts.push([url, String(init.body)]);
      return new Response(JSON.stringify({ ok: true, location: "/settings/files" }), { headers: { "Content-Type": "application/json" } });
    }) as unknown as typeof fetch;
    renderSettings(Fixture.settingsFiles(), fetchImpl);
    const row = rowOf(URL_LABEL);
    fireEvent.change(within(row).getByRole("textbox", { name: URL_LABEL }), { target: { value: "https://tsr.example.com/api" } });
    fireEvent.click(within(row).getByRole("button", { name: FrameText.SaveOne(URL_KEY) }));
    await waitFor(() => expect(posts.length).toBe(1));
    expect(posts[0]![0]).toMatch(/\/settings\/files\/set/);
    const body = new URLSearchParams(posts[0]![1]);
    expect([body.get(SetField.Key), body.get(SetField.Value)]).toEqual([URL_KEY, "https://tsr.example.com/api"]);
    expect(body.get(PostField.Csrf)).toBeTruthy();
  });
});
