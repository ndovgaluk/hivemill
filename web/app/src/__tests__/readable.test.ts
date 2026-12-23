import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

import { Theme } from "../theme.ts";

// HM-172: text is readable in the Dark and Gray themes. Vitest runs from web/app.
const THEME_CSS = "src/styles/common/theme.css";
const FLOW_CSS = "src/flow/App.module.css";
const SRC = "src";
const FOREGROUND_MIN = 12;
const MUTED_MIN = 7;
const SURFACES = ["--background", "--card", "--muted"] as const;
const DARK_THEMES = [Theme.Dark, Theme.Gray] as const;
// flow tokens that must come from the console's theme, not a colour of their own
const FLOW_MAPPED = ["--text-1", "--text-2", "--text-3", "--border", "--hairline"] as const;

/** A theme's declarations: every rule whose selector list names `.name` exactly, merged in source order. */
function block(css: string, name: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const m of css.replace(/\/\*[\s\S]*?\*\//g, "").matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    if (!m[1]!.split(",").some((sel) => sel.trim() === `.${name}`)) continue;
    for (const d of m[2]!.split(";")) {
      const i = d.indexOf(":");
      if (i > 0) out[d.slice(0, i).trim()] = d.slice(i + 1).trim();
    }
  }
  if (!out["--foreground"]) throw new Error(`no .${name} colours in ${THEME_CSS}`);
  return out;
}

/** WCAG relative luminance of an achromatic oklch(L 0 0): linear sRGB r = g = b = L^3. */
function luminance(v: string): number {
  const m = /^oklch\(([\d.]+)%?\s+0\s+0\)$/.exec(v);
  if (!m) throw new Error(`not an achromatic oklch colour: ${v}`);
  const l = Number(m[1]) > 1 ? Number(m[1]) / 100 : Number(m[1]);
  return l ** 3;
}

const contrast = (a: string, b: string) => {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p);
  return (x! + 0.05) / (y! + 0.05);
};

describe("readable text in Dark and Gray (HM-172)", () => {
  const css = readFileSync(THEME_CSS, "utf8");
  for (const theme of DARK_THEMES) {
    const t = block(css, theme);
    for (const surface of SURFACES) {
      it(`${theme}: --foreground and --muted-foreground on ${surface}`, () => {
        expect(contrast(t["--foreground"]!, t[surface]!), `${theme} --foreground on ${surface}`).toBeGreaterThanOrEqual(FOREGROUND_MIN);
        expect(contrast(t["--muted-foreground"]!, t[surface]!), `${theme} --muted-foreground on ${surface}`).toBeGreaterThanOrEqual(MUTED_MIN);
      });
    }
  }

  it("no component fades text: no text-muted-foreground/NN, no opacity of 50 or less outside disabled controls and icons", () => {
    const bad: string[] = [];
    const walk = (dir: string) => {
      for (const n of readdirSync(dir)) {
        const p = join(dir, n);
        if (statSync(p).isDirectory()) {
          if (n !== "__tests__") walk(p);
        } else if (p.endsWith(".tsx")) {
          readFileSync(p, "utf8")
            .split("\n")
            .forEach((line, i) => {
              const faded = /text-muted-foreground\/\d+/.test(line) || /(?<![\w\]):-])opacity-(10|20|30|40|50)\b/.test(line);
              if (faded && !/<\w*Icon\b/.test(line)) bad.push(`${p}:${i + 1}`);
            });
        }
      }
    };
    walk(SRC);
    expect(bad).toEqual([]);
  });

  it("the flow screens take the console's tokens: no colour of their own for text and borders", () => {
    const flow = readFileSync(FLOW_CSS, "utf8").replace(/\/\*[\s\S]*?\*\//g, "");
    for (const token of FLOW_MAPPED)
      for (const m of flow.matchAll(new RegExp(`${token}\\s*:\\s*([^;]+);`, "g"))) expect(m[1]!.trim(), `${FLOW_CSS} ${token}`).toMatch(/^var\(--/);
  });
});
