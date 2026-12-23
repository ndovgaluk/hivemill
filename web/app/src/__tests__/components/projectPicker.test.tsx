import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";

import type { Envelope } from "../../api.ts";
import { ProjectPicker, ProjectPickerText, projectHref } from "../../layout/ProjectPicker.tsx";

const env = (page: object) => ({ path: "/goals", page }) as unknown as Envelope;

describe("ProjectPicker (DVDG-540)", () => {
  it("offers All and each project, the current one selected; an unknown filter reads as All", () => {
    const { rerender } = render(<ProjectPicker env={env({ Projects: ["beta", "alpha"], PFilter: "beta" })} />);
    const sel = screen.getByRole("combobox", { name: ProjectPickerText.Label }) as HTMLSelectElement;
    expect([...sel.options].map((o) => o.text)).toEqual([ProjectPickerText.All, "alpha", "beta"]);
    expect(sel.value).toBe("beta");
    rerender(<ProjectPicker env={env({ Projects: ["alpha"], PFilter: "nope" })} />);
    expect((screen.getByRole("combobox") as HTMLSelectElement).value).toBe("");
  });

  it("links the page in a project, or with no project for All", () => {
    expect(projectHref("/goals", "alpha")).toBe("/goals?project=alpha");
    expect(projectHref("/goals", "")).toBe("/goals");
  });
});
