import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { FrameText, NotifyText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings, rowOf } from "./helpers.tsx";

describe("Settings: Notifications", () => {
  it("channels show set or not set, never a value; events and intervals render", () => {
    renderSettings(Fixture.settingsNotifications());
    expect(within(rowOf(NotifyText.AlertCmd)).getByText(FrameText.NotSet)).toBeTruthy();
    expect(screen.getByText("hivemill-idle")).toBeTruthy();
    expect((screen.getByLabelText("Dead-man alert, at most every") as HTMLInputElement).value).toBe("3600");
    expect(within(rowOf(NotifyText.Digest)).getByText("07:30")).toBeTruthy();
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsNotificationsOut());
    expectReadOnly();
  });

  it("signed in: controls are present", () => {
    renderSettings(Fixture.settingsNotifications());
    expect(screen.getAllByRole("button", { name: /^Save / }).length).toBeGreaterThan(0); // each interval saves alone
  });
});
