import { describe, expect, it } from "vitest";

import cases from "./format-cases.json";
import { ago, clock, dur, fp, insDay, memGB, plural, prNum, qlDur, qlPct, short, tokens, took, usd, when } from "../lib/format.ts";

// Expected values come from upstream's Go helpers (go/internal/hm/fork_format_cases_test.go writes this file).
// Upstream has no unit test of these helpers: the inputs are written from the code.
type Arg = string | number | null;
const helpers: Record<string, (...a: Arg[]) => string> = {
  usd: (v) => usd(v as number),
  dur: (v) => dur(v as number),
  fp: (v) => fp(v as number | null),
  short: (v) => short(v as string),
  tokens: (v) => tokens(v as number),
  when: (v) => when(v as string, cases.tz_offset_min),
  clock: (v) => clock(v as string, cases.tz_offset_min),
  took: (a, b) => took(a as string, b as string),
  ago: (v) => ago(v as string, cases.now),
  plural: (n, one, many) => plural(n as number, one as string, many as string),
  memGB: (v) => memGB(v as number | null),
  prNum: (v) => prNum(v as string),
  qlPct: (v) => qlPct(v as number | null),
  qlDur: (v) => qlDur(v as number | null),
  insDay: (v) => insDay(v as string),
};

interface Case {
  fn: string;
  args: Arg[];
  want: string;
}

describe("format helpers write what upstream's template helpers write", () => {
  const list = cases.cases as Case[];
  it("covers every helper of the case file", () => {
    expect([...new Set(list.map((c) => c.fn))].sort()).toEqual(Object.keys(helpers).sort());
  });
  it.each(list.map((c) => ({ ...c, name: `${c.fn}(${JSON.stringify(c.args).slice(1, -1)})` })))("$name", ({ fn, args, want }) => {
    expect(helpers[fn]!(...args)).toBe(want);
  });
});
