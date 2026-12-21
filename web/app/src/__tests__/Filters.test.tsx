import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { FiltersDerived } from "../api.ts";
import { Filters } from "../components/Filters.tsx";
import * as router from "../router.ts";

const RESET = "/spend?by=role&project=web";
const base: FiltersDerived = {
  show: true,
  open: false,
  summary: "Last 7 days, box-a",
  on: true,
  action: "/spend",
  hidden: [
    { K: "project", V: "web" },
    { K: "by", V: "role" },
  ],
  date_filters: true,
  ranges: [7, 30, 90],
  days: 7,
  presets: [{ label: "Last 7 days", href: "/spend?by=role&days=7&project=web", current: true }],
  preset_days: "7",
  from: "",
  to: "",
  range_err: "",
  range_note: "",
  machines: ["box-a", "box-b"],
  harnesses: ["claude"],
  machine: "box-a",
  harness: "",
  reset: RESET,
};

afterEach(() => vi.restoreAllMocks());

describe("Filters", () => {
  it("submitting keeps the hidden fields", () => {
    const nav = vi.spyOn(router, "navigate").mockImplementation(() => {});
    render(<Filters f={base} />);
    fireEvent.change(screen.getByLabelText("Machine"), { target: { value: "box-b" } });
    fireEvent.click(screen.getByRole("button", { name: "Apply" }));
    expect(nav).toHaveBeenCalledWith("/spend?by=role&days=7&from=&harness=&machine=box-b&project=web&to=");
  });

  it("reset uses the server's reset link", () => {
    render(<Filters f={base} />);
    expect(screen.getByRole("link", { name: "Reset" }).getAttribute("href")).toBe(RESET);
    expect(screen.getByRole("link", { name: "Last 7 days" }).getAttribute("aria-current")).toBe("true");
  });

  it("is not drawn where upstream draws no filters block", () => {
    const { container } = render(<Filters f={{ ...base, show: false }} />);
    expect(container.innerHTML).toBe("");
  });
});
