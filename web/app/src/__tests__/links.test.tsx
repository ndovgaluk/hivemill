import { render, screen, within } from "@testing-library/react";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

import { Sidebar } from "../layout/Sidebar.tsx";
import { NavText } from "../layout/SidebarLists.tsx";
import { NavCls } from "../layout/navStyle.ts";
import { screens } from "../screens/registry.ts";
import { WorkText } from "../screens/work/text.ts";
import { WorkKind } from "../screens/work/types.ts";
import { Fixture } from "./screens/fixtures.ts";

// HM-170: every clickable item looks like a link or a button. Vitest runs from web/app; jsdom computes no hover
// styles, so the look is checked on the CSS rule text and the class names.
const INDEX_CSS = "src/styles/index.css";
const THEME_CSS = "src/styles/common/theme.css";
const SELECTED_HOVER = "hover:bg-[var(--selected-hover)]";
const GRAY_HOVER = "hover:bg-accent";
/** Clickable non-controls that are fine without role="button": each says why. */
const POINTER_ONLY: Record<string, string> = {
  "src/ui/Modal.tsx": "the backdrop closes the dialog; Escape and the close button do it from the keyboard",
  "src/flow/instructions/Dialog.tsx": "the backdrop closes the dialog; Escape and the close button do it from the keyboard",
  "src/flow/instructions/Body.tsx": "delegates clicks on the links inside the server's HTML; the links themselves take the keyboard",
  "src/flow/timeline/Sequence.tsx": "a click on the row's empty part picks it; the row's own button does it from the keyboard",
};

const rule = (css: string, selector: string) => {
  const i = css.indexOf(selector);
  return i < 0 ? "" : css.slice(i, css.indexOf("}", i));
};

describe("the link look", () => {
  const css = readFileSync(INDEX_CSS, "utf8");

  it("a link has the link colour and no underline at rest", () => {
    const rest = rule(css, "a[href] {");
    expect(rest).toContain("color: var(--link)");
    expect(rest).toContain("text-decoration-line: none");
  });

  it("on hover and keyboard focus it changes colour and shows the underline", () => {
    const hover = rule(css, "a[href]:hover,");
    expect(hover).toContain("a[href]:focus-visible");
    expect(hover).toContain("color: var(--link-hover)");
    expect(hover).toContain("text-decoration-line: underline");
  });

  it("the hover colour differs from the rest colour in the light and the dark themes", () => {
    const theme = readFileSync(THEME_CSS, "utf8");
    const values = (name: string) => [...theme.matchAll(new RegExp(`${name}:\\s*([^;]+);`, "g"))].map((m) => m[1]);
    const [rest, hover] = [values("--link"), values("--link-hover")];
    expect(rest.length).toBe(2);
    rest.forEach((v, i) => expect(v).not.toBe(hover[i]));
  });

  it("the goal page's project is a plain link that takes the shared look", () => {
    const Goals = screens[WorkKind.Goals]!;
    render(<Goals env={Fixture.goal()} />);
    const head = screen.getByRole("region", { name: WorkText.GoalLabel });
    const link = within(head).getByRole("link", { name: "www" });
    expect(link.getAttribute("class")).toBeNull();
  });
});

it("no link is styled by hand and no plain element is clickable without being a control", () => {
  const bad: string[] = [];
  const walk = (dir: string) => {
    for (const n of readdirSync(dir)) {
      const p = join(dir, n);
      if (statSync(p).isDirectory()) {
        if (n !== "__tests__") walk(p);
      } else if (p.endsWith(".tsx")) {
        readFileSync(p, "utf8").split("\n").forEach((line, i) => {
          const handUnderline = /<a\b/.test(line) && /className=[^>]*\bunderline\b/.test(line);
          const plainClick = /<(div|span|li|tr|td|p|section)\b[^>]*onClick=/.test(line) && !(/role="button"/.test(line) && /tabIndex=\{0\}/.test(line));
          if (handUnderline || (plainClick && !POINTER_ONLY[p])) bad.push(`${p}:${i + 1}`);
        });
      }
    }
  };
  walk("src");
  expect(bad).toEqual([]);
});

describe("the current sidebar row's buttons (owner, HM-170)", () => {
  it("hover a deeper blue, the buttons of other rows keep the gray hover", () => {
    render(<Sidebar env={Fixture.tasks()} />);
    const onCurrent = screen.getByRole("button", { name: NavText.ShowPanel }).className;
    expect(onCurrent).toContain(SELECTED_HOVER);
    expect(onCurrent).not.toContain(GRAY_HOVER);
    expect(NavCls.Plus).toContain(GRAY_HOVER);
  });
});
