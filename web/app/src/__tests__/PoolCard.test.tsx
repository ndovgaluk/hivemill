import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { PoolCard, PoolText } from "../components/PoolCard.tsx";

describe("PoolCard on the Machines page", () => {
  it("pool on: the card lists the free clones per project", () => {
    render(<PoolCard pool={{ on: true, cap: 4, free: [{ project: "www", count: 2 }] }} />);
    expect(screen.getByRole("heading", { name: PoolText.Title })).toBeTruthy();
    expect(screen.getByRole("listitem").textContent).toBe(`www ${PoolText.Free(2, 4)}`);
  });

  it("pool off: no card", () => {
    render(<PoolCard pool={{ on: false, cap: 0, free: [] }} />);
    expect(screen.queryByRole("heading", { name: PoolText.Title })).toBeNull();
  });
});
