import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { GuardText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings, rowOf } from "./helpers.tsx";

describe("Settings: Guardrails", () => {
  it("modes, deny groups, the worker guard and the usage stops render", () => {
    renderSettings(Fixture.settingsGuardrails());
    expect(within(screen.getByRole("table", { name: GuardText.Modes })).getAllByRole("row")).toHaveLength(5);
    expect(within(screen.getByRole("region", { name: /^Deny rules/ })).getByText("Pull requests and merges")).toBeTruthy();
    expect(screen.getByText("Protected trees", { selector: "dt" })).toBeTruthy();
    expect((screen.getByLabelText("Stop at 5-hour usage") as HTMLInputElement).value).toBe("92");
  });

  it("the full stop is fixed: shown, never a control", () => {
    renderSettings(Fixture.settingsGuardrails());
    expect(within(rowOf(GuardText.Halt)).queryByRole("textbox")).toBeNull();
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsGuardrailsOut());
    expectReadOnly();
    expect(screen.getByText(GuardText.SignIn)).toBeTruthy();
  });

  it("signed in: controls are present; a stop saves either way (HM-167)", () => {
    renderSettings(Fixture.settingsGuardrails());
    expect(screen.getByRole("button", { name: GuardText.ReviewRule })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Lower" })).toBeNull();
    expect(within(screen.getByRole("region", { name: GuardText.Stops })).getAllByRole("button", { name: /^Save / }).length).toBeGreaterThan(0);
  });
});
