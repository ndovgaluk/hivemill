import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { TSR_PANEL_STORE, TsrFold, TsrPanel, TsrPanelText as T } from "../../components/tsrPanel/TsrPanel";
import { taskKeyDisplayColor } from "../../components/tsrPanel/keyColor";
import { TSR_CHANGED_EVENT, TsrApi, TsrState, type TsrList } from "../../components/tsrPanel/types";

const GOAL = "G-002";
const WEB = "https://tsr.example.com";

// Two stories and one loose task, in link order (fork_tsr_live.go ForkTsrGoal).
const list = (version = 1): TsrList => ({
  goal: GOAL,
  web_url: WEB,
  error: "",
  as_of: "2026-12-22T12:00:00Z",
  version,
  truncated: false,
  live: true,
  groups: [
    {
      key: "DEV-1",
      title: "Story one",
      type: "STORY",
      color: "#2563eb",
      rows: [
        { key: "DEV-2", title: "Done task", color: "", state: TsrState.Done, in_review: false, status: "Done" },
        { key: "DEV-3", title: "Active task", color: "", state: TsrState.Active, in_review: false, status: "In Progress" },
      ],
    },
    { key: "DEV-4", title: "Story two", type: "STORY", color: "", rows: [{ key: "DEV-5", title: "Review task", color: "", state: TsrState.Done, in_review: true, status: "In Review" }] },
    { key: "", title: "", type: "", color: "", rows: [{ key: "DEV-6", title: "Loose task", color: "", state: TsrState.Todo, in_review: false, status: "To Do" }] },
  ],
});

/** A fake EventSource the test can send events through. */
class FakeSource {
  static last: FakeSource | null = null;
  listeners = new Map<string, (e: MessageEvent<string>) => void>();
  onerror: (() => void) | null = null;
  constructor(public url: string) {
    FakeSource.last = this;
  }
  addEventListener(name: string, f: (e: MessageEvent<string>) => void) {
    this.listeners.set(name, f);
  }
  close() {}
  emit(name: string, data: unknown) {
    this.listeners.get(name)?.(new MessageEvent(name, { data: JSON.stringify(data) }));
  }
}

function serve(...versions: number[]) {
  let i = 0;
  const f = vi.fn(async (url: string) => {
    if (String(url).startsWith(TsrApi.Act)) return new Response("{}", { status: 200 });
    return new Response(JSON.stringify(list(versions[Math.min(i++, versions.length - 1)])), { status: 200 });
  });
  vi.stubGlobal("fetch", f);
  vi.stubGlobal("EventSource", FakeSource);
  return f;
}
const reads = (f: ReturnType<typeof serve>) => f.mock.calls.filter(([u]) => String(u).startsWith(TsrApi.Goal)).length;

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
});

describe("Taskosaur panel (HM-160)", () => {
  it("floating on a flow page starts folded, opens from its header, and Escape folds it back with focus on the button", async () => {
    serve(1);
    render(<TsrPanel goal={GOAL} signed={false} linked={3} floating foldedByDefault />);
    const panel = screen.getByRole("complementary", { name: T.Region });
    const unfold = await within(panel).findByRole("button", { name: T.Unfold });
    expect(within(panel).queryByText("Story one")).toBeNull();
    fireEvent.click(unfold);
    await within(panel).findByText("Story one");
    fireEvent.keyDown(within(panel).getByRole("button", { name: T.Fold }), { key: "Escape" });
    expect(within(panel).queryByText("Story one")).toBeNull();
    expect(document.activeElement).toBe(within(panel).getByRole("button", { name: T.Unfold }));
  });

  it("an owner's stored choice wins over the folded default", async () => {
    serve(1);
    localStorage.setItem(TSR_PANEL_STORE, TsrFold.Open);
    render(<TsrPanel goal={GOAL} signed={false} linked={3} floating foldedByDefault />);
    expect(await screen.findByText("Story one")).toBeTruthy();
  });

  it("draws the groups in order with Orca's row looks and counts, keys linking to Taskosaur", async () => {
    serve(1);
    render(<TsrPanel goal={GOAL} signed linked={3} floating={false} />);
    const panel = screen.getByRole("complementary", { name: T.Region });
    await within(panel).findByText("Story one");
    const sections = panel.querySelectorAll("section");
    expect([...sections].map((s) => s.querySelector(".font-medium")?.textContent)).toEqual(["Story one", "Story two", T.LooseHeading]);
    expect(within(sections[0]!).getByText("1/2")).toBeTruthy();
    expect(within(panel).getByText("2/4")).toBeTruthy(); // the header: done over all groups
    expect(within(panel).getByText("Done task").className).toContain("line-through");
    expect(within(panel).getByText("Active task").className).toContain("font-semibold");
    // Story two has no active row: it starts collapsed (Orca's rule) until opened
    expect(within(panel).queryByText("Review task")).toBeNull();
    fireEvent.click(within(sections[1]!).getByRole("button", { name: T.Expand }));
    expect(within(panel).getByText("Review task").className).not.toContain("line-through");
    expect(within(panel).getByText("DEV-1").getAttribute("href")).toBe(`${WEB}/tasks/DEV-1`);
  });

  it("an invalid key posts nothing and says why", async () => {
    const f = serve(1);
    render(<TsrPanel goal={GOAL} signed linked={3} floating={false} />);
    await screen.findByText("Story one");
    fireEvent.click(screen.getByRole("button", { name: T.AddRow }));
    const input = screen.getByRole("textbox", { name: T.AddInput });
    fireEvent.change(input, { target: { value: "not a key" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(await screen.findByText(T.InvalidKey)).toBeTruthy();
    expect(f.mock.calls.some(([u]) => String(u).startsWith(TsrApi.Act))).toBe(false);
  });

  it("a changed event with a new version reads the list again; the shown version does not", async () => {
    const f = serve(1, 2);
    render(<TsrPanel goal={GOAL} signed={false} linked={3} floating={false} />);
    await screen.findByText("Story one");
    expect(reads(f)).toBe(1);
    act(() => FakeSource.last!.emit(TSR_CHANGED_EVENT, { goal: GOAL, version: 1 }));
    expect(reads(f)).toBe(1);
    act(() => FakeSource.last!.emit(TSR_CHANGED_EVENT, { goal: GOAL, version: 2 }));
    await waitFor(() => expect(reads(f)).toBe(2));
  });
});

// Orca's taskosaur-key-color.test.ts, ported with its cases.
function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16) / 255).map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
}

describe("taskKeyDisplayColor", () => {
  it("lightens black in dark mode", () => {
    expect(luminance(taskKeyDisplayColor("#000000", true)!)).toBeGreaterThanOrEqual(0.35);
  });
  it("darkens white in light mode", () => {
    expect(luminance(taskKeyDisplayColor("#ffffff", false)!)).toBeLessThanOrEqual(0.25);
  });
  it("returns null for anything that is not #rrggbb", () => {
    expect(taskKeyDisplayColor("red", true)).toBeNull();
    expect(taskKeyDisplayColor(null, true)).toBeNull();
  });
  it("never darkens a mid colour in dark mode", () => {
    expect(luminance(taskKeyDisplayColor("#5a8fe6", true)!)).toBeGreaterThanOrEqual(luminance("#5a8fe6"));
  });
});
