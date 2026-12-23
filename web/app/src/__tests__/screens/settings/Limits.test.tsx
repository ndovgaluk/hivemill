import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { FrameText, LimitsText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings, rowOf } from "./helpers.tsx";

describe("Settings: Limits", () => {
  it("the page's groups and rows render with name, value and help", () => {
    renderSettings(Fixture.settingsLimits());
    expect(screen.getByRole("heading", { name: /^Capacity/ })).toBeTruthy();
    expect(screen.getByRole("heading", { name: /^Money/ })).toBeTruthy();
    const input = screen.getByLabelText("Sessions at one time") as HTMLInputElement;
    expect(input.value).toBe("2");
    expect(document.getElementById(input.getAttribute("aria-describedby")!)!.textContent).toMatch(/Working and judging runs, over all machines/);
    expect(within(rowOf("Sessions at one time")).getByText(FrameText.Default)).toBeTruthy();
  });

  it("a formerly reserved row has its own control and no lock (HM-167)", () => {
    renderSettings(Fixture.settingsLimits());
    const row = rowOf("Cost cap per task");
    expect((within(row).getByRole("textbox", { name: "Cost cap per task" }) as HTMLInputElement).value).toBe("5");
    expect(within(row).getByRole("button", { name: FrameText.SaveOne("task_budget_usd") })).toBeTruthy();
    expect(screen.queryByText(FrameText.Owner)).toBeNull();
    expect(screen.queryByText(/boss chat/)).toBeNull();
    expect(screen.getAllByRole("link", { name: "Lower on Guardrails" })[0]!.getAttribute("href")).toBe("/settings/guardrails#g-stops");
  });

  it("saving a formerly reserved row posts it at once to /settings/set", async () => {
    const posts: [string, string][] = [];
    const fetchImpl = (async (url: string, init: RequestInit) => {
      posts.push([url, String(init.body)]);
      return new Response(JSON.stringify({ ok: true, location: "/settings/limits" }), { headers: { "Content-Type": "application/json" } });
    }) as unknown as typeof fetch;
    renderSettings(Fixture.settingsLimits(), fetchImpl);
    const row = rowOf("Cost cap per task");
    fireEvent.change(within(row).getByRole("textbox", { name: "Cost cap per task" }), { target: { value: "9" } });
    fireEvent.click(within(row).getByRole("button", { name: FrameText.SaveOne("task_budget_usd") }));
    await waitFor(() => expect(posts.length).toBe(1));
    expect(posts[0]![0]).toMatch(/\/settings\/set/);
    const body = new URLSearchParams(posts[0]![1]);
    expect([body.get("key"), body.get("value")]).toEqual(["task_budget_usd", "9"]);
  });

  it("a secret row is a password field that starts empty", () => {
    renderSettings(Fixture.settingsLimits());
    const pw = [...document.querySelectorAll("input[type=password]")] as HTMLInputElement[];
    expect(pw.length).toBeGreaterThan(0);
    for (const el of pw) expect(el.value).toBe("");
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsLimitsOut());
    expectReadOnly();
    expect(within(rowOf("Sessions at one time")).getByText("2")).toBeTruthy();
  });

  it("signed in: controls are present", () => {
    renderSettings(Fixture.settingsLimits());
    expect(screen.queryByRole("button", { name: LimitsText.Save("Capacity") })).toBeNull(); // each row saves alone
    expect(screen.getByRole("button", { name: FrameText.SaveOne("max_concurrent") })).toBeTruthy();
    expect(screen.getByRole("button", { name: FrameText.SignOut })).toBeTruthy();
  });
});
