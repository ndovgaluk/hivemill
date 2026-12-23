import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";

import { NodeId, SelectionKind } from "../../flow/constants";
import goalFixture from "../../fixtures/flow-runner-goal.json";
import { HIDDEN_TEXT } from "../../flow/instructions/Body";
import { Dialog } from "../../flow/instructions/Dialog";
import { NEW_TAB, NEW_TAB_REL } from "../../flow/diagram/BoxNode";
import { RejectionText, rejectionLine } from "../../flow/instructions/Rejection";
import { WaitsText, waitRange, waitsOf } from "../../flow/instructions/Waits";
import { markName } from "../../flow/timeline/time";
import { DialogsProvider, REJECTIONS_TITLE, rejectionsOf, useDialogs, type DialogsApi } from "../../flow/instructions/Dialogs";
import { SelectionProvider, timeOrder, useSelection, type SelectionApi } from "../../flow/selection";
import type { FlowData } from "../../flow/types";

const fresh = () => structuredClone(goalFixture) as unknown as FlowData;
let sel: SelectionApi | null = null;
let dialogs: DialogsApi | null = null;
function Probe() {
  sel = useSelection();
  dialogs = useDialogs();
  return <button type="button" onClick={() => dialogs!.openInstructions(edgeOf(current!))}>opener</button>;
}
let current: FlowData | null = null;
const edgeOf = (d: FlowData) => d.edges.find((e) => d.events.some((x) => x.edge === e.id && x.is_instruction))!.id;

function show(data: FlowData) {
  current = data;
  render(
    <SelectionProvider data={data}>
      <DialogsProvider data={data}>
        <Probe />
      </DialogsProvider>
    </SelectionProvider>,
  );
}

const label = (d: FlowData, id: string | null | undefined) => d.nodes.find((n) => n.id === id)!.label;
const instructions = (d: FlowData, edgeId: string) => timeOrder(d.events.filter((e) => e.edge === edgeId && e.is_instruction));

afterEach(() => {
  sel = dialogs = current = null;
});

