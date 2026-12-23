// HM-50 (HM-69, HM-70): each workflow's diagram from the payload's own layout, planned steps dashed, the workflow line,
// the children, and the engine's incidents on the timeline. HM-146: the fixtures are the Go server's payloads, written
// by fork_flow_engine_test.go (HM-145), so they match the server; each case names main's case it replaces.
import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { EdgeId, NodeId, WorkflowKind } from "../../flow/constants";
import { PLANNED } from "../../flow/diagram/BoxNode";
import { Diagram } from "../../flow/diagram/Diagram";
import { workflowText } from "../../flow/diagram/Workflow";
import goalFixture from "../../fixtures/flow-runner-goal.json";
import hugeNone from "../../fixtures/flow-engine-huge-none.json";
import simpleGithub from "../../fixtures/flow-engine-simple-github.json";
import { Children } from "../../flow/diagram/Workflow";
import { SelectionProvider } from "../../flow/selection";
import { INCIDENT } from "../../flow/timeline/QuickInfo";
import { incidentKindWord, UNKNOWN_INCIDENT } from "../../flow/storyRun";
import { Timeline } from "../../flow/timeline/Timeline";
import type { FlowData } from "../../flow/types";

const load = (f: unknown) => structuredClone(f) as FlowData;
const node = (id: string) => screen.queryByTestId(`flow-node-${id}`);

function show(data: FlowData) {
  return render(
    <SelectionProvider data={data}>
      <Diagram data={data} />
    </SelectionProvider>,
  );
}

describe("workflow diagrams (HM-50)", () => {
  it("huge with CI none: planned steps dashed with their note, land says no tests, no old boxes", () => {
    show(load(hugeNone));
    for (const id of [NodeId.Architect, NodeId.BranchQa, NodeId.MergeQueue]) {
      expect(node(id)!.dataset.planned).toBe("true");
      expect(node(id)!.textContent).toContain(PLANNED);
      expect((within(node(id)!).getByRole("button", { hidden: true }) as HTMLButtonElement).disabled).toBe(true);
    }
    expect(node(NodeId.Land)!.textContent).toContain("no tests");
    expect(node(NodeId.Builder)!.dataset.planned).toBe("false");
    for (const id of [NodeId.Judge, NodeId.Lead, NodeId.Coders, NodeId.Pm]) expect(node(id)).toBeNull();
    expect(screen.getByTestId(`flow-edge-path-${EdgeId.NonConvergence}`).dataset.planned).toBe("true");
    expect(screen.getByTestId(`flow-edge-path-${EdgeId.BuildReview}`).dataset.planned).toBe("false");
  });

  // main: "simple with CI github: pull request, review gate, judge and merged after the reviewer"
  it("simple with CI github: pull request, then upstream's gate, CI, judge and merged", () => {
    show(load(simpleGithub));
    for (const id of [NodeId.Pr, NodeId.Gate, NodeId.Ci, NodeId.Judge, NodeId.Main, NodeId.Done]) expect(node(id)).not.toBeNull();
    for (const id of [NodeId.Reviewer, NodeId.Qa, NodeId.Architect]) expect(node(id)).toBeNull();
  });

  it("boxes sit where the payload's layout puts them", () => {
    const d = load(hugeNone);
    show(d);
    const at = d.layout!.boxes[NodeId.MergeQueue]!;
    const wrapper = node(NodeId.MergeQueue)!.closest(".react-flow__node") as HTMLElement;
    expect(wrapper.style.transform).toContain(`${at.x}px`);
  });

  it("the header names the workflow, how it was picked and the CI mode", () => {
    show(load(hugeNone));
    expect(screen.getByTestId("flow-workflow").textContent).toBe("Workflow: huge (chosen) · CI none: no PR, no tests · run building");
    expect(workflowText(load(goalFixture))).toBe(WorkflowKind.Runner);   // the runner goal: no origin, CI mode or run state
  });

  it("lists each child with its state and fix rounds", () => {
    show(load(hugeNone));
    expect(screen.getByTestId("flow-child-HM-2").textContent).toBe("HM-2 reviewed · 1 fix round");
    expect(screen.getByTestId("flow-child-HM-3").textContent).toBe("HM-3 fixing · 2 fix rounds");
  });

  it("each child row has its Taskosaur chip, a link when the address is set (HM-146)", () => {
    const d = load(hugeNone);
    d.workflow!.tsr_web_url = "https://tsr.example.com";
    show(d);
    for (const key of ["HM-2", "HM-3"]) {
      const row = screen.getByTestId(`flow-child-${key}`);
      expect(within(row).getByRole("link", { name: key }).getAttribute("href")).toBe(`https://tsr.example.com/tasks/${key}`);
    }
  });

  // main: "old layout keeps no children"
  it("the runner diagram shows no children list", () => {
    const { container } = render(<Children data={load(goalFixture)} />);
    expect(container.textContent).toBe("");
  });
});

describe("engine incidents on the timeline (HM-70)", () => {
  it("each incident is a mark whose quick info gives kind, cause and the full reason", () => {
    const d = load(hugeNone);
    render(
      <SelectionProvider data={d}>
        <Timeline data={d} onOpenInstructions={() => {}} />
      </SelectionProvider>,
    );
    const marks = d.events.filter((e) => e.incident);
    expect(marks.map((e) => [e.lane, e.incident!.cause])).toEqual([
      [NodeId.ChildReview, "changes-requested"], [NodeId.Engine, "land-refused"]]);
    for (const e of marks) {
      fireEvent.click(document.querySelector(`[data-mark="${e.id}"]`)!);
      const info = screen.getByTestId("flow-quick-incident");
      expect(info.textContent).toContain(`${INCIDENT}: ${incidentKindWord(e.incident!.kind)} · ${e.incident!.cause}`);
      expect(info.textContent).toContain(e.incident!.summary);
    }
  });
});

describe("incident kinds (HM-146)", () => {
  it("an unknown kind shows the fallback label with the value", () => {
    expect(incidentKindWord("odd")).toBe(`${UNKNOWN_INCIDENT} (odd)`);
    expect(incidentKindWord("warning")).toBe("Warning");
  });
});

describe("fit to width (HM-50)", () => {
  it("Fit zooms a wide diagram so its whole width fits the canvas; a narrow one stays at 100 %", () => {
    const width = Object.getOwnPropertyDescriptor(HTMLElement.prototype, "clientWidth");
    Object.defineProperty(HTMLElement.prototype, "clientWidth", { configurable: true, get: () => 1224 });
    try {
      const wide = load(hugeNone);
      wide.layout!.canvas.w = 2400;   // as huge with CI github: wider than the canvas
      const { unmount } = show(wide);
      fireEvent.click(screen.getByRole("button", { name: "Fit" }));
      expect(screen.getByTestId("flow-zoom").textContent).toBe("50%");   // (1224 − 24) / 2400
      fireEvent.click(screen.getByRole("button", { name: "Zoom in" }));
      expect(screen.getByTestId("flow-zoom").textContent).toBe("75%");   // the next step up from the fitted zoom
      unmount();
      const narrow = load(hugeNone);
      narrow.layout!.canvas.w = 1000;   // as simple with CI none: fits at 100 %, never zoomed in past it
      show(narrow);
      fireEvent.click(screen.getByRole("button", { name: "Fit" }));
      expect(screen.getByTestId("flow-zoom").textContent).toBe("100%");
    } finally {
      if (width) Object.defineProperty(HTMLElement.prototype, "clientWidth", width);
    }
  });
});
