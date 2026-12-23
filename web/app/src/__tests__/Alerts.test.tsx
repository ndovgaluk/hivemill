import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Envelope } from "../api.ts";
import { AlertBanner, AlertKind, AlertText, ALERTS_DERIVED, BOSS_DERIVED, HomeAlerts, type BossState, type OpenAlert } from "../components/Alerts.tsx";

const envOf = (nav: Envelope["nav"]["alerts"], derived: Record<string, unknown> = {}) =>
  ({ nav: { primary: null, section: null, rail: null, alerts: nav }, derived }) as unknown as Envelope;

const ROWS: OpenAlert[] = [
  { kind: AlertKind.BossWake, ref: "no-terminal", since: "2026-12-22T10:00:00Z", link: "hivemill boss status", age: "2h0m0s" },
  { kind: "zz-new-kind", ref: "x", since: "2026-12-22T11:00:00Z", link: "", age: "1h0m0s" },
];
const PENDING: BossState = { on: true, last_wake: "", pending: "1 items: boss not idle", pending_since: "2026-12-22T10:00:00Z" };

describe("alerts in the console", () => {
  it("the banner shows with one open alert and is absent with none", () => {
    const { unmount } = render(<AlertBanner env={envOf({ open: 1, worst: AlertKind.BossWake })} />);
    expect(screen.getByRole("status", { name: AlertText.BannerLabel }).textContent).toContain(AlertText.label(AlertKind.BossWake));
    unmount();
    render(<AlertBanner env={envOf({ open: 0, worst: "" })} />);
    expect(screen.queryByRole("status", { name: AlertText.BannerLabel })).toBeNull();
  });

  it("the card lists the rows with their ages, an unknown kind by its fallback, and the boss's pending reason", () => {
    render(<HomeAlerts env={envOf({ open: 2, worst: AlertKind.BossWake }, { [ALERTS_DERIVED]: ROWS, [BOSS_DERIVED]: PENDING })} />);
    const items = screen.getAllByRole("listitem");
    expect(items[0]?.textContent).toContain(AlertText.Age("2h0m0s"));
    expect(items[1]?.textContent).toContain(AlertText.label("zz-new-kind"));
    expect(screen.getByText(AlertText.BossPending(PENDING.pending, PENDING.pending_since))).toBeTruthy();
  });
});
