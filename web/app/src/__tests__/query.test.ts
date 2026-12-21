import { describe, expect, it } from "vitest";

import { Carry, carry, encode, withQuery } from "../lib/query.ts";

describe("query links keep what upstream's helpers keep", () => {
  const cur = "?machine=box-a&harness=claude&project=web&theme=dark&g=G-1&status=open&sort=usd&days=7&refresh=1";

  it("Q carries machine, harness, days, project and theme, and drops the selection", () => {
    expect(carry(cur, Carry.Q, "/goals")).toBe("/goals?days=7&harness=claude&machine=box-a&project=web&theme=dark");
  });

  it("Theme also keeps the selection keys, with the new theme", () => {
    expect(carry(cur, Carry.Theme, "/tasks", { theme: "light" })).toBe(
      "/tasks?days=7&g=G-1&harness=claude&machine=box-a&project=web&sort=usd&status=open&theme=light",
    );
  });

  it("Reset keeps project, theme and the selection, and drops the filters", () => {
    expect(carry(cur, Carry.Reset, "/tasks")).toBe("/tasks?g=G-1&project=web&sort=usd&status=open&theme=dark");
  });

  it("a custom range drops days, and a days change drops from and to", () => {
    const ranged = "?from=2026-01-01&to=2026-01-31&days=7&project=web";
    expect(carry(ranged, Carry.Q, "/spend")).toBe("/spend?from=2026-01-01&project=web&to=2026-01-31");
    expect(carry(ranged, Carry.Preset, "/spend", { days: "90" })).toBe("/spend?days=90&project=web");
  });

  it("withQuery sets and removes keys in Go's sorted encoding", () => {
    expect(withQuery("/tasks?sort=usd&dir=asc", { dir: null, limit: "100" })).toBe("/tasks?limit=100&sort=usd");
    expect(withQuery("/tasks", {})).toBe("/tasks");
  });

  it("escapes like Go's url.QueryEscape", () => {
    expect(encode(new URLSearchParams([["q", "a b*(c)~!'"]]))).toBe("q=a+b%2A%28c%29~%21%27");
  });
});
