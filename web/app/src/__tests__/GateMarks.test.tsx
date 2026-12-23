import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { GateMarks, GateText, ReviewState } from "../components/GateMarks.tsx";

const WHY = "the merge commit is not on main (GitHub compare says ahead)";

describe("GateMarks on the Task page", () => {
  it("a hand merge not verified: the amber chip and its reason", () => {
    render(<GateMarks gate={{ review: ReviewState.NotRequired, hand_merge: { verified: false, why: WHY } }} />);
    expect(screen.getByText(GateText.HandMerge)).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe(GateText.HandMergeBad(WHY));
    expect(screen.getByText(GateText.Review[ReviewState.NotRequired]!)).toBeTruthy();
  });

  it("a runner merge: no chip", () => {
    render(<GateMarks gate={{ review: ReviewState.Required, hand_merge: null }} />);
    expect(screen.queryByText(GateText.HandMerge)).toBeNull();
    expect(screen.getByText(GateText.Review[ReviewState.Required]!)).toBeTruthy();
  });
});
