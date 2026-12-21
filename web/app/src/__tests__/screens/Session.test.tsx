import { render, screen, within, fireEvent } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { screens } from "../../screens/registry.ts";
import { TaskText } from "../../screens/task/text.ts";
import { TaskKind, TurnKind, type SessionDerived, type Transcript, type Turn } from "../../screens/task/types.ts";
import { Fixture } from "./fixtures.ts";

const Session = screens[TaskKind.Session]!;

function open(summary: HTMLElement) {
  const d = summary.closest("details")!;
  d.open = true;
  fireEvent(d, new Event("toggle"));
}

describe("Session screen", () => {
  it("shows the session's facts with the split tokens and a link back to the task", () => {
    render(<Session env={Fixture.session()} />);
    expect(screen.getByText(TaskText.TokensLine("12k", "3k", "1k", "10"))).toBeTruthy();
    expect(screen.getByText("$1.25")).toBeTruthy();
    expect(screen.getByRole("link", { name: TaskText.BackToTask }).getAttribute("href")).toBe("/task?k=box-a%2FT-5&view=history#steps");
  });

  it("the conversation shows messages and folds tool calls, their input mounted only when opened", () => {
    render(<Session env={Fixture.session()} />);
    expect(screen.getByText("Make the queue drain in order")).toBeTruthy();
    expect(screen.getByText("The empty queue case fails; fixing it.")).toBeTruthy();
    const bash = screen.getByText("Bash").closest("summary")!;
    expect(bash.textContent).toContain("Error");
    expect(bash.textContent).toContain("9s");
    expect(screen.queryByText("FAIL queue_test.go")).toBeNull();
    open(bash);
    expect(screen.getByText("FAIL queue_test.go")).toBeTruthy();
    const tabs = screen.getByRole("navigation", { name: TaskText.TxView });
    expect(within(tabs).getByRole("link", { name: TaskText.Conversation }).getAttribute("aria-current")).toBe("true");
  });

  it("the tool calls view leaves the messages out", () => {
    render(<Session env={Fixture.sessionTools()} />);
    expect(screen.queryByText("Make the queue drain in order")).toBeNull();
    expect(screen.getByText("Read")).toBeTruthy();
    expect(screen.getByRole("link", { name: TaskText.ToolCallsN(2) }).getAttribute("aria-current")).toBe("true");
  });

  it("a session without a transcript file says why", () => {
    render(<Session env={Fixture.sessionNofile()} />);
    expect(screen.getByText(/No transcript of this session is on this machine/)).toBeTruthy();
    expect(screen.queryByRole("navigation", { name: TaskText.TxView })).toBeNull();
  });

  it("several hundred turns with 64 KB inputs render folded, with the omitted note", () => {
    const env = Fixture.session();
    const tr = env.page.Transcript as Transcript;
    const big = "x".repeat(64 * 1024);
    const tool = tr.Turns!.find((t) => t.Kind === TurnKind.Tool)!;
    const turns: Turn[] = Array.from({ length: 600 }, () => ({ ...tool, Input: big, InputCut: true }));
    tr.Turns = turns;
    tr.Omitted = 1200;
    (env.derived.session as SessionDerived).turns = turns.map(() => ({ status: "Result recorded", elapsed: "" }));
    const { container } = render(<Session env={env} />);
    expect(container.querySelectorAll("details")).toHaveLength(600);
    expect(container.querySelectorAll("pre")).toHaveLength(0);
    expect(screen.getByText(TaskText.Omitted(1200, 600))).toBeTruthy();
  });
});
