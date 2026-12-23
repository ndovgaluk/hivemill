import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { AgentsText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings, rowOf } from "./helpers.tsx";

describe("Settings: Agents", () => {
  it("the page's roles and rows render with name, value and help", () => {
    renderSettings(Fixture.settingsAgents());
    expect(screen.getAllByRole("heading", { level: 2 }).map((h) => h.id)).toEqual(["agent-boss", "agent-planner", "agent-task", "agent-task-judge"]);
    const model = screen.getByLabelText("Boss model") as HTMLSelectElement;
    expect([model.value, [...model.options].map((o) => o.value)]).toEqual(["claude-opus-5-5", ["claude-opus-5-5", "claude-sonnet-5-5"]]);
    expect(within(rowOf("Boss model")).getByText("default")).toBeTruthy();
  });

  it("the judge's rows share the worker's keys: shown with a link, one control per key (HM-167)", () => {
    renderSettings(Fixture.settingsAgents());
    const judge = screen.getByRole("region", { name: /^Judge/ });
    expect(within(judge).getByText("claude-sonnet-5-5").tagName).toBe("CODE");
    expect(within(judge).queryByRole("button", { name: /^Save / })).toBeNull();
    const worker = screen.getByRole("region", { name: /^Worker/ });
    expect(within(worker).getAllByRole("button", { name: /^Save / }).length).toBeGreaterThan(0);
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsAgentsOut());
    expectReadOnly();
    expect(within(rowOf("Boss model")).getByText("claude-opus-5-5")).toBeTruthy();
  });

  it("signed in: controls are present", () => {
    renderSettings(Fixture.settingsAgents());
    expect(screen.queryByRole("button", { name: AgentsText.Review("Boss") })).toBeNull(); // no group form: each row saves alone
    expect(screen.getAllByRole("combobox").length).toBeGreaterThan(3);
  });
});