describe("instruction viewer", () => {
  it("opens for an edge with the first instruction selected", () => {
    const d = fresh();
    const edgeId = edgeOf(d);
    const edge = d.edges.find((e) => e.id === edgeId)!;
    show(d);
    act(() => dialogs!.openInstructions(edgeId));
    const dlg = screen.getByRole("dialog", { name: `Instructions: ${label(d, edge.from)} → ${edge.to.map((t) => label(d, t)).join(", ")}: ${edge.label}` });
    const items = within(within(dlg).getByRole("list", { name: "Instructions on this link" })).getAllByRole("button");
    expect(items).toHaveLength(instructions(d, edgeId).length);
    expect(items[0]!.getAttribute("aria-pressed")).toBe("true");
  });

  it("shows who gave the instruction to whom", () => {
    const d = fresh();
    const edgeId = edgeOf(d);
    const first = instructions(d, edgeId)[0]!;
    show(d);
    act(() => dialogs!.openInstructions(edgeId));
    const from = screen.getByRole("region", { name: "From" });
    const to = screen.getByRole("region", { name: "To" });
    expect(from.textContent).toContain(first.from!);
    expect(from.textContent).toContain(label(d, first.from_node));
    expect(to.textContent).toContain(first.to!);
    expect(screen.getByRole("heading", { name: first.title, level: 3 })).toBeTruthy();
  });

  it("renders the server's Markdown and keeps raw HTML inert", () => {
    const d = fresh();
    const edgeId = edgeOf(d);
    const first = instructions(d, edgeId)[0]!;
    // what web/html.py md() returns for "## Goal / - build **the flow** / `x` / ``` y ``` / <script>… <img onerror>"
    first.body_html = "<h2>Goal</h2><ul><li>build <strong>the flow</strong></li></ul><p><code>x</code></p><pre><code>y</code></pre>"
      + "<p>&lt;script&gt;alert(1)&lt;/script&gt; &lt;img src=x onerror=alert(1)&gt;</p>";
    d.show_text = true;
    show(d);
    act(() => dialogs!.openInstructions(edgeId));
    const body = screen.getByTestId("flow-body");
    for (const tag of ["h2", "li", "strong", "code", "pre"]) expect(body.querySelector(tag)).not.toBeNull();
    expect(body.querySelector("script")).toBeNull();
    expect(body.querySelector("img")).toBeNull();
    expect(body.textContent).toContain("<script>alert(1)</script>");
  });

  it("picking another instruction updates the view and selects that event", () => {
    const d = fresh();
    const one = d.events.find((e) => e.is_instruction && e.edge)!;   // the runner fixture has one prompt per arrow: add a later one
    d.events.push({ ...one, id: `${one.id}-2`, key: `${one.key}-2`, t_s: one.t_s! + 60 });
    const edgeId = d.edges.find((e) => instructions(d, e.id).length > 1)!.id;
    const second = instructions(d, edgeId)[1]!;
    show(d);
    act(() => dialogs!.openInstructions(edgeId));
    const items = within(screen.getByRole("list", { name: "Instructions on this link" })).getAllByRole("button");
    fireEvent.click(items[1]!);
    expect(items[1]!.getAttribute("aria-pressed")).toBe("true");
    expect(sel!.selection).toEqual({ kind: SelectionKind.Event, id: second.id });
  });

  it("Show on diagram and timeline closes the dialog and leaves the event selected", () => {
    const d = fresh();
    const edgeId = edgeOf(d);
    show(d);
    act(() => dialogs!.openInstructions(edgeId));
    fireEvent.click(screen.getByRole("button", { name: "Show on diagram and timeline" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(sel!.selection).toEqual({ kind: SelectionKind.Event, id: instructions(d, edgeId)[0]!.id });
  });

  it("hidden text shows the notice and no Markdown", () => {
    const d = fresh();
    d.show_text = false;
    show(d);
    act(() => dialogs!.openInstructions(edgeOf(d)));
    expect(screen.getByText(HIDDEN_TEXT)).toBeTruthy();
    expect(screen.queryByTestId("flow-body")).toBeNull();
  });

  it("Escape and Close close it, focus returns to the opener, and Tab stays inside", () => {
    show(fresh());
    const opener = screen.getByRole("button", { name: "opener" });
    opener.focus();
    fireEvent.click(opener);
    const dlg = screen.getByRole("dialog");
    const buttons = within(dlg).getAllByRole("button");
    buttons[buttons.length - 1]!.focus();
    fireEvent.keyDown(dlg, { key: "Tab" });
    expect(document.activeElement).toBe(buttons[0]);
    fireEvent.keyDown(dlg, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(opener);
    fireEvent.click(opener);
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(opener);
  });

  it("Escape closes it when focus has left the dialog, e.g. after a click on plain text (HM-14)", () => {
    show(fresh());
    fireEvent.click(screen.getByRole("button", { name: "opener" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    (document.activeElement as HTMLElement | null)?.blur();
    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("with two dialogs open, Escape closes only the top one (HM-14)", () => {
    const closed: string[] = [];
    render(
      <>
        <Dialog title="first" onClose={() => closed.push("first")}><p>a</p></Dialog>
        <Dialog title="second" onClose={() => closed.push("second")}><p>b</p></Dialog>
      </>,
    );
    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(closed).toEqual(["second"]);
  });
});

describe("rejections dialog (HM-16)", () => {
  it("lists every failing verdict, count equals totals.rejections, and shows the first one", () => {
    const d = fresh();
    const rej = rejectionsOf(d);
    expect(rej.length).toBe(d.totals.rejections);
    expect(rej.length).toBeGreaterThan(0);
    show(d);
    act(() => dialogs!.openRejections());
    const dlg = screen.getByRole("dialog", { name: REJECTIONS_TITLE });
    const rows = within(within(dlg).getByRole("list", { name: REJECTIONS_TITLE })).getAllByRole("button");
    expect(rows.length).toBe(rej.length);
    expect(within(dlg).getByText(`${rej.length} in time order`)).toBeTruthy();
    expect(within(dlg).getByRole("heading", { level: 3, name: rej[0]!.title })).toBeTruthy();
    fireEvent.click(rows[rows.length - 1]!);
    expect(sel!.selection).toEqual({ kind: SelectionKind.Event, id: rej[rej.length - 1]!.id });
    expect(screen.getByRole("dialog")).toBeTruthy();   // picking keeps it open
  });

  it("shows why the picked rejection rejected, with text hidden, and jumps to the pass that resolved it (HM-21)", () => {
    const d = fresh();
    d.show_text = false;
    const ev = rejectionsOf(d).find((e) => e.rejection?.cause && e.rejection.resolved_by)!;
    const r = ev.rejection!;
    const pass = d.events.find((e) => e.id === r.resolved_by)!;
    show(d);
    act(() => dialogs!.openRejections());
    const dlg = screen.getByRole("dialog", { name: REJECTIONS_TITLE });
    fireEvent.click(within(within(dlg).getByRole("list", { name: REJECTIONS_TITLE })).getAllByRole("button").find((b) => b.textContent!.includes(rejectionLine(r)))!);
    const why = within(dlg).getByRole("region", { name: RejectionText.Heading });
    expect(within(why).getByText(r.cause!)).toBeTruthy();
    expect(within(why).getByText(RejectionText.RoundOf(r))).toBeTruthy();
    const pr = within(why).getByRole("link", { name: RejectionText.PRLink });
    expect([pr.getAttribute("href"), pr.getAttribute("target"), pr.getAttribute("rel")]).toEqual([r.pr_url, NEW_TAB, NEW_TAB_REL]);
    expect(within(dlg).getByText(HIDDEN_TEXT)).toBeTruthy();
    fireEvent.click(within(why).getByRole("button", { name: pass.title }));
    expect(sel!.selection).toEqual({ kind: SelectionKind.Event, id: pass.id });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("says when no cause is recorded and nothing passed since (HM-21)", () => {
    const d = fresh();
    const ev = rejectionsOf(d)[0]!;
    ev.rejection = { ...ev.rejection!, cause: null, resolved_by: null };
    show(d);
    act(() => dialogs!.openRejections());
    const why = screen.getByRole("region", { name: RejectionText.Heading });
    expect(within(why).getByText(RejectionText.NoCause)).toBeTruthy();
    expect(within(why).getByText(RejectionText.NotPassed)).toBeTruthy();
  });
});

describe("findings and events dialogs", () => {
  it("the Waiting box lists its waits with the reason, the PR link and the steps during it (HM-20)", () => {
    const d = fresh();
    const w = waitsOf(d)[0]!;
    const pr = { label: "PR T-1", url: "https://github.com/example/demo/pull/11" };
    w.links = [pr];
    const inside = timeOrder(d.events).find((e) => e.t_s !== null && e.t_s > w.start_s && e.t_s < w.end_s)!;
    show(d);
    act(() => dialogs!.openEvents(NodeId.Wait));
    const dlg = screen.getByRole("dialog", { name: WaitsText.Title(label(d, NodeId.Wait)) });
    const rows = within(within(dlg).getByRole("list", { name: WaitsText.List })).getAllByRole("button");
    expect(rows).toHaveLength(waitsOf(d).length);
    expect(rows[0]!.getAttribute("aria-pressed")).toBe("true");
    expect(rows[0]!.textContent).toBe(waitRange(d, w) + w.note);
    const link = within(dlg).getByRole("link", { name: WaitsText.Link(pr.label) });
    expect([link.getAttribute("href"), link.getAttribute("target"), link.getAttribute("rel")]).toEqual([pr.url, NEW_TAB, NEW_TAB_REL]);
    fireEvent.click(within(within(dlg).getByRole("region", { name: WaitsText.During })).getByRole("button", { name: markName(inside) }));
    expect(sel!.selection).toEqual({ kind: SelectionKind.Event, id: inside.id });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("the Waiting box says so when nothing waited (HM-20)", () => {
    const d = fresh();
    d.lanes = d.lanes.map((l) => (l.node === NodeId.Wait ? { ...l, rows: [] } : l));
    show(d);
    act(() => dialogs!.openEvents(NodeId.Wait));
    expect(screen.getByText(WaitsText.None)).toBeTruthy();
  });

  it("findings dialog lists the node's findings and jumps to the target", () => {
    const d = fresh();
    const f = d.findings.find((x) => x.node)!;
    show(d);
    act(() => dialogs!.openFindings(f.node!));
    const dlg = screen.getByRole("dialog", { name: `Findings: ${label(d, f.node)}` });
    expect(within(dlg).getAllByRole("listitem")).toHaveLength(d.findings.filter((x) => x.node === f.node).length);
    fireEvent.click(within(dlg).getByRole("button", { name: f.text }));
    expect(sel!.selection).toEqual({ kind: f.target.kind, id: f.target.id });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("events dialog lists the node's events in time order and selects one", () => {
    const d = fresh();
    show(d);
    act(() => dialogs!.openEvents(NodeId.Session));
    const dlg = screen.getByRole("dialog", { name: `${label(d, NodeId.Session)}: messages and events` });
    const want = timeOrder(d.events.filter((e) => e.from_node === NodeId.Session || e.to_node === NodeId.Session));
    const rows = within(within(dlg).getByRole("list", { name: "Messages and events" })).getAllByRole("listitem");
    expect(rows).toHaveLength(want.length);
    expect(rows[0]!.textContent).toContain(want[0]!.title);
    // a row previews its event on the right and keeps the dialog open
    const last = want[want.length - 1]!;
    fireEvent.click(within(rows[rows.length - 1]!).getByRole("button"));
    expect(sel!.selection).toEqual({ kind: SelectionKind.Event, id: last.id });
    expect(within(dlg).getByRole("heading", { level: 3, name: last.title })).toBeTruthy();
    expect(within(dlg).getByRole("region", { name: "From" }).textContent).toContain(last.from ?? "unknown");
    // the jump back closes it
    fireEvent.click(within(dlg).getByRole("button", { name: "Show on diagram and timeline" }));
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
