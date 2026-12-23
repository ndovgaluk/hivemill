import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { ReviewText } from "../../../screens/settings/text.ts";
import { Fixture } from "../fixtures.ts";
import { expectReadOnly, renderSettings, rowOf } from "./helpers.tsx";

describe("Settings: Review bot", () => {
  it("the page's sections and rows render with name, value and help", () => {
    renderSettings(Fixture.settingsReview());
    for (const [, name] of ReviewText.Toc) expect(screen.getByRole("link", { name })).toBeTruthy();
    expect((screen.getByLabelText("Judge rejections") as HTMLInputElement).value).toBe("2");
    expect(screen.getByRole("table", { name: ReviewText.Tiers })).toBeTruthy();
  });

  it("the judge's model is changed on Agents: shown here as text with a link", () => {
    renderSettings(Fixture.settingsReview());
    expect(within(rowOf("Judge model")).getByText("claude-sonnet-5-5").tagName).toBe("CODE");
    expect(within(rowOf("Judge model")).queryByRole("textbox")).toBeNull();
  });

  it("signed out: no form controls enabled and the sign-in hint shows", () => {
    renderSettings(Fixture.settingsReviewOut());
    expectReadOnly();
  });

  it("signed in: controls are present", () => {
    renderSettings(Fixture.settingsReview());
    for (const name of [ReviewText.SaveRounds, ReviewText.ReviewMerge, ReviewText.SaveTiming]) expect(screen.queryByRole("button", { name })).toBeNull();
    expect(screen.getAllByRole("button", { name: /^Save / }).length).toBeGreaterThan(3);
  });
});
