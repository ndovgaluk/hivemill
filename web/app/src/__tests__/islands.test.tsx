import { act } from "react";
import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { ForkUi, Island, IslandAttr } from "../constants.ts";
import { mountIslands } from "../islands.tsx";

const UNKNOWN = `${Island.Kit}-unknown`;
const KIT_REGION = "Fork UI kit";

function host(name: string): HTMLElement {
  const el = document.createElement("div");
  el.setAttribute(IslandAttr, name);
  document.body.append(el);
  return el;
}

describe("mountIslands", () => {
  it("mounts a registered island", async () => {
    host(Island.Kit);
    await act(async () => mountIslands());
    expect(screen.getByRole("region", { name: KIT_REGION })).toBeTruthy();
  });

  it("ignores an unknown island name", async () => {
    const el = host(UNKNOWN);
    await act(async () => mountIslands());
    expect(el.childNodes.length).toBe(0);
  });

  it("marks the document ready", async () => {
    await act(async () => mountIslands());
    expect(document.documentElement.dataset.forkUi).toBe(ForkUi.Ready);
  });
});
