import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { FLOW_PAGE, FlowHost, Scope, ScopeParam, UrlParam } from "../../flow/constants";
import goalFlow from "../../fixtures/flow-runner-goal.json";
import { AppShell } from "../../layout/AppShell";
import { FLOW_TITLE } from "../../screens/flow/FlowPage";
import { jsonResponse } from "../envelope";
import { Fixture } from "../screens/fixtures";

const GOAL = goalFlow.id;
const STAGE_TIMES = "Stage times"; // HM-120's card, gone since HM-162
const goalHref = `${FlowHost[Scope.Goal]}?${ScopeParam[Scope.Goal]}=${GOAL}`;

function shell() {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(goalFlow), { status: 200 })));
  const fetchImpl = vi.fn(async () => jsonResponse(Fixture.goal()));
  render(<AppShell fetchImpl={fetchImpl} />);
  return fetchImpl;
}

afterEach(() => {
  vi.unstubAllGlobals();
  history.replaceState(null, "", "/");
});

describe("the flow on the goal page (HM-162)", () => {
  it("draws the Flow section under the head, and no Stage times card", async () => {
    history.replaceState(null, "", goalHref);
    shell();
    const section = await screen.findByRole("region", { name: FLOW_TITLE });
    expect(await within(section).findByRole("region", { name: "Diagram" })).toBeTruthy();
    expect(screen.queryByLabelText(STAGE_TIMES)).toBeNull();
  });

  it("a selection in the flow neither reloads the page nor is lost when the page renders again", async () => {
    history.replaceState(null, "", goalHref);
    const fetchImpl = shell();
    const node = goalFlow.nodes[0]!;
    await screen.findByTestId(`flow-node-${node.id}`);
    const box = () => within(screen.getByRole("region", { name: "Diagram" })).getAllByRole("button", { name: node.label })[0]!;
    fireEvent.click(box());
    await waitFor(() => expect(new URLSearchParams(location.search).has(UrlParam.Sel)).toBe(true));
    act(() => void dispatchEvent(new PopStateEvent("popstate"))); // the shell reads the address again
    expect(fetchImpl).toHaveBeenCalledTimes(1);
    expect(box().getAttribute("aria-pressed")).toBe("true");
  });

  it("the old flow address ends on the goal page with the same sel", async () => {
    history.replaceState(null, "", `${FLOW_PAGE}?${ScopeParam[Scope.Goal]}=G-002&${UrlParam.Sel}=x`);
    shell();
    await waitFor(() => expect(location.pathname).toBe(FlowHost[Scope.Goal]));
    const q = new URLSearchParams(location.search);
    expect([q.get(ScopeParam[Scope.Goal]), q.get(UrlParam.Sel)]).toEqual(["G-002", "x"]);
  });
});
