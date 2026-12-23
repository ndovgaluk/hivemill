import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { COPIED_MS, ID_CHIP, IdChip } from "../components/pieces.tsx";
import { TableText } from "../components/text.ts";
import { TsrChip } from "../components/TsrChip.tsx";
import { onDocumentClick } from "../router.ts";
import { screens } from "../screens/registry.ts";
import { WorkText } from "../screens/work/text.ts";
import { WorkKind } from "../screens/work/types.ts";
import { Fixture } from "./screens/fixtures.ts";

// HM-171: goal and task ids and Taskosaur keys are one chip, TaskosaurDesk's key chip.
const ID = "T-42";
const HREF = "/task?k=box-a%2FT-42";
const GOAL_RE = /^G-\d+$/;
const TASK_RE = /^T-\d+$/;

function setClipboard(v: unknown) {
  Object.defineProperty(navigator, "clipboard", { value: v, configurable: true });
}

afterEach(() => {
  vi.useRealTimers();
  setClipboard(undefined);
  document.removeEventListener("click", onDocumentClick);
});

describe("IdChip", () => {
  it("with href: the id link and the copy button sit inside one chip", () => {
    render(<IdChip id={ID} href={HREF} />);
    const chip = screen.getByTestId(ID_CHIP);
    expect(within(chip).getByRole("link", { name: ID }).getAttribute("href")).toBe(HREF);
    expect(within(chip).getByRole("button", { name: `${TableText.Copy} ${ID}` })).toBeTruthy();
  });

  it("copy writes the id, shows the copied state, and goes back after COPIED_MS", async () => {
    vi.useFakeTimers();
    const writeText = vi.fn(() => Promise.resolve());
    setClipboard({ writeText });
    render(<IdChip id={ID} href={HREF} />);
    await act(async () => fireEvent.click(screen.getByRole("button", { name: `${TableText.Copy} ${ID}` })));
    expect(writeText).toHaveBeenCalledWith(ID);
    expect(screen.getByLabelText(TableText.Copied)).toBeTruthy();
    expect(screen.getByTestId(ID_CHIP).className).toContain("border-green-600");
    act(() => vi.advanceTimersByTime(COPIED_MS));
    expect(screen.queryByLabelText(TableText.Copied)).toBeNull();
  });

  it("a click on the id goes through the app's router, not a page load", () => {
    document.addEventListener("click", onDocumentClick);
    const push = vi.spyOn(history, "pushState");
    render(<IdChip id={ID} href={HREF} />);
    fireEvent.click(screen.getByRole("link", { name: ID }));
    expect(push).toHaveBeenCalledWith(null, "", HREF);
    push.mockRestore();
  });

  it("without href: the id and the copy button; copy={false}: the label alone", () => {
    render(<><IdChip id={ID} /><IdChip id="G-1" copy={false} /></>);
    const [plain, bare] = screen.getAllByTestId(ID_CHIP);
    expect(within(plain!).queryByRole("link")).toBeNull();
    expect(within(plain!).getByRole("button")).toBeTruthy();
    expect(within(bare!).queryByRole("button")).toBeNull();
    expect(bare!.textContent).toBe("G-1");
  });

  it("a Taskosaur key is the same chip", () => {
    render(<><TsrChip k="DEV-12" webUrl="https://tsr.example.com" /><IdChip id={ID} /></>);
    const [tsr, id] = screen.getAllByTestId(ID_CHIP);
    expect(tsr!.className).toBe(id!.className);
  });
});

describe("screens draw ids as chips", () => {
  it("the goal page: the goal id in the title and every task id in the tables", () => {
    const Goals = screens[WorkKind.Goals]!;
    const { container } = render(<Goals env={Fixture.goal()} />);
    const head = screen.getByRole("region", { name: WorkText.GoalLabel });
    expect(within(head).getAllByTestId(ID_CHIP).map((c) => c.textContent)).toContain("G-1");
    const cells = [...container.querySelectorAll("td")].map((td) => td.textContent?.trim() ?? "").filter((t) => TASK_RE.test(t));
    expect(cells.length).toBeGreaterThan(0);
    for (const td of container.querySelectorAll("td"))
      if (TASK_RE.test(td.textContent?.trim() ?? "")) expect(within(td as HTMLElement).getByTestId(ID_CHIP)).toBeTruthy();
  });

  it("the tasks page: every task id cell", () => {
    const Tasks = screens[WorkKind.Tasks]!;
    const { container } = render(<Tasks env={Fixture.tasks()} />);
    const ids = [...container.querySelectorAll("td")].filter((td) => TASK_RE.test(td.textContent?.trim() ?? ""));
    expect(ids.length).toBeGreaterThan(0);
    for (const td of ids) expect(within(td as HTMLElement).getByTestId(ID_CHIP)).toBeTruthy();
  });

  it("the goals list: every goal id cell", () => {
    const Goals = screens[WorkKind.Goals]!;
    const { container } = render(<Goals env={Fixture.goals()} />);
    const ids = [...container.querySelectorAll("td")].filter((td) => GOAL_RE.test(td.textContent?.trim() ?? ""));
    expect(ids.length).toBeGreaterThan(0);
    for (const td of ids) expect(within(td as HTMLElement).getByTestId(ID_CHIP)).toBeTruthy();
  });
});
