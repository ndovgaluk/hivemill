import { describe, expect, it } from "vitest";

import { teamOf } from "../../screens/task/Task.tsx";

describe("teamOf (HM-88)", () => {
  it("lists each session role once, in first-seen order, skipping sessions without one", () => {
    expect(teamOf([{ role: "coder" }, {}, { role: "judge" }, { role: "coder" }])).toBe("coder, judge");
    expect(teamOf(null)).toBe("");
  });
});
