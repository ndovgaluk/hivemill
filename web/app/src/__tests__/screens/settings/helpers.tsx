import { render, screen } from "@testing-library/react";
import { expect } from "vitest";

import type { Envelope } from "../../../api.ts";
import { screens } from "../../../screens/registry.ts";
import { FrameText } from "../../../screens/settings/text.ts";
import { SettingsKind } from "../../../screens/settings/types.ts";
import { WritesContext } from "../../../lib/writes.tsx";

export function renderSettings(env: Envelope, fetchImpl?: typeof fetch) {
  const Settings = screens[SettingsKind.Settings]!;
  if (!fetchImpl) return render(<Settings env={env} />);
  return render(
    <WritesContext.Provider value={{ csrf: env.csrf ?? "", fetchImpl, saved: () => {}, replace: () => {} }}>
      <Settings env={env} />
    </WritesContext.Provider>,
  );
}

/** Form controls that change something: every input, select and button outside the GET search forms, less the
 * frame's live settings search (a read: it only filters what is shown). */
export function changeControls(): Element[] {
  const live = screen.queryByRole("searchbox", { name: FrameText.Search });
  return [...document.querySelectorAll("input:not([type=hidden]), select, textarea, button")].filter((el) => el !== live && !el.closest("[role=search]"));
}

/** Signed out: nothing on the page can change a setting, and the frame says how to sign in. */
export function expectReadOnly() {
  expect(changeControls()).toEqual([]);
  expect(screen.getByText(FrameText.LoginCmd).tagName).toBe("CODE");
  expect(screen.queryByRole("button", { name: FrameText.SignOut })).toBeNull();
}

/** The .frow that holds a label or name text. */
export function rowOf(name: string): HTMLElement {
  const el = screen.getAllByText(name, { selector: "label, span.font-medium" })[0];
  if (!el) throw new Error(`no row ${name}`);
  return el.closest(".grid") as HTMLElement;
}
