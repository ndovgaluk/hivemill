import { render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { FlowSummaryText, SessionFlowLink } from "../../flow/FlowSummary";
import { FlowHost, Scope, ScopeParam, UrlParam } from "../../flow/constants";
import task from "../../fixtures/flow-runner-task.json";

const KEY = task.id;
const SESSION = "s-2";

const params = (href: string | null) => new URLSearchParams((href ?? "").split("?")[1]);

afterEach(() => vi.unstubAllGlobals());

describe("session flow link (HM-120, HM-162)", () => {
  it("opens the task page with the session's first event selected", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(task), { status: 200 })));
    render(<SessionFlowLink taskKey={KEY} session={SESSION} />);
    const first = task.events.filter((e) => e.row === SESSION).sort((a, b) => (a.t_s ?? 0) - (b.t_s ?? 0))[0]!;
    const link = screen.getByRole("link", { name: FlowSummaryText.Flow });
    await vi.waitFor(() => expect(params(link.getAttribute("href")).get(UrlParam.Sel)).toBe(first.id));
    expect(link.getAttribute("href")?.startsWith(FlowHost[Scope.Task] + "?")).toBe(true);
    expect(params(link.getAttribute("href")).get(ScopeParam[Scope.Task])).toBe(KEY);
  });
});
