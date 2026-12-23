import { render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { App } from "../../flow/App";
import { flowUrl, Region, Scope, ScopeParam } from "../../flow/constants";
import goal from "../../fixtures/flow-runner-goal.json";
import { targetOf } from "../../flow/useFlowData";

const GOAL_ID = "G-1";

function respond(body: string, status = 200) {
  const fetchMock = vi.fn(async () => new Response(body, { status, headers: { "Content-Type": "application/json" } }));
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("useFlowData", () => {
  it("loads the payload for the scope and id of the address", async () => {
    const fetchMock = respond(JSON.stringify(goal));
    const { container } = render(<App target={targetOf(`?${ScopeParam[Scope.Goal]}=${GOAL_ID}`)} />);
    await waitFor(() => expect(container.querySelector(`[data-region="${Region.Diagram}"]`)).not.toBeNull());
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(String((fetchMock.mock.calls[0] as unknown[])[0])).toBe(flowUrl(Scope.Goal, GOAL_ID));
    for (const region of Object.values(Region)) {
      expect(container.querySelector(`[data-region="${region}"]`)).not.toBeNull();
    }
  });

  it("shows an error state on 404 and on invalid JSON", async () => {
    respond(JSON.stringify({ error: "not found" }), 404);
    const first = render(<App target={{ scope: Scope.Task, id: "T-404" }} />);
    expect((await screen.findByRole("alert")).textContent).toContain("HTTP 404");
    first.unmount();
    respond("{not json");
    render(<App target={{ scope: Scope.Task, id: "T-1" }} />);
    expect((await screen.findByRole("alert")).textContent).toContain("invalid JSON");
  });

  it("an address with neither a task nor a goal has no target", () => {
    expect(targetOf("?plan=G-1")).toBeNull();
    expect(targetOf("")).toBeNull();
  });
});
